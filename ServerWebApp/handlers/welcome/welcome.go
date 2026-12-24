package welcome

import (
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Show opens the main event's gallery, or lists the events when none is main.
func Show(r *web.Request) *web.Response {
	main, err := models.Events().WhereEq("is_main", true).First(r)
	if err == nil {
		return web.Redirect("/gallery/" + main.Slug)
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	events, err := models.Events().OrderByDesc("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Events/Index", inertia.Props{
		"events": events,
	})
}
