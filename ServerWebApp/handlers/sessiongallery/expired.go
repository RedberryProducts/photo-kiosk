package sessiongallery

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Expired is the page for a visit link that leads nowhere: unknown, unfinished and expired links all get it, with
// the same words and a way back to a gallery. It names the visit's event when the link had one, which share tokens
// make safe: they're random and can't be guessed. JSON clients get a plain 404.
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

// expiredFor is Expired for a share token: the event of its visit, or of the latest event when the token is unknown.
func expiredFor(r *web.Request, shareToken string) *web.Response {
	event, err := models.Events().
		WhereRaw("id = (select event_id from photo_sessions where share_token = ?)", shareToken).First(r)
	if db.IsNotFound(err) {
		event, err = models.Events().Where("starts_at", "<=", date.Now(r).UTC()).OrderByDesc("starts_at").First(r)
	}
	if db.IsNotFound(err) {
		return Expired(r, nil)
	}
	if err != nil {
		return web.Fail(err)
	}

	return Expired(r, &event)
}
