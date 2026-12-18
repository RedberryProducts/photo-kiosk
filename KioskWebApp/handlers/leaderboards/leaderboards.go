package leaderboards

import (
	"errors"
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/cloud"
	"app/services"
)

// Show is a page of the event's leaderboard, which the booth shows when a
// turn ends, with the places of the guests in the turn's photos.
func Show(r *web.Request) *web.Response {
	page, err := r.Query[cloud.Page]()
	if err != nil {
		return web.Fail(err)
	}

	board, err := services.From(r).Cloud.Leaderboard(r, page)
	if errors.Is(err, cloud.ErrNotConfigured) || errors.Is(err, cloud.ErrNoEvent) {
		return web.JSON(map[string]string{"message": "This kiosk has no server, or no event on now."}).WithStatus(http.StatusServiceUnavailable)
	}
	if err != nil {
		slog.WarnContext(r, "The booth couldn't fetch the leaderboard.", "error", err)

		return web.JSON(map[string]string{"message": "The server didn't send the leaderboard."}).WithStatus(http.StatusBadGateway)
	}

	return web.JSON(board)
}
