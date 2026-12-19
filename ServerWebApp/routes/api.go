package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/kiosk"
	"app/handlers/kiosk/leaderboard"
	"app/handlers/kiosk/subscription"
	"app/handlers/photos"
	"app/handlers/roasts"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("v1").Middleware(kiosk.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/photos", photos.Store).Name("photos.store").
			Limits(web.Limits{Files: 1, Uploads: 11 << 20})
		route.Get("/events/{event}/leaderboard", leaderboard.Show).Name("api.events.leaderboard.show").
			Where("event", routing.Number)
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
