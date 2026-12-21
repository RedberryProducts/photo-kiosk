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
	"app/handlers/adminusers"
	"app/handlers/events"
	"app/handlers/kioskassignments"
	"app/handlers/kioskreboots"
	"app/handlers/kioskrefills"
	"app/handlers/kiosks"
	"app/handlers/kiosktexts"
	"app/handlers/sessiongallery"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Prefix("/admin").Group(func(route *routing.Router) {
		route.Get("/login", adminsessions.Create).Name("login")
		route.Post("/login", adminsessions.Store).Name("admin.login.store")
		route.Post("/logout", adminsessions.Destroy).Middleware(auth.Authenticate{}).Name("admin.logout")

		route.Middleware(auth.Authenticate{}, web.MiddlewareFunc(adminpanel.Protect)).Group(func(route *routing.Router) {
			route.Get("/", admindashboard.Show).Name("dashboard")
			route.Get("/users", adminusers.Index).Name("admin.users.index")
			route.Get("/users/create", adminusers.Create)
			route.Post("/users", adminusers.Store)
			route.Get("/users/{user}/edit", adminusers.Edit).Where("user", routing.Number)
			route.Put("/users/{user}", adminusers.Update).Where("user", routing.Number)
			route.Delete("/users/{user}", adminusers.Destroy).Where("user", routing.Number)
			route.Get("/kiosks", kiosks.Index).Name("admin.kiosks.index")
			route.Post("/kiosks", kiosks.Store).Name("admin.kiosks.store")
			route.Put("/kiosks/{kiosk}", kiosks.Update).Where("kiosk", routing.Number)
			route.Post("/kiosks/{kiosk}/reboot", kioskreboots.Store).Where("kiosk", routing.Number)
			route.Post("/kiosks/{kiosk}/refill", kioskrefills.Store).Where("kiosk", routing.Number)
			route.Get("/kiosks/{kiosk}/test-sms", kiosktexts.Show).Where("kiosk", routing.Number).
				Middleware(middleware.ThrottlePerMinute(3).WithBucket("test-sms"))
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
	})
	route.Get("/events/{event}", events.Show).
		Name("events.show").
		Where("event", routing.Number)
	route.Get("/gallery/{event:slug}", events.Show).Name("gallery.show")
	route.Get("/s/{share_token}", sessiongallery.Show).Name("session-gallery.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
