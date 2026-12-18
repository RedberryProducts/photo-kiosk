package feature_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"golang.org/x/net/websocket"

	"app/terminal"
	"app/tests"
)

func kioskEnv(extra map[string]string) laraveltest.Option {
	env := map[string]string{
		"SERVER_URL":  "https://server.test",
		"KIOSK_TOKEN": "kiosk-token",
	}
	for key, value := range extra {
		env[key] = value
	}

	return laraveltest.Env(env)
}

// A stand-in Reverb that speaks just enough of the Pusher protocol for one subscription.
func fakeReverb(t *testing.T, subscribed chan<- map[string]string) *httptest.Server {
	t.Helper()

	send := func(conn *websocket.Conn, event, channel string, data any) {
		// Reverb double-encodes: data is a JSON string that holds JSON.
		inner, _ := json.Marshal(data)
		_ = websocket.JSON.Send(conn, map[string]string{"event": event, "channel": channel, "data": string(inner)})
	}

	server := httptest.NewServer(websocket.Handler(func(conn *websocket.Conn) {
		send(conn, "pusher:connection_established", "", map[string]any{"socket_id": "1234.5678", "activity_timeout": 30})

		var subscribe struct {
			Event string            `json:"event"`
			Data  map[string]string `json:"data"`
		}
		if err := websocket.JSON.Receive(conn, &subscribe); err != nil {
			return
		}
		subscribed <- subscribe.Data

		send(conn, "pusher_internal:subscription_succeeded", subscribe.Data["channel"], map[string]any{})

		// Hold the connection open until the kiosk hangs up.
		var ignored string
		_ = websocket.Message.Receive(conn, &ignored)
	}))
	t.Cleanup(server.Close)

	return server
}

func TestListenSubscribesToItsOwnChannel(t *testing.T) {
	subscribed := make(chan map[string]string, 1)
	reverb, _ := url.Parse(fakeReverb(t, subscribed).URL)

	client := tests.New(t, kioskEnv(map[string]string{
		"REVERB_HOST":    reverb.Hostname(),
		"REVERB_PORT":    reverb.Port(),
		"REVERB_APP_KEY": "app-key",
	}))
	httpclienttest.New(client).
		Respond("*/api/v1/kiosk/me", httpclienttest.JSON(map[string]any{"kiosk_id": 2})).
		Respond("*/api/v1/kiosk/subscription", httpclienttest.JSON(map[string]any{"auth": "app-key:signature"}))

	ctx, cancel := context.WithCancel(client.Context())
	defer cancel()

	ready := make(chan int64, 1)
	stopped := make(chan error, 1)
	go func() {
		stopped <- terminal.Listen(ctx, func(kioskID int64) { ready <- kioskID })
	}()

	wait := time.After(5 * time.Second)
	select {
	case got := <-subscribed:
		if got["channel"] != "private-kiosk.2" || got["auth"] != "app-key:signature" {
			t.Errorf("subscribed with %v", got)
		}
	case err := <-stopped:
		t.Fatalf("Listen stopped early: %v", err)
	case <-wait:
		t.Fatal("the kiosk never subscribed")
	}

	if kioskID := <-ready; kioskID != 2 {
		t.Errorf("ready as kiosk %d", kioskID)
	}

	cancel()
	select {
	case <-stopped:
	case <-wait:
		t.Fatal("Listen did not stop when its context ended")
	}
}

func TestListenNamesTheMissingSettings(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SERVER_URL": "", "KIOSK_TOKEN": ""}))

	err := terminal.Listen(client.Context(), func(int64) {})

	if err == nil || !strings.Contains(err.Error(), "KIOSK_TOKEN") {
		t.Errorf("got %v", err)
	}
}
