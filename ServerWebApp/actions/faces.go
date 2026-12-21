package actions

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	_ "image/png"
	"log/slog"
	"maps"
	"slices"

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
		return skipPhoto(ctx, &photo, "A photo couldn't be read to look for faces in.", "error", err)
	}
	if config.Width*config.Height > maxPixels {
		return skipPhoto(ctx, &photo, "A photo was too big to look for faces in.", "width", config.Width, "height", config.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(contents))
	if err != nil {
		return skipPhoto(ctx, &photo, "A photo couldn't be read to look for faces in.", "error", err)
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

		// The guests are read once, now that no other recognition of the event can change them...
		guests, err := loadRoster(ctx, photo.EventID)
		if err != nil {
			return err
		}

		var touched []int64
		var waiting []waitingFace
		for i, placement := range faces.Place(guests.gallery(), found) {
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
					i := guests.find(placement.Guest)
					if err := guests.setGallery(ctx, i, faces.Keep(guests.list[i].Embeddings.V, face.Embedding)); err != nil {
						return err
					}
				}
			case faces.NewGuest:
				guest, err := newGuest(ctx, photo.EventID, portraits, face)
				if err != nil {
					return err
				}
				guests.list = append(guests.list, guest)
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
		if err := placePending(ctx, guests, photo.EventID); err != nil {
			return err
		}
		paired, err := pairWaiting(ctx, photo, guests, portraits, waiting)
		if err != nil {
			return err
		}
		touched = append(touched, paired...)
		// ...and a waiting face may match a guest the pairing just made.
		if len(paired) > 0 {
			if err := placePending(ctx, guests, photo.EventID); err != nil {
				return err
			}
		}

		return mergeGuests(ctx, guests, touched)
	})
}

