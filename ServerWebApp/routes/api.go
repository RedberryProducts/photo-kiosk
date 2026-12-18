package routes

import (
	"app/handlers/leaderboards"
	"app/handlers/photos"
	"app/handlers/roasts"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/kiosk"
	"app/handlers/kiosk/subscription"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("v1").Middleware(kiosk.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/photos", photos.Store).Name("photos.store")
		route.Get("/events/{event}/leaderboard", leaderboards.Show).Name("api.events.leaderboard.show")
		route.Post("/roasts", roasts.Store).
			Name("roasts.store").
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("roasts"))
	})
	device := route.Prefix("/v1/kiosk").Middleware(kiosk.Authenticate{})
	device.Get("/me", kiosk.Show)
	device.Post("/subscription", subscription.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
