package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admindashboard"
	"app/handlers/adminsessions"
	"app/handlers/events"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/admin/login", adminsessions.Create).Name("login")
	route.Post("/admin/login", adminsessions.Store).Name("admin.login.store")
	route.Get("/admin", admindashboard.Show).Middleware(auth.Authenticate{}).Name("dashboard")
	route.Post("/admin/logout", adminsessions.Destroy).Middleware(auth.Authenticate{}).Name("admin.logout")
	route.Get("/events/{slug}", events.Show).
		Name("events.show").
		Middleware(middleware.ValidateSignature{})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
