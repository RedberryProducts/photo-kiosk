// Package guestphotos lists the photos of one guest, for someone who opened a gallery link of the guest's event.
package guestphotos

import (
	"log/slog"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/actions"
)

func Index(r *web.Request) *web.Response {
	session, err := actions.SharedPhotoSession(r, r.PathValue("share_token"))
	if err != nil {
		return web.Fail(err)
	}
	guestID, err := strconv.ParseInt(r.PathValue("guest"), 10, 64)
	if err != nil {
		slog.DebugContext(r, "Could not parse the guest.", "error", err)
		return web.Abort(http.StatusNotFound)
	}

	photos, err := actions.GuestPhotos(r, session.EventID, guestID)
	if err != nil {
		return web.Fail(err)
	}
	found, err := actions.FoundPhotos(r, photos, actions.SharedLinkLifetime(r, session))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"photos": found})
}
