package events

import (
	"net/http"

	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	event, err := model.Query[models.Event]().
		WhereEq("slug", slug).First(r)

	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}

	if err != nil {
		return web.Fail(err)
	}

	event.Photos, err = model.Query[models.Photo]().
		WhereEq("event_id", event.ID).
		OrderByDesc("captured_at").
		OrderByDesc("id").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	gallery, err := buildGalleryEvent(r, event)

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(gallery)
}
