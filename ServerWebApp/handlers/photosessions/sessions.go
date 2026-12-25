package photosessions

import (
	"context"
	"net/http"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/kiosk"
	"app/models"
)

type StoreSession struct {
	SessionID uuid.UUID `json:"session_id"`
	EventID   int64     `json:"event_id"`
}

func (f *StoreSession) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SessionID, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if f.SessionID == (uuid.UUID{}) {
				return field.Fail("The :attribute must be a non-zero UUID.")
			}
			return nil
		})),
		rule.Field(&f.EventID, rule.Required, rule.Min(1)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSession]()
	if err != nil {
		return web.Fail(err)
	}
	kioskID := kiosk.Current(r).ID

	created := false
	session, err := model.Find[models.PhotoSession](r, form.SessionID)
	if db.IsNotFound(err) {
		eventID, assignmentErr := actions.ActiveEventID(r, kioskID)
		if assignmentErr != nil {
			return web.Fail(assignmentErr)
		}
		if eventID == nil {
			return web.Abortf(http.StatusForbidden, "This kiosk has no active event assignment.")
		}
		if form.EventID != *eventID {
			return web.Abortf(http.StatusForbidden, "This kiosk is not assigned to the requested event.")
		}
		session, created, err = actions.StartPhotoSession(r, form.SessionID, kioskID, *eventID, nil)
	}
	if err != nil {
		return web.Fail(err)
	}

	if session.KioskID != kioskID {
		return web.Abortf(http.StatusForbidden, "This photo session belongs to another kiosk.")
	}
	if session.EventID != form.EventID {
		return web.Abortf(http.StatusConflict, "This session ID was already used for a different event.")
	}
	if created {
		return web.Created(session)
	}
	return web.JSON(session)
}
