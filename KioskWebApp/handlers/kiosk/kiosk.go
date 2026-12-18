package kiosk

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

type Setup struct {
	Status  string `json:"status"`
	KioskID int64  `json:"kiosk_id,omitzero"`
}

const (
	Ready        = "ready"
	Unregistered = "unregistered"
	Unconfigured = "unconfigured"
	Offline      = "offline"
)

type identity struct {
	KioskID int64  `json:"kiosk_id"`
	EventID *int64 `json:"event_id"`
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Kiosk", inertia.Props{"setup": check(r)})
}

func check(ctx context.Context) Setup {
	server := services.From(ctx).Server
	if server.URL == "" || server.Token == "" {
		return Setup{Status: Unregistered}
	}

	res, err := httpclient.Token(server.Token).Timeout(5*time.Second).Get(ctx, server.URL+"/api/v1/kiosk/me")
	if err != nil {
		slog.WarnContext(ctx, "The server could not be reached to check this kiosk.", "error", err)

		return Setup{Status: Offline}
	}
	if res.Status == http.StatusUnauthorized {
		return Setup{Status: Unregistered}
	}

	me, err := res.JSON[identity]()
	if !res.Successful() || err != nil {
		slog.WarnContext(ctx, "The server did not say who this kiosk is.", "status", res.Status, "error", err)

		return Setup{Status: Offline}
	}
	if me.EventID == nil {
		return Setup{Status: Unconfigured, KioskID: me.KioskID}
	}

	return Setup{Status: Ready, KioskID: me.KioskID}
}
