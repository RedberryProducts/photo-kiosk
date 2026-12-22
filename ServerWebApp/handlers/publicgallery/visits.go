package publicgallery

import (
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/gallerylist"
	"app/handlers/sessiongallery"
	"app/models"
)

// Show opens a visit by its report number, the public permalink a card or a search leads to.
func Show(r *web.Request) *web.Response {
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return web.Fail(err)
	}
	number, err := strconv.ParseInt(r.PathValue("number"), 10, 32)
	if err != nil {
		return sessiongallery.Expired(r, &event)
	}
	session, err := actions.VisitByNumber(r, event.ID, int(number))
	if db.IsNotFound(err) {
		return sessiongallery.Expired(r, &event)
	}
	if err != nil {
		return web.Fail(err)
	}

	return sessiongallery.Render(r, session, gallerylist.FromRequest(r))
}
