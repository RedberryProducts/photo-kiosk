// Package prints lets a booth report that it printed a receipt for a photo session.
package prints

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/kiosk"
	"app/models"
)

// Store counts the session's receipt. Reporting the same session again is harmless, so the booth can retry.
func Store(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.PhotoSession](r, "session")
	if err != nil {
		return web.Fail(err)
	}
	if session.KioskID != kiosk.Current(r).ID {
		return web.Abortf(http.StatusForbidden, "This photo session belongs to another kiosk.")
	}
	if session.Status != models.PhotoSessionCompleted {
		return web.Abortf(http.StatusConflict, "The photo session is not completed yet.")
	}
	if _, err := actions.RecordPrint(r, session.KioskID, session.ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
