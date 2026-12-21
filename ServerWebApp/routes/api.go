package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/kiosk"
	"app/handlers/kiosk/subscription"
	"app/handlers/photos"
	"app/handlers/photosessions"
	"app/handlers/photosessions/completion"
	"app/handlers/photosessions/leaderboard"
	"app/handlers/roasts"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("v1").Middleware(kiosk.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/photos", photos.Store).Name("photos.store").
			Limits(web.Limits{Files: 1, Uploads: 11 << 20})
		route.Post("/photo-sessions", photosessions.Store).Name("photo-sessions.store")
		route.Post("/photo-sessions/{session}/complete", completion.Store).
			Name("photo-sessions.complete.store").
			Where("session", routing.UUID)
		route.Get("/photo-sessions/{session}/leaderboard", leaderboard.Show).
			Name("photo-sessions.leaderboard.show").
			Where("session", routing.UUID)
		route.Post("/roasts", roasts.Store).
			Name("roasts.store").
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("roasts"))
		route.Get("/kiosk/me", kiosk.Show)
		route.Post("/kiosk/subscription", subscription.Store)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
