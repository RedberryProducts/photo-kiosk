package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admindashboard"
	"app/handlers/adminevents"
	"app/handlers/adminpanel"
	"app/handlers/adminsessions"
	"app/handlers/events"
	"app/handlers/kioskassignments"
	"app/handlers/kiosks"
	"app/handlers/leaderboards"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	// The page asks again every few seconds; a venue's screens share one address, so the limit leaves room for several.
	route.Get("/events/{event}/leaderboard", leaderboards.Show).Name("events.leaderboard.show").
		Where("event", routing.Number).
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("leaderboard"))
	route.Get("/admin/login", adminsessions.Create).Name("login")
	route.Post("/admin/login", adminsessions.Store).Name("admin.login.store")
	route.Prefix("/admin").Middleware(auth.Authenticate{}, web.MiddlewareFunc(adminpanel.Protect)).Group(func(route *routing.Router) {
		route.Get("/", admindashboard.Show).Name("dashboard")
		route.Get("/kiosks", kiosks.Index).Name("admin.kiosks.index")
		route.Post("/kiosks", kiosks.Store).Name("admin.kiosks.store")
		route.Get("/events", adminevents.Index).Name("admin.events.index")
		route.Get("/events/create", adminevents.Create)
		route.Post("/events", adminevents.Store)
		route.Get("/events/{event}", adminevents.Show).Name("admin.events.show").Where("event", routing.Number)
		route.Get("/events/{event}/edit", adminevents.Edit).Where("event", routing.Number)
		route.Put("/events/{event}", adminevents.Update).Where("event", routing.Number)
		route.Delete("/events/{event}", adminevents.Destroy).Where("event", routing.Number)
		route.Post("/events/{event}/assignments", kioskassignments.Store).Where("event", routing.Number)
		route.Delete("/events/{event}/assignments/{assignment}", kioskassignments.Destroy).Where("event", routing.Number).Where("assignment", routing.Number)
	})
	route.Post("/admin/logout", adminsessions.Destroy).Middleware(auth.Authenticate{}).Name("admin.logout")
	route.Get("/events/{event}", events.Show).
		Name("events.show").
		Where("event", routing.Number)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
