package completion

import (
	"errors"
	"net/http"
	"uuid"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/kiosk"
	"app/models"
)

type completedSession struct {
	SessionID         uuid.UUID `json:"session_id"`
	Status            string    `json:"status"`
	EventGalleryURL   string    `json:"event_gallery_url"`
	SessionGalleryURL string    `json:"session_gallery_url"`
	ReportNumber      *int      `json:"report_number"`
}

type CompleteSession struct {
	Roast  string        `json:"roast"`
	Damage *reportDamage `json:"damage"`
}

func (f *CompleteSession) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Roast, rule.Max(500)))
}

// reportDamage is the rest of the damage report, which a kiosk from before it was sent leaves out.
type reportDamage models.Damage

// damageLimit is how long each part of the report may be; the kiosk cuts longer ones to it.
const damageLimit = 200

func (d *reportDamage) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.ItemA, rule.Required, rule.Max(damageLimit)),
		rule.Field(&d.ItemB, rule.Required, rule.Max(damageLimit)),
		rule.Field(&d.Condition, rule.Required, rule.Max(damageLimit)),
		rule.Field(&d.Repair, rule.Required, rule.Max(damageLimit)),
		rule.Field(&d.Warranty, rule.Required, rule.Max(damageLimit)),
		rule.Field(&d.BrightSide, rule.Required, rule.Max(damageLimit)),
	)
}

// Store completes a photo session. It skips the assignment check: the photos are already in,
// and the guest still needs the QR code.
func Store(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.PhotoSession](r, "session")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CompleteSession]()
	if err != nil {
		return web.Fail(err)
	}
	if session.KioskID != kiosk.Current(r).ID {
		return web.Abortf(http.StatusForbidden, "This photo session belongs to another kiosk.")
	}

	session, err = actions.CompletePhotoSession(r, session.ID, form.Roast, (*models.Damage)(form.Damage))
	if errors.Is(err, actions.ErrPhotoSessionIncomplete) {
		return web.Abortf(http.StatusConflict, "Both photos must be uploaded before the session is completed.")
	}
	if errors.Is(err, actions.ErrPhotoSessionAbandoned) {
		return web.Abortf(http.StatusGone, "This photo session was abandoned and can't be completed.")
	}
	if err != nil {
		return web.Fail(err)
	}
	event, err := model.Find[models.Event](r, session.EventID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(completedSession{
		SessionID:         session.ID,
		Status:            session.Status,
		EventGalleryURL:   actions.EventGalleryURL(r, event),
		SessionGalleryURL: actions.SessionGalleryURL(r, *session.ShareToken),
		ReportNumber:      session.ReportNumber,
	})
}