// skipPhoto marks a photo recognized without looking for faces in it: trying
// again can't mend the file, and a turn mustn't wait for it.
func skipPhoto(ctx context.Context, photo *models.Photo, message string, attrs ...any) error {
	slog.WarnContext(ctx, message, append([]any{"photo", photo.ID}, attrs...)...)

	return model.Update(ctx, photo, db.Values{"recognized_at": date.Now(ctx)})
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

// TurnBoard is what a kiosk shows when a turn ends: a page of the event's
// leaderboard, how many guests it holds, the places of the guests in the
// turn's photos and how many of those photos aren't recognized yet.
type TurnBoard struct {
	Guests   db.JSON[[]LeaderboardEntry] `json:"data"`
	Total    int64                       `json:"total"`
	InPhotos db.JSON[[]LeaderboardEntry] `json:"in_photos"`
	Waiting  int64                       `json:"waiting"`
}

// KioskBoard reads a TurnBoard for one of a kiosk's photo sessions. It is
// one statement, so all of it comes from one moment: a recognition or merge
// that ends meanwhile can't put a guest at one place in the page and another
// in the turn, or say the turn is done while the page doesn't have it yet.
func KioskBoard(ctx context.Context, session models.PhotoSession, offset, limit int) (TurnBoard, error) {
	return db.SelectOne[TurnBoard](ctx, `
		with page as (`+ranked+`
			order by b.rank
			limit ? offset ?
		), mine as (`+ranked+`
			where b.guest_id in (
				select f.guest_id
				from photo_faces f
				join photos p on p.id = f.photo_id
				where p.photo_session_id = ?
			)
		)
		select
			coalesce((select json_agg(page order by rank) from page), '[]') as guests,
			(select count(distinct guest_id) from photo_faces where event_id = ? and guest_id is not null) as total,
			coalesce((select json_agg(mine order by rank) from mine), '[]') as in_photos,
			(select count(*) from photos
				where photo_session_id = ? and position = ? and recognized_at is null) as waiting`,
		session.EventID, limit, offset,
		session.EventID, session.ID,
		session.EventID,
		session.ID, models.LeaderboardPosition)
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

// roster is an event's guests, read once a recognition holds the event's
// lock and kept up to date as it makes, learns and merges guests, rather than
// read again, galleries and all, at every step.
type roster struct {
	list []models.Guest
}

func loadRoster(ctx context.Context, eventID int64) (*roster, error) {
	guests, err := eventGuests(ctx, eventID)

	return &roster{list: guests}, err
}

func (r *roster) gallery() []faces.Guest {
	return gallery(r.list)
}

// find is the index of the guest with the ID, or -1.
func (r *roster) find(id int64) int {
	return slices.IndexFunc(r.list, func(g models.Guest) bool { return g.ID == id })
}

func (r *roster) setGallery(ctx context.Context, i int, embeddings [][]float32) error {
	if err := model.Update(ctx, &r.list[i], db.Values{"embeddings": db.JSON[[][]float32]{V: embeddings}}); err != nil {
		return err
	}
	r.list[i].Embeddings.V = embeddings

	return nil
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
func pairWaiting(ctx context.Context, photo models.Photo, roster *roster, portraits *faces.Portraits, waiting []waitingFace) ([]int64, error) {
	var made []int64
	for _, w := range waiting {
		row, err := model.Find[models.PhotoFace](ctx, w.row.ID)
		if err != nil {
			return nil, err
		}
		if row.GuestID != nil {
			continue // Placed with a guest it now matches
		}
		guests := roster.list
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
		roster.list = append(roster.list, guest)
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
func placePending(ctx context.Context, roster *roster, eventID int64) error {
	waiting, err := model.Query[models.PhotoFace]().
		WhereEq("event_id", eventID).
		WhereNull("guest_id").
		Where("pending_until", ">", date.Now(ctx)).
		Get(ctx)
	if err != nil || len(waiting) == 0 {
		return err
	}

	guests := roster.list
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

	// A photo's waiting faces are placed together, the most confident match
	// first, as a new photo's faces are, among the guests not in it yet...
	byPhoto := map[int64][]models.PhotoFace{}
	var order []int64
	for _, face := range waiting {
		if _, seen := byPhoto[face.PhotoID]; !seen {
			order = append(order, face.PhotoID)
		}
		byPhoto[face.PhotoID] = append(byPhoto[face.PhotoID], face)
	}
	for _, photoID := range order {
		var candidates []faces.Guest
		for _, guest := range guests {
			if !slices.Contains(inPhoto[photoID], guest.ID) {
				candidates = append(candidates, faces.Guest{ID: guest.ID, Gallery: guest.Embeddings.V})
			}
		}
		rows := byPhoto[photoID]
		found := make([]faces.Face, len(rows))
		for i, row := range rows {
			found[i] = faces.Face{Embedding: row.Embedding.V}
		}

		for i, placement := range faces.Place(candidates, found) {
			if placement.Verdict != faces.Known {
				continue
			}
			if err := model.Update(ctx, &rows[i], db.Values{
				"guest_id":      placement.Guest,
				"similarity":    placement.Similarity,
				"pending_until": nil,
			}); err != nil {
				return err
			}
		}
	}

	return nil
}

// mergeGuests joins each touched guest with any guest whose fingerprints
// prove them the same person, unless the two were ever in one photo. The
// older guest stays and is checked again, until no duplicates are left.
func mergeGuests(ctx context.Context, roster *roster, touched []int64) error {
	// A merged gallery keeps every fingerprint until the merging is done: the
	// one that links a third duplicate mustn't make way for the second's. Each
	// merged guest's own gallery is remembered, so the trimming keeps some of
	// every one of them, and the next photo of any of them still matches.
	parts := map[int64][][][]float32{}
	partsOf := func(guest models.Guest) [][][]float32 {
		if p, ok := parts[guest.ID]; ok {
			return p
		}
		return [][][]float32{guest.Embeddings.V}
	}
	for len(touched) > 0 {
		id := touched[0]
		touched = touched[1:]
		guests := roster.list
		i := roster.find(id)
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
			parts[keep.ID] = append(partsOf(keep), partsOf(drop)...)
			delete(parts, drop.ID)
			// Held whole only while merging goes on; trimGalleries blends the parts at the end.
			merged := append(slices.Clone(keep.Embeddings.V), drop.Embeddings.V...)
			if err := roster.setGallery(ctx, roster.find(keep.ID), merged); err != nil {
				return err
			}
			if err := model.Delete(ctx, &drop); err != nil {
				return err
			}
			roster.list = slices.Delete(roster.list, roster.find(drop.ID), roster.find(drop.ID)+1)

			// The guest who stays has a bigger gallery now, which may prove another duplicate...
			touched = append(touched, keep.ID)

			break
		}
	}

	return trimGalleries(ctx, roster, parts)
}

// trimGalleries keeps the merged guests' galleries to their usual size,
// blending the galleries each was merged from.
func trimGalleries(ctx context.Context, roster *roster, parts map[int64][][][]float32) error {
	for _, id := range slices.Sorted(maps.Keys(parts)) {
		i := roster.find(id)
		if i < 0 || len(roster.list[i].Embeddings.V) <= faces.MaxEmbeddings {
			continue
		}
		if err := roster.setGallery(ctx, i, faces.Blend(parts[id]...)); err != nil {
			return err
		}
	}

	return nil
}
