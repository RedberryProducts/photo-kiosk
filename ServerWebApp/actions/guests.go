package actions

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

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
	portraits, err := db.Select[string](ctx, `
		select 'data:image/jpeg;base64,' || translate(encode(g.thumbnail, 'base64'), E'\n', '')
		from guests g where g.id = ? and g.event_id = ? and `+hasListedVisit,
		guestID, eventID, models.PhotoSessionCompleted, date.Now(ctx).UTC())
	if err != nil || len(portraits) == 0 {
		return "", err
	}

	return portraits[0], nil
}

// hasListedVisit holds for a guest g seen on a completed, numbered visit whose gallery hasn't expired; its
// arguments are the completed status and now.
const hasListedVisit = `exists (
	select 1 from photo_faces f
	join photos p on p.id = f.photo_id
	join photo_sessions s on s.id = p.photo_session_id
	where f.guest_id = g.id and s.status = ? and s.report_number is not null and s.gallery_expires_at > ?)`

// MergedGuest is the guest of the event that a merged guest became, if it was merged.
func MergedGuest(ctx context.Context, eventID, guestID int64) (int64, bool, error) {
	ids, err := db.Select[int64](ctx, `
		select m.merged_into from guest_merges m join guests g on g.id = m.merged_into
		where m.guest_id = ? and g.event_id = ?`, guestID, eventID)
	if err != nil || len(ids) == 0 {
		return 0, false, err
	}

	return ids[0], true, nil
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

// photoKept is SQL that holds while the face data of photo p (left joined to its session s) may be kept: until its
// visit's gallery expires, a day for a visit never finished, and a visit's lifetime for a photo outside any visit.
// Its arguments go with it.
func photoKept(now time.Time) (string, []any) {
	return `(case
		when s.id is null then p.created_at > ?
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
			select p.id from photos p
			join events e on e.id = p.event_id and e.face_search and e.deleted_at is null
			left join photo_sessions s on s.id = p.photo_session_id
			where p.recognized_at is null and p.created_at < ? and p.recognition_requeues < ? and `+kept+`
			order by p.id limit ?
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
	_, err := db.Table("photos").WhereIn("id", ids).WhereGt("recognition_requeues", 0).Decrement(ctx, "recognition_requeues", 1)
	return err
}

// PhotosToRecognize lists the event's photos waiting for recognition whose visit's gallery hasn't expired: the photos
// to queue when the event's face search is turned on.
func PhotosToRecognize(ctx context.Context, eventID int64) ([]int64, error) {
	kept, keptArgs := photoKept(date.Now(ctx).UTC())
	return db.Select[int64](ctx, `
		select p.id from photos p
		left join photo_sessions s on s.id = p.photo_session_id
		where p.event_id = ? and p.recognized_at is null and `+kept+`
		order by p.id`, append([]any{eventID}, keptArgs...)...)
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
		if _, err := db.Exec(ctx, "delete from photo_faces where event_id = ?", eventID); err != nil {
			return err
		}
		// Their merges go with them.
		if _, err := db.Exec(ctx, "delete from guests where event_id = ?", eventID); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "update photos set recognized_at = null, recognition_requeues = 0 where event_id = ?", eventID)
		return err
	})
}

// ForgetExpiredFaces deletes the faces in photos whose face data may no longer be kept (photoKept), and the guests
// left with no face. A guest still in a visit guests can see keeps their fingerprint and portrait until that visit
// expires too: an event's visits expire within a day or so of each other.
func ForgetExpiredFaces(ctx context.Context) error {
	now := date.Now(ctx).UTC()
	kept, keptArgs := photoKept(now)
	events, err := db.Select[int64](ctx, `
		select distinct f.event_id from photo_faces f
		join photos p on p.id = f.photo_id
		left join photo_sessions s on s.id = p.photo_session_id
		where not `+kept+`
		order by f.event_id`, keptArgs...)
	if err != nil {
		return err
	}
	for _, eventID := range events {
		if err := db.Transaction(ctx, func(ctx context.Context) error {
			// The lock recognition takes, before touching any face, so the two never wait on each other.
			if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", eventID); err != nil {
				return err
			}
			if _, err := db.Exec(ctx, `
				delete from photo_faces where id in (
					select f.id from photo_faces f
					join photos p on p.id = f.photo_id
					left join photo_sessions s on s.id = p.photo_session_id
					where f.event_id = ? and not `+kept+`
				)`, append([]any{eventID}, keptArgs...)...); err != nil {
				return err
			}
			_, err := db.Exec(ctx, `
				delete from guests g where g.event_id = ?
					and not exists (select 1 from photo_faces f where f.guest_id = g.id)`, eventID)
			return err
		}); err != nil {
			return err
		}
	}

	return nil
}
