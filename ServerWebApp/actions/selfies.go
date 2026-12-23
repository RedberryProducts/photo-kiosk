package actions

import (
	"context"
	"errors"
	"image"
	"log/slog"
	"time"
	"uuid"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/faces"
	"app/models"
	"app/services"
)

// What a selfie search found.
const (
	SelfieSearchPending  = "pending"
	SelfieSearchFound    = "found"
	SelfieSearchNotFound = "not_found"
	SelfieSearchNoFace   = "no_face"
	// SelfieSearchManyFaces is a selfie with more than one face of about the same size: we won't guess who's asking.
	SelfieSearchManyFaces = "many_faces"
	// SelfieSearchUnreadable is a file that isn't an image we can open.
	SelfieSearchUnreadable = "unreadable"
	SelfieSearchFailed     = "failed"
)

// bystander is how small, against the largest face, a face may be and still not count as a second person: a
// face far in the back of a selfie is someone walking past.
const bystander = 0.25

// selfieSearchFor is how long a search's answer is kept.
const selfieSearchFor = time.Hour

// SelfieSearch is a guest looking for themselves in an event's photos with a selfie.
type SelfieSearch struct {
	EventID int64  `json:"event_id"`
	Status  string `json:"status"`
	GuestID *int64 `json:"guest_id"`
	// Path is where the selfie waits for the queue; it is deleted once searched.
	Path string `json:"path"`
}

func selfieSearchKey(id uuid.UUID) string {
	return "selfie-searches:" + id.String()
}

// StartSelfieSearch stores the selfie until the queue looks at it.
func StartSelfieSearch(ctx context.Context, eventID int64, selfie *web.Upload) (uuid.UUID, error) {
	path, err := selfie.Store(ctx, storage.From(ctx), "selfies")
	if err != nil {
		return uuid.UUID{}, err
	}
	id := uuid.NewV4()
	search := SelfieSearch{EventID: eventID, Status: SelfieSearchPending, Path: path}
	if err := cache.Put(ctx, selfieSearchKey(id), search, selfieSearchFor); err != nil {
		return uuid.UUID{}, deleteSelfie(ctx, path, err)
	}

	return id, nil
}

// SelfieSearchOf reads a search; false when there is none, or it expired.
func SelfieSearchOf(ctx context.Context, id uuid.UUID) (SelfieSearch, bool, error) {
	return cache.Get[SelfieSearch](ctx, selfieSearchKey(id))
}

// FindSelfie matches the face of a selfie against the event's guests, refusing a selfie of several people. The
// selfie is deleted either way and never joins a guest, so the search learns nothing and keeps nothing.
func FindSelfie(ctx context.Context, id uuid.UUID) (err error) {
	search, ok, err := SelfieSearchOf(ctx, id)
	if err != nil || !ok || search.Status != SelfieSearchPending {
		return err
	}
	defer func() { err = deleteSelfie(ctx, search.Path, err) }()
	// The search waited on the queue: face search may have been turned off, or the event deleted, since the guest
	// sent it. Their face is then never looked at.
	if on, err := faceSearchOn(ctx, search.EventID); err != nil || !on {
		if err != nil {
			return err
		}
		return finishSelfieSearch(ctx, id, search, SelfieSearchFailed, nil)
	}

	contents, err := storage.Get(ctx, search.Path)
	if err != nil {
		return err
	}
	img, err := decodeImage(contents)
	if err != nil {
		slog.WarnContext(ctx, "A selfie couldn't be read to look for faces in.", "error", err)
		return finishSelfieSearch(ctx, id, search, SelfieSearchUnreadable, nil)
	}

	finder, err := services.From(ctx).Faces()
	if err != nil {
		return err
	}
	found, err := finder.Find(img)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return finishSelfieSearch(ctx, id, search, SelfieSearchNoFace, nil)
	}
	largest := found[0]
	for _, face := range found[1:] {
		if area(face.Box) > area(largest.Box) {
			largest = face
		}
	}
	for _, face := range found {
		if face.Box != largest.Box && float64(area(face.Box)) >= bystander*float64(area(largest.Box)) {
			return finishSelfieSearch(ctx, id, search, SelfieSearchManyFaces, nil)
		}
	}

	guests, err := listedGuests(ctx, search.EventID)
	if err != nil {
		return err
	}
	galleries := make([][][]float32, len(guests))
	for i, guest := range guests {
		galleries[i] = guest.Embeddings.V
	}
	if i, similarity := faces.Closest(galleries, largest.Embedding); i >= 0 && similarity >= faces.SameGuest {
		return finishSelfieSearch(ctx, id, search, SelfieSearchFound, &guests[i].ID)
	}

	return finishSelfieSearch(ctx, id, search, SelfieSearchNotFound, nil)
}

// listedGuests are the event's guests with a visit the gallery lists, so a selfie never leads to an empty list.
func listedGuests(ctx context.Context, eventID int64) ([]models.Guest, error) {
	return db.Select[models.Guest](ctx, `
		select g.id, g.event_id, g.embeddings, g.created_at, g.updated_at
		from guests g where g.event_id = ? and `+hasListedVisit+`
		order by g.id`, eventID, models.PhotoSessionCompleted, date.Now(ctx).UTC())
}

func area(box image.Rectangle) int {
	return box.Dx() * box.Dy()
}

// FailSelfieSearch ends a search the queue couldn't finish, and deletes its selfie.
func FailSelfieSearch(ctx context.Context, id uuid.UUID) error {
	search, ok, err := SelfieSearchOf(ctx, id)
	if err != nil || !ok || search.Status != SelfieSearchPending {
		return err
	}

	return deleteSelfie(ctx, search.Path, finishSelfieSearch(ctx, id, search, SelfieSearchFailed, nil))
}

func finishSelfieSearch(ctx context.Context, id uuid.UUID, search SelfieSearch, status string, guestID *int64) error {
	search.Status, search.GuestID, search.Path = status, guestID, ""

	return cache.Put(ctx, selfieSearchKey(id), search, selfieSearchFor)
}

// SweepSelfies deletes every selfie older than a search can take, whatever happened to its search: the cache entry
// may be gone, the queue may have lost the job, or a deletion may have failed. Run on a schedule, it retries until
// every one is gone, so no selfie outlives its search by much.
func SweepSelfies(ctx context.Context) (int, error) {
	cutoff := date.Now(ctx).Add(-selfieSearchFor)
	swept := 0
	var errs []error
	for path, err := range storage.Files(ctx, "selfies") {
		if err != nil {
			return swept, err
		}
		modified, err := storage.LastModified(ctx, path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if modified.After(cutoff) {
			continue
		}
		if err := storage.Delete(ctx, path); err != nil {
			errs = append(errs, err)
			continue
		}
		swept++
	}

	return swept, errors.Join(errs...)
}

// deleteSelfie removes a selfie, keeping err if there was one already.
func deleteSelfie(ctx context.Context, path string, err error) error {
	if path == "" {
		return err
	}
	if deleteErr := storage.Delete(context.WithoutCancel(ctx), path); deleteErr != nil && err == nil {
		return deleteErr
	}

	return err
}
