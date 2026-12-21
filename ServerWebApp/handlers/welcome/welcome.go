package welcome

import (
	"app/models"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	events, err := models.Events().OrderByDesc("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Events/Index", inertia.Props{
		"events": events,
	})
}
