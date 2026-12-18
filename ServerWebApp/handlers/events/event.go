package events

import (
	"app/models"

	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return web.Fail(err)
	}

	photo, err := model.Query[models.Photo]().
		WhereEq("event_id", event.ID).
		OrderByDesc("captured_at").
		OrderByDesc("id").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	gallery, err := buildGalleryEvent(r, event, photo)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(gallery)
}
