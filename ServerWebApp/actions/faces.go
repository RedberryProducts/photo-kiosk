package actions

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	_ "image/png"
	"log/slog"
	"slices"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/faces"
	"app/models"
	"app/services"
)

// maxPixels is the largest photo faces are looked for in: 16 megapixels,
// above any camera the booth uses. A photo is held a few times over as it is
// decoded, brightened and smoothed, so this keeps a recognition to a few
// hundred megabytes.
const maxPixels = 16_000_000

// RecognizeFaces finds the faces in a stored photo and credits each to a
// guest of the photo's event, creating guests for clear faces nobody
// resembles. Running it again for the same photo does nothing.
func RecognizeFaces(ctx context.Context, photoID int64) error {
	photo, err := model.Find[models.Photo](ctx, photoID)
	if err != nil {
		return err
	}
	if photo.RecognizedAt != nil {
		return nil
	}

	contents, err := storage.Get(ctx, photo.StoragePath)
	if err != nil {
		return err
	}
	// The upload limit bounds the file, not the picture: a small, highly
	// compressed file can claim billions of pixels...
	config, _, err := image.DecodeConfig(bytes.NewReader(contents))
	if err != nil {
		return err
	}
	if config.Width*config.Height > maxPixels {
		slog.WarnContext(ctx, "A photo was too big to look for faces in.", "photo", photo.ID, "width", config.Width, "height", config.Height)

		return model.Update(ctx, &photo, db.Values{"recognized_at": date.Now(ctx)})
	}
	img, _, err := image.Decode(bytes.NewReader(contents))
	if err != nil {
		return err
	}

	finder, err := services.From(ctx).Faces()
	if err != nil {
		return err
	}
	found, err := finder.Find(img)
	if err != nil {
		return err
	}

	portraits := faces.NewPortraits(img)

	return db.Transaction(ctx, func(ctx context.Context) error {
		// Two photos of one event placed at once could each make the same new guest...
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", photo.EventID); err != nil {
			return err
		}
		// ...and the same photo, queued twice, could be counted twice.
		if done, err := model.Query[models.Photo]().WhereEq("id", photo.ID).WhereNotNull("recognized_at").Exists(ctx); err != nil || done {
			return err
		}
		if err := model.Update(ctx, &photo, db.Values{"recognized_at": date.Now(ctx)}); err != nil {
			return err
		}

		guests, err := eventGuests(ctx, photo.EventID)
		if err != nil {
			return err
		}

		var touched []int64
		var waiting []waitingFace
		for i, placement := range faces.Place(gallery(guests), found) {
			face := found[i]
			row := models.PhotoFace{
				PhotoID:    photo.ID,
				EventID:    photo.EventID,
				Box:        db.JSON[[4]int]{V: [4]int{face.Box.Min.X, face.Box.Min.Y, face.Box.Max.X, face.Box.Max.Y}},
				Embedding:  db.JSON[[]float32]{V: face.Embedding},
				Score:      float64(face.Score),
				Similarity: placement.Similarity,
				Quality:    face.Quality,
			}

			switch placement.Verdict {
			case faces.Known:
				row.GuestID = &placement.Guest
				if face.Quality == "" {
					guest := guests[slices.IndexFunc(guests, func(g models.Guest) bool { return g.ID == placement.Guest })]
					if err := model.Update(ctx, &guest, db.Values{
						"embeddings": db.JSON[[][]float32]{V: faces.Keep(guest.Embeddings.V, face.Embedding)},
					}); err != nil {
						return err
					}
				}
			case faces.NewGuest:
				guest, err := newGuest(ctx, photo.EventID, portraits, face)
				if err != nil {
					return err
				}
				row.GuestID = &guest.ID
			case faces.Unclear:
				until := date.Now(ctx).Add(faces.PendingFor)
				row.PendingUntil = &until
			}

			if err := model.Create(ctx, &row); err != nil {
				return err
			}
			if row.GuestID != nil {
				touched = append(touched, *row.GuestID)
			} else {
				waiting = append(waiting, waitingFace{row: row, face: face})
			}
		}

		// Waiting faces go to the guests they now match first, new ones from this photo included;
		// only the faces still unplaced are paired with each other...
		if err := placePending(ctx, photo.EventID); err != nil {
			return err
		}
		paired, err := pairWaiting(ctx, photo, portraits, waiting)
		if err != nil {
			return err
		}
		touched = append(touched, paired...)
		// ...and a waiting face may match a guest the pairing just made.
		if len(paired) > 0 {
			if err := placePending(ctx, photo.EventID); err != nil {
				return err
			}
		}

		return mergeGuests(ctx, photo.EventID, touched)
	})
}

