package routes

import (
	"app/handlers/photos"
	"app/handlers/roasts"
	"app/kiosks"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("v1").Middleware(kiosks.Authenticated{}).Group(func(route *routing.Router) {
		route.Post("/photos", photos.Store).Name("photos.store")
		route.Post("/roasts", roasts.Store).
			Name("roasts.store").
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("roasts"))
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
