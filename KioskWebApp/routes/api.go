package routes

import (
	"runtime/debug"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/assignment"
	"app/handlers/camerapreview"
	"app/handlers/camerashots"
	"app/handlers/photosessions"
	"app/handlers/printedreceipts"
	"app/handlers/roasts"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/assignment", assignment.Show)
	route.Post("/roasts", roasts.Store).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("roasts").Globally())
	route.Get("/camera-preview", camerapreview.Show)
	route.Post("/camera-shots", camerashots.Store).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("camera-shots").Globally())
	route.Post("/photo-sessions", photosessions.Store).
		Limits(web.Limits{Files: 2, Uploads: 21 << 20}).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("photo-sessions").Globally())
	route.Post("/printed-receipts", printedreceipts.Store).
		Limits(web.Limits{Files: 1, Uploads: 5 << 20}).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("printed-receipts").Globally())
}

func version(*web.Request) *web.Response {
	revision := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				revision = setting.Value
			}
		}
	}
	return web.JSON(map[string]string{"laravel": laravel.Version, "revision": revision})
}