// LeaderboardEntry is a guest, their place, and how many of the event's
// photos they are in.
type LeaderboardEntry struct {
	GuestID   int64  `json:"guest_id"`
	Rank      int64  `json:"rank"`
	Photos    int64  `json:"photos"`
	Thumbnail string `json:"thumbnail"` // The face as a data: URL
}

// ranked places every guest of an event, most photographed first; of guests
// in as many photos, the one photographed last goes higher.
const ranked = `
	with board as (
		select f.guest_id, count(distinct p.id) as photos,
			row_number() over (
				order by count(distinct p.id) desc, max(p.captured_at) desc, max(p.id) desc, f.guest_id
			) as rank
		from photo_faces f
		join photos p on p.id = f.photo_id
		where f.event_id = ? and f.guest_id is not null
		group by f.guest_id
	)
	select b.guest_id, b.rank, b.photos,
		'data:image/jpeg;base64,' || translate(encode(g.thumbnail, 'base64'), E'\n', '') as thumbnail
	from board b
	join guests g on g.id = b.guest_id`

// Leaderboard ranks an event's guests by how many photos they are in,
// returning limit of them from the given place on (0 is first).
func Leaderboard(ctx context.Context, eventID int64, offset, limit int) ([]LeaderboardEntry, error) {
	return db.Select[LeaderboardEntry](ctx, ranked+`
		order by b.rank
		limit ? offset ?`, eventID, limit, offset)
}

// PhotosWaiting is how many of the given photos, which a kiosk names by the
// IDs it gave them, are stored but not recognized yet.
func PhotosWaiting(ctx context.Context, eventID int64, clientPhotoIDs []uuid.UUID) (int64, error) {
	if len(clientPhotoIDs) == 0 {
		return 0, nil
	}

	return db.SelectOne[int64](ctx, `
		select count(*) from photos
		where event_id = ? and recognized_at is null and client_photo_id::text in (?)`,
		eventID, db.In(idStrings(clientPhotoIDs)))
}

// LeaderboardSize is how many guests an event's leaderboard holds.
func LeaderboardSize(ctx context.Context, eventID int64) (int64, error) {
	return db.SelectOne[int64](ctx, `
		select count(distinct guest_id) from photo_faces where event_id = ? and guest_id is not null`, eventID)
}

// GuestsInPhotos returns the places of the guests recognized in the given
// photos, which a kiosk names by the IDs it gave them.
func GuestsInPhotos(ctx context.Context, eventID int64, clientPhotoIDs []uuid.UUID) ([]LeaderboardEntry, error) {
	if len(clientPhotoIDs) == 0 {
		return []LeaderboardEntry{}, nil
	}
	return db.Select[LeaderboardEntry](ctx, ranked+`
		where b.guest_id in (
			select f.guest_id
			from photo_faces f
			join photos p on p.id = f.photo_id
			where p.event_id = ? and p.client_photo_id::text in (?)
		)
		order by b.rank`, eventID, eventID, db.In(idStrings(clientPhotoIDs)))
}

// idStrings spells photo IDs out, since the database driver doesn't match
// UUID values in a list.
func idStrings(ids []uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}

	return out
}

