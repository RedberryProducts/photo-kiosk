package actions

import (
	"context"
	"encoding/base64"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/faces"
	"app/models"
)

// Person is a guest recognized in a session's photos, with their face as a data: URL.
type Person struct {
	GuestID   int64  `json:"guest_id"`
	Thumbnail string `json:"thumbnail"`
}

// SessionPeople lists the guests recognized in a session's photos the way guests see them: left to right on the
// posed photo, then those only in the candid one, left to right there.
func SessionPeople(ctx context.Context, sessionID uuid.UUID) ([]Person, error) {
	people, err := db.Select[Person](ctx, `
		select g.id as guest_id,
			'data:image/jpeg;base64,' || translate(encode(g.thumbnail, 'base64'), E'\n', '') as thumbnail
		from guests g
		join (
			select f.guest_id,
				bool_and(p.position = 1) as candid_only,
				min((f.box->>0)::int) filter (where p.position = 2) as posed_left,
				min((f.box->>0)::int) as left_edge
			from photo_faces f
			join photos p on p.id = f.photo_id
			where p.photo_session_id = ? and f.guest_id is not null
			group by f.guest_id
		) seen on seen.guest_id = g.id
		order by seen.candid_only, coalesce(seen.posed_left, seen.left_edge), g.id`, sessionID)
	if people == nil {
		people = []Person{}
	}

	return people, err
}

// GuestPortrait is a guest's face as a data: URL, or "" unless they are a guest of the event with a visit the
// gallery lists.
func GuestPortrait(ctx context.Context, eventID, guestID int64) (string, error) {
	thumbnail, err := guestsWithVisits(ctx, eventID).WhereEq("id", guestID).Value[[]byte](ctx, "thumbnail")
	if db.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(thumbnail), nil
}

// Only guests seen in a listed visit can appear in a portrait or selfie search.
func guestsWithVisits(ctx context.Context, eventID int64) *model.Builder[models.Guest] {
	seen := model.Query[models.PhotoFace]().
		Join("photos", "photos.id", "=", "photo_id").
		Join("photo_sessions", "photo_sessions.id", "=", "photos.photo_session_id").
		WhereEq("photo_sessions.status", models.PhotoSessionCompleted).
		WhereNotNull("photo_sessions.report_number").
		WhereGt("photo_sessions.gallery_expires_at", date.Now(ctx).UTC()).
		WhereEq("event_id", eventID).Select("guest_id")
	return model.Query[models.Guest]().WhereEq("event_id", eventID).WhereIn("id", seen)
}

// MergedGuest is the guest of the event that a merged guest became, if it was merged.
func MergedGuest(ctx context.Context, eventID, guestID int64) (int64, bool, error) {
	id, err := model.Query[models.GuestMerge]().
		Join("guests", "guests.id", "=", "merged_into").
		WhereEq("guest_id", guestID).WhereEq("guests.event_id", eventID).Value[int64](ctx, "merged_into")
	if db.IsNotFound(err) {
		return 0, false, nil
	}
	return id, err == nil, err
}

// unrecognizedFor is how long a photo may wait for recognition before it is queued again: well past a job's
// tries and backoff, and past a busy queue's usual wait.
const unrecognizedFor = 30 * time.Minute

// maxRequeues is how many times a photo is queued again before it is left unrecognized: enough to outlast a
// queue or a server that was down for a while, without retrying a photo that always fails every run forever.
const maxRequeues = 3

// unfinishedFor is how long the faces of a visit that was never finished are kept: a kiosk finishes a visit within
// seconds, or never.
const unfinishedFor = 24 * time.Hour

// photoKept holds while face data for a photo (left joined to session s) may be kept: until its
// visit's gallery expires, a day for a visit never finished, and a visit's lifetime for a photo outside any visit.
// Its arguments go with it.
func photoKept(now time.Time) (string, []any) {
	return `(case
		when s.id is null then photos.created_at > ?
		when s.status = '` + models.PhotoSessionCompleted + `' then s.gallery_expires_at > ?
		else s.created_at > ?
	end)`, []any{now.Add(-sessionGalleryLifetime), now, now.Add(-unfinishedFor)}
}

