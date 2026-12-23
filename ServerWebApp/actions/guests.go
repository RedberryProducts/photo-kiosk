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

// TakeUnrecognizedPhotos lists up to limit photos still waiting for recognition, and counts this as one of their
// requeues: photos stored before recognition existed, and photos whose recognition failed every try. None in a
// build that can't recognize faces. A photo still waiting in a long queue may be listed again; the job does
// nothing for a photo already recognized.
func TakeUnrecognizedPhotos(ctx context.Context, limit int) ([]int64, error) {
	if !faces.Available {
		return nil, nil
	}

	return db.Select[int64](ctx, `
		update photos set recognition_requeues = recognition_requeues + 1
		where id in (
			select id from photos
			where recognized_at is null and created_at < ? and recognition_requeues < ?
			order by id limit ?
		)
		returning id`,
		date.Now(ctx).Add(-unrecognizedFor).UTC(), maxRequeues, limit)
}

// GiveBackRequeues undoes TakeUnrecognizedPhotos' count for photos that never reached the queue, so a queue outage
// doesn't use up their tries.
func GiveBackRequeues(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := db.Table("photos").WhereIn("id", ids).WhereGt("recognition_requeues", 0).Decrement(ctx, "recognition_requeues", 1)
	return err
}
