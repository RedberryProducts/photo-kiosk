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
	"app/handlers/gallery/demo"
	"app/handlers/gallerylist"
	"app/handlers/guestvisits"
	"app/handlers/kioskassignments"
	"app/handlers/kioskdeploys"
	"app/handlers/kioskprinting"
	"app/handlers/kioskreboots"
	"app/handlers/kiosks"
	"app/handlers/publicgallery"
	"app/handlers/selfiesearches"
	"app/handlers/sessiongallery"
	"app/handlers/sessionphotos"
	"app/handlers/visitsearches"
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
			route.Put("/kiosks/{kiosk}/printing", kioskprinting.Update).Where("kiosk", routing.Number)
			route.Delete("/kiosks/{kiosk}", kiosks.Destroy).Where("kiosk", routing.Number)
			route.Post("/kiosks/{kiosk}/reboot", kioskreboots.Store).Where("kiosk", routing.Number)
			route.Post("/kiosks/{kiosk}/deploy", kioskdeploys.Store).Where("kiosk", routing.Number)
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
	route.Get("/gallery/{event:slug}", publicgallery.Index).Name("gallery.show").
		Middleware(gallerylist.ThrottleSearches{})
	// Guests are counted by IP address, and a venue's Wi-Fi is one address for the whole party.
	route.Get("/gallery/{event:slug}/find", visitsearches.Index).Name("gallery.find").
		Middleware(middleware.ThrottlePerMinute(300).WithBucket("gallery-find"))
	route.Get("/gallery/{event:slug}/guests/{guest}/visits", guestvisits.Index).Name("gallery.guest-visits").
		Where("guest", routing.Number)
	route.Post("/gallery/{event:slug}/selfie-searches", selfiesearches.Store).
		Name("gallery.selfie-searches.store").
		Limits(web.Limits{Files: 1, Uploads: 11 << 20}).
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("selfie-searches"))
	// The page asks every 1.5 s while the queue searches.
	route.Get("/gallery/{event:slug}/selfie-searches/{search}", selfiesearches.Show).
		Name("gallery.selfie-searches.show").
		Where("search", routing.UUID)
	route.Get("/gallery/{event:slug}/{number}", publicgallery.Show).Name("gallery.visit").Where("number", routing.Number).
		Middleware(gallerylist.ThrottleSearches{})
	route.Get("/s/{share_token}", sessiongallery.Show).Name("session-gallery.show").
		Middleware(gallerylist.ThrottleSearches{})
	route.Get("/s/{share_token}/photos/{position}", sessionphotos.Show).
		Name("session-gallery.photo").
		Where("position", routing.Number)

	route.Get("/photos/demo", demo.Show).Name("gallery.demo")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