// eventGuests returns an event's guests with their fingerprints, but not
// their thumbnails, which recognition never needs.
func eventGuests(ctx context.Context, eventID int64) ([]models.Guest, error) {
	return db.Select[models.Guest](ctx, `
		select id, event_id, embeddings, created_at, updated_at
		from guests where event_id = ? order by id`, eventID)
}

func gallery(guests []models.Guest) []faces.Guest {
	out := make([]faces.Guest, len(guests))
	for i, g := range guests {
		out[i] = faces.Guest{ID: g.ID, Gallery: g.Embeddings.V}
	}

	return out
}

func newGuest(ctx context.Context, eventID int64, portraits *faces.Portraits, face faces.Face, more ...[]float32) (models.Guest, error) {
	var thumbnail bytes.Buffer
	if err := jpeg.Encode(&thumbnail, portraits.Thumbnail(face), &jpeg.Options{Quality: 85}); err != nil {
		return models.Guest{}, err
	}

	guest := models.Guest{
		EventID:    eventID,
		Embeddings: db.JSON[[][]float32]{V: append([][]float32{face.Embedding}, more...)},
		Thumbnail:  thumbnail.Bytes(),
	}

	return guest, model.Create(ctx, &guest)
}

type waitingFace struct {
	row  models.PhotoFace
	face faces.Face
}

// pairWaiting makes a guest of a waiting face from this photo and one from
// another photo that clearly agree, when neither resembles any guest: two
// poor photos of one person are as good as a clear one, and a guest seen
// only turned or blurred would otherwise never be counted.
func pairWaiting(ctx context.Context, photo models.Photo, portraits *faces.Portraits, waiting []waitingFace) ([]int64, error) {
	var made []int64
	for _, w := range waiting {
		row, err := model.Find[models.PhotoFace](ctx, w.row.ID)
		if err != nil {
			return nil, err
		}
		if row.GuestID != nil {
			continue // Placed with a guest it now matches
		}
		guests, err := eventGuests(ctx, photo.EventID)
		if err != nil {
			return nil, err
		}
		if resemblesGuest(guests, w.face.Embedding) {
			continue
		}

		others, err := model.Query[models.PhotoFace]().
			WhereEq("event_id", photo.EventID).
			WhereNull("guest_id").
			Where("pending_until", ">", date.Now(ctx)).
			Where("photo_id", "!=", photo.ID).
			Get(ctx)
		if err != nil {
			return nil, err
		}

		var match *models.PhotoFace
		best := faces.SameAfterAll
		for i, other := range others {
			if s := faces.Similarity(w.face.Embedding, other.Embedding.V); s >= best && !resemblesGuest(guests, other.Embedding.V) {
				match, best = &others[i], s
			}
		}
		if match == nil {
			continue
		}

		guest, err := newGuest(ctx, photo.EventID, portraits, w.face, match.Embedding.V)
		if err != nil {
			return nil, err
		}
		for _, face := range []*models.PhotoFace{&row, match} {
			if err := model.Update(ctx, face, db.Values{
				"guest_id":      guest.ID,
				"similarity":    best,
				"pending_until": nil,
			}); err != nil {
				return nil, err
			}
		}
		made = append(made, guest.ID)
	}

	return made, nil
}

// resemblesGuest reports whether a face is close enough to a guest that it
// may be them, so it mustn't become someone new.
func resemblesGuest(guests []models.Guest, embedding []float32) bool {
	for _, guest := range guests {
		if faces.ClosestPair([][]float32{embedding}, guest.Embeddings.V) >= faces.MaybeGuest {
			return true
		}
	}

	return false
}

