package actions

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

// maxFoundPhotos caps how many photos of one guest a search answers with.
const maxFoundPhotos = 100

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

// GuestPhotos returns the photos of an event a guest is in, newest first. A
// guest of another event, or one merged into another meanwhile, has none.
func GuestPhotos(ctx context.Context, eventID, guestID int64) ([]models.Photo, error) {
	ids, err := db.Select[int64](ctx, `
		select distinct photo_id from photo_faces where event_id = ? and guest_id = ?`, eventID, guestID)
	if err != nil || len(ids) == 0 {
		return []models.Photo{}, err
	}

	return model.Query[models.Photo]().
		WhereEq("event_id", eventID).
		WhereIn("id", ids).
		OrderByDesc("captured_at").
		OrderByDesc("id").
		Limit(maxFoundPhotos).
		Get(ctx)
}

// FoundPhoto is a photo a guest found themselves in, with a link that expires.
type FoundPhoto struct {
	ID         int64     `json:"id"`
	URL        string    `json:"url"`
	CapturedAt time.Time `json:"captured_at"`
}

// FoundPhotos links each photo for the given lifetime.
func FoundPhotos(ctx context.Context, photos []models.Photo, lifetime time.Duration) ([]FoundPhoto, error) {
	found := make([]FoundPhoto, 0, len(photos))
	for _, photo := range photos {
		link, err := storage.TemporaryURL(ctx, photo.StoragePath, lifetime)
		if err != nil {
			return nil, err
		}
		found = append(found, FoundPhoto{ID: photo.ID, URL: link, CapturedAt: photo.CapturedAt})
	}

	return found, nil
}

// GuestPortrait is a guest's face as a data: URL, or "" for no guest of the event.
func GuestPortrait(ctx context.Context, eventID, guestID int64) (string, error) {
	portraits, err := db.Select[string](ctx, `
		select 'data:image/jpeg;base64,' || translate(encode(thumbnail, 'base64'), E'\n', '')
		from guests where id = ? and event_id = ?`, guestID, eventID)
	if err != nil || len(portraits) == 0 {
		return "", err
	}

	return portraits[0], nil
}
