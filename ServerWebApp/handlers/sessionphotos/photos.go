// Package sessionphotos serves a guest's photos from the gallery's own origin, so the page can frame them on a canvas.
package sessionphotos

import (
	"log/slog"
	"net/http"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	session, err := actions.SharedPhotoSession(r, r.PathValue("share_token"))
	if err != nil {
		return web.Fail(err)
	}
	position, err := strconv.ParseInt(r.PathValue("position"), 10, 16)
	if err != nil {
		slog.DebugContext(r, "Could not parse the photo position.", "error", err)
		return web.Abort(http.StatusNotFound)
	}
	photo, err := model.Query[models.Photo]().
		WhereEq("photo_session_id", session.ID).
		WhereEq("position", position).First(r)
	if err != nil {
		return web.Fail(err)
	}

	if r.URL.Query().Get("size") == "card" {
		card, err := actions.CardImage(r, photo)
		if err != nil {
			return web.Fail(err)
		}
		// A card never changes, and the gallery shows the same 24 of them on every visit.
		return web.DiskFile(storage.From(r), card).WithHeader("Cache-Control", "private, max-age=86400")
	}

	return web.DiskFile(storage.From(r), photo.StoragePath)
}