// placePending credits waiting faces to a guest they now clearly match,
// never to one already in the same photo.
func placePending(ctx context.Context, eventID int64) error {
	waiting, err := model.Query[models.PhotoFace]().
		WhereEq("event_id", eventID).
		WhereNull("guest_id").
		Where("pending_until", ">", date.Now(ctx)).
		Get(ctx)
	if err != nil || len(waiting) == 0 {
		return err
	}

	guests, err := eventGuests(ctx, eventID)
	if err != nil {
		return err
	}
	photoIDs := make([]int64, len(waiting))
	for i, face := range waiting {
		photoIDs[i] = face.PhotoID
	}
	placed, err := model.Query[models.PhotoFace]().
		WhereIn("photo_id", photoIDs).
		WhereNotNull("guest_id").
		Get(ctx)
	if err != nil {
		return err
	}
	inPhoto := map[int64][]int64{}
	for _, face := range placed {
		inPhoto[face.PhotoID] = append(inPhoto[face.PhotoID], *face.GuestID)
	}

	for _, face := range waiting {
		var best *models.Guest
		bestSimilarity := faces.SameGuest
		for i, guest := range guests {
			if slices.Contains(inPhoto[face.PhotoID], guest.ID) {
				continue
			}
			if s := faces.ClosestPair([][]float32{face.Embedding.V}, guest.Embeddings.V); s >= bestSimilarity {
				best, bestSimilarity = &guests[i], s
			}
		}
		if best == nil {
			continue
		}

		if err := model.Update(ctx, &face, db.Values{
			"guest_id":      best.ID,
			"similarity":    bestSimilarity,
			"pending_until": nil,
		}); err != nil {
			return err
		}
		// ...so another waiting face of the same photo can't join them too.
		inPhoto[face.PhotoID] = append(inPhoto[face.PhotoID], best.ID)
	}

	return nil
}

// mergeGuests joins each touched guest with any guest whose fingerprints
// prove them the same person, unless the two were ever in one photo. The
// older guest stays and is checked again, until no duplicates are left.
func mergeGuests(ctx context.Context, eventID int64, touched []int64) error {
	// A merged gallery keeps every fingerprint until the merging is done: the
	// one that links a third duplicate mustn't make way for the second's.
	var grown []int64
	for len(touched) > 0 {
		id := touched[0]
		touched = touched[1:]
		guests, err := eventGuests(ctx, eventID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(guests, func(g models.Guest) bool { return g.ID == id })
		if i < 0 {
			continue // Already merged into another guest
		}

		for _, other := range guests {
			if other.ID == id || faces.ClosestPair(guests[i].Embeddings.V, other.Embeddings.V) < faces.SameAfterAll {
				continue
			}
			together, err := db.SelectOne[bool](ctx, `
				select exists (
					select 1 from photo_faces a join photo_faces b on a.photo_id = b.photo_id
					where a.guest_id = ? and b.guest_id = ?
				)`, id, other.ID)
			if err != nil {
				return err
			}
			if together {
				continue
			}

			keep, drop := guests[i], other
			if drop.ID < keep.ID {
				keep, drop = drop, keep
			}
			if _, err := model.Query[models.PhotoFace]().WhereEq("guest_id", drop.ID).
				Update(ctx, db.Values{"guest_id": keep.ID}); err != nil {
				return err
			}
			if err := model.Update(ctx, &keep, db.Values{
				"embeddings": db.JSON[[][]float32]{V: append(keep.Embeddings.V, drop.Embeddings.V...)},
			}); err != nil {
				return err
			}
			if err := model.Delete(ctx, &drop); err != nil {
				return err
			}

			// The guest who stays has a bigger gallery now, which may prove another duplicate...
			touched = append(touched, keep.ID)
			grown = append(grown, keep.ID)

			break
		}
	}

	return trimGalleries(ctx, grown)
}

// trimGalleries keeps the merged guests' galleries to their usual size.
func trimGalleries(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	guests, err := model.Query[models.Guest]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return err
	}
	for _, guest := range guests {
		if len(guest.Embeddings.V) <= faces.MaxEmbeddings {
			continue
		}
		if err := model.Update(ctx, &guest, db.Values{
			"embeddings": db.JSON[[][]float32]{V: faces.Keep(guest.Embeddings.V)},
		}); err != nil {
			return err
		}
	}

	return nil
}
