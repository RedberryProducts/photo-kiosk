package camerashots

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/camera"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	photo, err := services.From(r).Camera.Shoot(r)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			slog.InfoContext(r, "The booth gave up on the shot before it came back.", "error", err)

			return message("Too late for the shot.", http.StatusRequestTimeout)
		}
		slog.WarnContext(r, "The camera didn't take the shot.", "error", err)
		if errors.Is(err, camera.ErrNoFocus) {
			return message("The camera couldn't focus.", http.StatusServiceUnavailable)
		}

		return message("The camera isn't reachable.", http.StatusServiceUnavailable)
	}

	return web.Attachment("shot.jpg", bytes.NewReader(photo)).WithHeader("Cache-Control", "no-store")
}

func message(text string, status int) *web.Response {
	return web.JSON(map[string]string{"message": text}).WithStatus(status)
}
