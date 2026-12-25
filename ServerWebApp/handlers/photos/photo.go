package photos

import (
	"log/slog"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/kiosk"
	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	format, err := r.Bind[struct {
		PhotoSessionID *string `json:"photo_session_id"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if format.PhotoSessionID != nil {
		return storeSessionPhoto(r)
	}

	kioskID := kiosk.Current(r).ID
	eventID, err := actions.ActiveEventID(r, kioskID)
	if err != nil {
		return web.Fail(err)
	}
	if eventID == nil {
		return web.Abortf(http.StatusForbidden, "This kiosk has no active event assignment.")
	}

	form, err := r.Validate[StorePhoto]()
	if err != nil {
		return web.Fail(err)
	}
	if form.EventID != *eventID {
		return web.Abortf(http.StatusForbidden, "This kiosk is not assigned to the requested event.")
	}

	photo, err := actions.StorePhoto(r, actions.StorePhotoInput{
		Photo:         form.Photo,
		KioskID:       kioskID,
		EventID:       *eventID,
		ClientPhotoID: form.ClientPhotoID,
		CapturedAt:    form.CapturedAt,
	})
	if err != nil {
		return web.Fail(err)
	}
	if photo.EventID != *eventID {
		return web.Abortf(http.StatusConflict, "This photo ID was already used for a different event.")
	}

	recognize(r, photo.ID)

	return web.JSON(map[string]any{"data": photo})
}

// recognize queues the photo's faces, so guests can find it. A re-sent photo queues it again, which retries a
// recognition that failed; recognizing a photo twice still counts it once. A queue that can't take the job
// doesn't fail the upload, which is stored: the recognize-missed-photos schedule queues the photo later.
func recognize(r *web.Request, photoID int64) {
	if _, err := queue.Dispatch(r, jobs.RecognizeFaces{PhotoID: photoID}); err != nil {
		slog.WarnContext(r, "A photo's recognition couldn't be queued.", "photo", photoID, "error", err)
	}
}

func storeSessionPhoto(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSessionPhoto]()
	if err != nil {
		return web.Fail(err)
	}
	kioskID := kiosk.Current(r).ID
	session, err := model.Find[models.PhotoSession](r, form.PhotoSessionID)
	if err != nil {
		return web.Fail(err)
	}
	if session.KioskID != kioskID {
		return web.Abortf(http.StatusForbidden, "This photo session belongs to another kiosk.")
	}

	// A retry must succeed even after the assignment ends, so the slot is checked first.
	position := int16(form.Position)
	existing, err := model.Query[models.Photo]().
		WhereEq("photo_session_id", session.ID).
		WhereEq("position", position).First(r)
	if err == nil {
		recognize(r, existing.ID)
		return web.JSON(map[string]any{"data": existing})
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	var eventID *int64
	if actions.OfflineVisit(session) {
		eventID, err = actions.EventAtCapture(r, kioskID, form.CapturedAt)
	} else {
		eventID, err = actions.ActiveEventID(r, kioskID)
	}
	if err != nil {
		return web.Fail(err)
	}
	if eventID == nil || *eventID != session.EventID {
		return web.Abortf(http.StatusForbidden, "This kiosk is not assigned to the session's event.")
	}
	if session.Status == models.PhotoSessionCompleted {
		return web.Abortf(http.StatusConflict, "This photo session is already completed.")
	}
	if actions.PhotoSessionAbandoned(r, session) {
		return web.Abortf(http.StatusGone, "This photo session was abandoned; start a new one.")
	}

	photo, err := actions.StoreSessionPhoto(r, actions.StoreSessionPhotoInput{
		Photo:      form.Photo,
		Session:    session,
		Position:   position,
		CapturedAt: form.CapturedAt,
	})
	if err != nil {
		return web.Fail(err)
	}
	recognize(r, photo.ID)

	return web.JSON(map[string]any{"data": photo})
}
