package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/kiosk"
	"app/handlers/kiosk/subscription"
	"app/handlers/photos"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("v1").Group(func(route *routing.Router) {
		route.Post("/photos", photos.Store).Name("photos.store").
			Middleware(kiosk.Authenticate{}).
			Limits(web.Limits{Files: 1, Uploads: 11 << 20})
	})
	device := route.Prefix("/v1/kiosk").Middleware(kiosk.Authenticate{})
	device.Get("/me", kiosk.Show)
	device.Post("/subscription", subscription.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
