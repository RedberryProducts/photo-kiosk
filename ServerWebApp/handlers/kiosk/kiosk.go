// Package kiosk serves the API a kiosk calls with its own token.
package kiosk

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type contextKey struct{}

// Authenticate resolves the kiosk from its bearer token and refuses the request without one.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	token := r.BearerToken()
	if token == "" {
		return unauthorized()
	}

	ctx := db.ReadFromWriter(r)
	kiosk, err := models.Kiosks().
		WhereEq("token_hash", models.HashKioskToken(token)).
		First(ctx)
	if db.IsNotFound(err) {
		return unauthorized()
	}
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(context.WithValue(ctx, contextKey{}, kiosk)))
}

// Current returns the kiosk that Authenticate resolved for this request.
func Current(ctx context.Context) models.Kiosk {
	return ctx.Value(contextKey{}).(models.Kiosk)
}

// Show tells a kiosk who it is and which event it serves; a nil event means it must stay blocked.
func Show(r *web.Request) *web.Response {
	kiosk := Current(r)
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

func unauthorized() *web.Response {
	return web.Abortf(http.StatusUnauthorized, "A valid kiosk token is required.").
		WithHeader("WWW-Authenticate", "Bearer")
}
