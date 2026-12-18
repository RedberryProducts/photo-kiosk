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

	paginator, err := model.Query[models.Photo]().
		WhereEq("event_id", event.ID).
		OrderByDesc("captured_at").
		OrderByDesc("id").CursorPaginate(r, r.Page(20))

	if err != nil {
		return web.Fail(err)
	}

	gallery, err := buildGalleryEvent(r, event, paginator.Items())
	if err != nil {
		return web.Fail(err)
	}

	gallery.NextPageURL = paginator.NextPageURL()

	return web.JSON(gallery)
}
