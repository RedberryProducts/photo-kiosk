package photosessions

import (
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type OfflineSession struct {
	SessionID  uuid.UUID `json:"session_id"`
	CapturedAt time.Time `json:"captured_at"`
}

func (f *OfflineSession) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.SessionID, rule.Required),
		rule.Field(&f.CapturedAt, rule.Required, rule.BeforeOrEqual(date.Now(r).Add(time.Minute))),
	), nil
}

func StoreOffline(r *web.Request) *web.Response {
	form, err := r.Validate[OfflineSession]()
	if err != nil {
		return web.Fail(err)
	}
	if form.SessionID[6]>>4 != 4 || form.SessionID[8]>>6 != 2 {
		return web.Abort(http.StatusUnprocessableEntity)
	}
	kioskID := r.User[models.Kiosk]().ID
	// A retry can acknowledge an existing visit even after the event closes.
	// Each new photo still requires an active assignment.
	existing, err := model.Find[models.PhotoSession](r, form.SessionID)
	if err == nil {
		if existing.KioskID != kioskID || !actions.OfflineVisit(existing) {
			return web.Abort(http.StatusConflict)
		}
		return web.JSON(existing)
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}
	eventID, err := actions.ActiveEventForCapture(r, kioskID, form.CapturedAt)
	if err != nil {
		return web.Fail(err)
	}
	if eventID == nil {
		return web.Abortf(http.StatusForbidden, "No active assignment covers this capture.")
	}
	// The prefix keeps these URLs separate from legacy random base32 tokens.
	token := "k-" + form.SessionID.String()
	session, created, err := actions.StartPhotoSession(r, form.SessionID, kioskID, *eventID, &token)
	if err != nil {
		return web.Fail(err)
	}
	if session.KioskID != kioskID || session.EventID != *eventID || !actions.OfflineVisit(session) {
		return web.Abort(http.StatusConflict)
	}
	if created {
		return web.Created(session)
	}
	return web.JSON(session)
}
