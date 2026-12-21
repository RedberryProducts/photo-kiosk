package leaderboards

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"uuid"

	"go.laravel.com/web"

	"app/cloud"
	"app/services"
)

// Show is a page of the leaderboard the booth shows when a turn ends, with
// the places of the guests in the turn's photo session.
func Show(r *web.Request) *web.Response {
	page, err := r.Query[cloud.Page]()
	if err != nil {
		return web.Fail(err)
	}
	if page.Session == (uuid.UUID{}) {
		return web.Abortf(http.StatusUnprocessableEntity, "Name the turn's photo session.")
	}

	board, err := services.From(r).Cloud.Leaderboard(r, page)
	if errors.Is(err, cloud.ErrNotConfigured) {
		return web.JSON(map[string]string{"message": "This kiosk has no server."}).WithStatus(http.StatusServiceUnavailable)
	}
	if errors.Is(err, context.Canceled) {
		// The booth stopped waiting, as it does when a turn ends; nobody reads the answer.
		return web.JSON(map[string]string{"message": "The booth stopped waiting."}).WithStatus(http.StatusServiceUnavailable)
	}
	if err != nil {
		slog.WarnContext(r, "The booth couldn't fetch the leaderboard.", "error", err)

		return web.JSON(map[string]string{"message": "The server didn't send the leaderboard."}).WithStatus(http.StatusBadGateway)
	}

	return web.JSON(board)
}
