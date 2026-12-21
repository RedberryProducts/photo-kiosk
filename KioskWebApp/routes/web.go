package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/kiosk"
	"app/handlers/kioskflow"
	"app/handlers/receipt"
	"app/handlers/receipt/printed"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", kiosk.Show)
	route.Get("/flow", kioskflow.Show)
	route.Get("/receipt", receipt.Show)
	route.Get("/receipt/print", printed.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
