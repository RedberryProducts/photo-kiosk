package routes

import (
	"app/handlers/photos"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("v1").Group(func(route *routing.Router) {
		route.Post("/photos", photos.Store).Name("photos.store")
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
