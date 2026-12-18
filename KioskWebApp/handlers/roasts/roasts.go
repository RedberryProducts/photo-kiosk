package roasts

import (
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/cloud"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	seed, err := r.Bind[cloud.Seed]()
	if err != nil {
		return web.Fail(err)
	}

	packet, err := services.From(r).Cloud.Roast(r, seed)
	if err != nil {
		slog.WarnContext(r, "The booth uses a fallback roast.", "error", err)

		return web.JSON(map[string]string{"message": "No roast this time."}).WithStatus(http.StatusServiceUnavailable)
	}

	return web.JSON(packet)
}