// TakeUnrecognizedPhotos lists up to limit photos still waiting for recognition, and counts this as one of their
// requeues: photos stored before recognition existed, and photos whose recognition failed every try. Only photos of
// an event whose face search is on, and whose visit's gallery hasn't expired, are recognized. None in a
// build that can't recognize faces. A photo still waiting in a long queue may be listed again; the job does
// nothing for a photo already recognized.
func TakeUnrecognizedPhotos(ctx context.Context, limit int) ([]int64, error) {
	if !faces.Available {
		return nil, nil
	}

	now := date.Now(ctx).UTC()
	kept, keptArgs := photoKept(now)
	args := append([]any{now.Add(-unrecognizedFor), maxRequeues}, keptArgs...)
	return db.Select[int64](ctx, `
		update photos set recognition_requeues = recognition_requeues + 1
		where id in (
			select photos.id from photos
			join events e on e.id = photos.event_id and e.face_search and e.deleted_at is null
			left join photo_sessions s on s.id = photos.photo_session_id
			where photos.recognized_at is null and photos.created_at < ? and photos.recognition_requeues < ? and `+kept+`
			order by photos.id limit ?
		)
		returning id`,
		append(args, limit)...)
}

// GiveBackRequeues undoes TakeUnrecognizedPhotos' count for photos that never reached the queue or found no
// recognizer to run, so an outage of either doesn't use up their tries.
func GiveBackRequeues(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := model.Query[models.Photo]().WhereIn("id", ids).WhereGt("recognition_requeues", 0).
		Update(ctx, db.Values{"recognition_requeues": db.Raw("recognition_requeues - 1"), "updated_at": db.Raw("updated_at")})
	return err
}

// PhotosToRecognize lists the event's photos waiting for recognition whose visit's gallery hasn't expired: the photos
// to queue when the event's face search is turned on.
func PhotosToRecognize(ctx context.Context, eventID int64) ([]int64, error) {
	return photosKeepingFaces(ctx).WhereEq("event_id", eventID).WhereNull("recognized_at").
		OrderBy("id").Pluck[int64](ctx, "id")
}

func photosKeepingFaces(ctx context.Context) *model.Builder[models.Photo] {
	kept, args := photoKept(date.Now(ctx).UTC())
	return model.Query[models.Photo]().LeftJoin("photo_sessions as s", "s.id", "=", "photo_session_id").WhereRaw(kept, args...)
}

// ForgetFaces deletes everything recognition learned about an event's guests, for when its face search is turned
// off or the event is deleted: guests only agree to face search for as long as it's on. Its photos wait to be
// recognized again, should face search be turned back on.
func ForgetFaces(ctx context.Context, eventID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// The lock recognition takes, so a photo being recognized now can't add a face after this.
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", eventID); err != nil {
			return err
		}
		if _, err := model.Query[models.PhotoFace]().WhereEq("event_id", eventID).Delete(ctx); err != nil {
			return err
		}
		// Their merges go with them.
		if _, err := model.Query[models.Guest]().WhereEq("event_id", eventID).Delete(ctx); err != nil {
			return err
		}
		_, err := model.Query[models.Photo]().WhereEq("event_id", eventID).
			Update(ctx, db.Values{"recognized_at": nil, "recognition_requeues": 0, "updated_at": db.Raw("updated_at")})
		return err
	})
}

// ForgetExpiredFaces deletes the faces in photos whose face data may no longer be kept (photoKept), and the guests
// left with no face. A guest still in a visit guests can see keeps their fingerprint and portrait until that visit
// expires too: an event's visits expire within a day or so of each other.
func ForgetExpiredFaces(ctx context.Context) error {
	now := date.Now(ctx).UTC()
	kept, keptArgs := photoKept(now)
	expired := model.Query[models.PhotoFace]().
		Join("photos", "photos.id", "=", "photo_id").
		LeftJoin("photo_sessions as s", "s.id", "=", "photos.photo_session_id").
		WhereRaw("not "+kept, keptArgs...)
	events, err := expired.Distinct().OrderBy("event_id").Pluck[int64](ctx, "event_id")
	if err != nil {
		return err
	}
	for _, eventID := range events {
		if err := db.Transaction(ctx, func(ctx context.Context) error {
			// The lock recognition takes, before touching any face, so the two never wait on each other.
			if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", eventID); err != nil {
				return err
			}
			ids := expired.WhereEq("event_id", eventID).Select("id")
			if _, err := model.Query[models.PhotoFace]().WhereIn("id", ids).Delete(ctx); err != nil {
				return err
			}
			_, err := model.Query[models.Guest]().WhereEq("event_id", eventID).DoesntHave("faces").Delete(ctx)
			return err
		}); err != nil {
			return err
		}
	}

	return nil
}
