// Package kiosk serves the API a kiosk calls with its own token.
package kiosk

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// API reads assignments from the writer so detachments take effect immediately.
func API(r *web.Request, next web.Next) *web.Response {
	res := next(r.WithContext(db.ReadFromWriter(r)))
	if errors.Is(res.Cause(), auth.ErrUnauthenticated) {
		return web.Abortf(http.StatusUnauthorized, "A valid kiosk token is required.").WithHeader("WWW-Authenticate", "Bearer")
	}
	return res
}

func FromToken(r *web.Request) (*models.Kiosk, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}
	kiosk, err := models.Kiosks().WhereEq("token_hash", models.HashKioskToken(token)).First(r)
	return auth.Found(&kiosk, err)
}

// Show tells a kiosk who it is and which event it serves; a nil event means it must stay blocked.
func Show(r *web.Request) *web.Response {
	kiosk := r.User[models.Kiosk]()
	eventID, err := actions.ActiveEventID(r, kiosk.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"kiosk_id":          kiosk.ID,
		"printing_disabled": kiosk.PrintingDisabled,
		"name":              kiosk.Name,
		"event_id":          eventID,
	})
}

// Channel is the private channel a kiosk and its web terminal talk on.
func Channel(kioskID int64) string {
	return "kiosk." + strconv.FormatInt(kioskID, 10)
}
