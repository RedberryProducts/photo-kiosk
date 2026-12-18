package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admindashboard"
	"app/handlers/adminsessions"
	"app/handlers/leaderboards"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/events/{event}/leaderboard", leaderboards.Show).Name("events.leaderboard.show")
	route.Get("/admin/login", adminsessions.Create).Name("login")
	route.Post("/admin/login", adminsessions.Store).Name("admin.login.store")
	route.Get("/admin", admindashboard.Show).Middleware(auth.Authenticate{}).Name("dashboard")
	route.Post("/admin/logout", adminsessions.Destroy).Middleware(auth.Authenticate{}).Name("admin.logout")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
