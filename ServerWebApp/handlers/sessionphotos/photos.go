// Package sessionphotos serves a guest's photos from the gallery's own origin, so the page can frame them on a canvas.
package sessionphotos

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/date"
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

	// A photo never changes, and the gallery shows the same 24 cards on every visit, but a browser must not keep
	// one past the gallery's expiry.
	lifetime := min(24*time.Hour, session.GalleryExpiresAt.Sub(date.Now(r).UTC()))
	cache := "private, max-age=" + strconv.Itoa(max(0, int(lifetime.Seconds())))

	path := photo.StoragePath
	if r.URL.Query().Get("size") == "card" {
		if path, err = actions.CardImage(r, photo); err != nil {
			return web.Fail(err)
		}
	}

	return web.DiskFile(storage.From(r), path).WithHeader("Cache-Control", cache)
}
