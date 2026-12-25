package photosessions

import (
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/kiosk"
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
	kioskID := kiosk.Current(r).ID
	eventID, err := actions.EventAtCapture(r, kioskID, form.CapturedAt)
	if err != nil {
		return web.Fail(err)
	}
	if eventID == nil {
		return web.Abortf(http.StatusForbidden, "No event assignment at capture time.")
	}
	// The prefix keeps these URLs separate from legacy random base32 tokens.
	token := "k-" + form.SessionID.String()
	session, created, err := actions.StartPhotoSession(r, form.SessionID, kioskID, *eventID, &token)
	if err != nil {
		return web.Fail(err)
	}
	if session.KioskID != kioskID || session.EventID != *eventID || session.ShareToken == nil || *session.ShareToken != token {
		return web.Abort(http.StatusConflict)
	}
	if created {
		return web.Created(session)
	}
	return web.JSON(session)
}
