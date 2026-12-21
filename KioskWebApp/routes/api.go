package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/leaderboards"
	"app/handlers/photosessions"
	"app/handlers/roasts"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	// The booth asks about once a second while the server recognizes a turn, and again for each page.
	route.Get("/leaderboard", leaderboards.Show).
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("leaderboard").Globally())
	route.Post("/roasts", roasts.Store).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("roasts").Globally())
	route.Post("/photo-sessions", photosessions.Store).
		Limits(web.Limits{Files: 2, Uploads: 21 << 20}).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("photo-sessions").Globally())
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
