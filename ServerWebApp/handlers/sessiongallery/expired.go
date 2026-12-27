package sessiongallery

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Expired handles expired visits and unavailable numbered gallery links.
func Expired(r *web.Request, event *models.Event) *web.Response {
	if r.ExpectsJSON() {
		return web.Abort(http.StatusNotFound)
	}
	props := inertia.Props{"galleryUrl": nil, "venue": nil}
	if event != nil {
		props["galleryUrl"] = "/gallery/" + event.Slug
		props["venue"] = event.Name + " \u00a0/\u00a0 " + event.StartsAt.In(actions.GalleryLocation).Format("02.01.2006")
	}

	return inertia.Render("GalleryExpired", props).WithStatus(http.StatusNotFound)
}

// Only completed visits can expire. A QR may be printed before the server knows its token.
func expiredFor(r *web.Request, shareToken string) *web.Response {
	sessions := model.Query[models.PhotoSession]().WhereEq("share_token", shareToken).
		WhereEq("status", models.PhotoSessionCompleted).Select("event_id")
	event, err := model.Query[models.Event]().WhereIn("id", sessions).First(r)
	if db.IsNotFound(err) {
		if r.ExpectsJSON() {
			return web.JSON(map[string]string{"message": "Images are being uploaded"}).WithStatus(http.StatusNotFound).WithHeader("Cache-Control", "no-store")
		}
		return inertia.Render("GalleryUploading", inertia.Props{}).WithHeader("Cache-Control", "no-store")
	}
	if err != nil {
		return web.Fail(err)
	}

	if event.DeletedAt != nil {
		return Expired(r, nil)
	}
	return Expired(r, &event)
}
