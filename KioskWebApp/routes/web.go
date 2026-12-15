package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/kiosk"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", kiosk.Show).WithHead(head.Head{Title: "Big Break Booth", TitleTemplate: "%s"})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
