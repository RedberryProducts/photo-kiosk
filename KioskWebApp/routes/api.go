package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"app/handlers/roasts"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/roasts", roasts.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
