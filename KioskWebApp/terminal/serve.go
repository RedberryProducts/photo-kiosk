package terminal

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	laravel "go.laravel.com"

	"app/deploy"
	"app/power"
	"app/services"
)

// The longest pause between reconnection attempts.
const maxBackoff = 30 * time.Second

// Tick keeps the kiosk connected while `serve` runs, so the web terminal, reboot and deploy need no process of their own.
// StayConnected only returns when the settings are missing or the server stops, so the interval rarely matters.
var Tick = laravel.Tick{
	Name:        "kiosk-terminal",
	Every:       time.Hour,
	Immediately: true,
	When:        func(host laravel.Host) bool { return host.IsServer() },
	Run:         StayConnected,
}

// StayConnected listens for the web terminal, reboot and deploy requests, reconnecting until ctx ends or the process stops.
func StayConnected(ctx context.Context) error {
	server := services.From(ctx).Server
	if server.URL == "" || server.Token == "" || server.Socket == "" {
		slog.InfoContext(ctx, "The web terminal is off: set SERVER_URL, KIOSK_TOKEN and REVERB_APP_KEY in .env.")

		return nil
	}

	// A tick's context outlives SIGTERM, so stop on the signal ourselves rather than hold up shutdown.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	backoff := time.Second
	for {
		err := Listen(ctx, func(kioskID int64) {
			backoff = time.Second
			slog.InfoContext(ctx, "Connected as kiosk.", "kiosk_id", kioskID)
		}, func() {
			slog.WarnContext(ctx, "The server asked for a reboot.")
			// The connection stays open after a failure, so the admin can try again.
			if err := power.Reboot(ctx); err != nil {
				slog.ErrorContext(ctx, "Could not reboot.", "error", err)
			}
		}, func() {
			slog.WarnContext(ctx, "The server asked for a deploy.")
			if err := deploy.Start(ctx); err != nil {
				slog.ErrorContext(ctx, "Could not deploy.", "error", err)
			}
		})
		if ctx.Err() != nil {
			return nil
		}

		slog.WarnContext(ctx, "The web terminal lost its connection.", "error", err, "retry_in", backoff)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}
