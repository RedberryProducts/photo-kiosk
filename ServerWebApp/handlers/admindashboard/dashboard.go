package admindashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	now := date.Now(r).UTC()
	kiosks, err := model.Query[models.Kiosk]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	assignments, err := models.CurrentKioskAssignments(now).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	events, err := models.Events().Where("ends_at", ">", now).
		OrderBy("starts_at").OrderBy("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"kiosk_count": kiosks, "assignment_count": assignments, "events": events, "now": now,
	})
}
