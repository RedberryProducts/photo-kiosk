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

	"app/services"
	"app/terminal"
	"app/tests"
)

func kioskEnv(extra map[string]string) laraveltest.Option {
	env := map[string]string{
		"SERVER_URL":  "https://server.test",
		"KIOSK_TOKEN": "kiosk-token",
		// The fake Reverb speaks plain WebSocket, whatever the developer's .env says.
		"REVERB_SCHEME": "http",
	}
	for key, value := range extra {
		env[key] = value
	}

	return laraveltest.Env(env)
}

// reverbEvent is a frame the fake Reverb sends after the subscription succeeds.
type reverbEvent struct {
	name, channel string
}

// A stand-in Reverb that speaks just enough of the Pusher protocol for one subscription, then sends the given events.
func fakeReverb(t *testing.T, subscribed chan<- map[string]string, events ...reverbEvent) *httptest.Server {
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
		for _, event := range events {
			send(conn, event.name, event.channel, map[string]any{})
		}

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
		stopped <- terminal.Listen(ctx, func(kioskID int64) { ready <- kioskID }, never(t, "rebooted"), never(t, "deployed"))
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

func TestListenObeysOnlyTheServerAndOnlyForThisKiosk(t *testing.T) {
	cases := map[string]struct {
		event            reverbEvent
		reboots, deploys int
		changed          bool
	}{
		"assignment on its own channel": {reverbEvent{"kiosk.assignment.changed", "private-kiosk.2"}, 0, 0, true},
		"assignment from a browser":     {reverbEvent{"client-kiosk.assignment.changed", "private-kiosk.2"}, 0, 0, false},
		"assignment for another kiosk":  {reverbEvent{"kiosk.assignment.changed", "private-kiosk.3"}, 0, 0, false},
		"reboot on its own channel":     {reverbEvent{"kiosk.reboot", "private-kiosk.2"}, 1, 0, false},
		"reboot from a browser":         {reverbEvent{"client-kiosk.reboot", "private-kiosk.2"}, 0, 0, false},
		"reboot for another kiosk":      {reverbEvent{"kiosk.reboot", "private-kiosk.3"}, 0, 0, false},
		"deploy on its own channel":     {reverbEvent{"kiosk.deploy", "private-kiosk.2"}, 0, 1, false},
		"deploy from a browser":         {reverbEvent{"client-kiosk.deploy", "private-kiosk.2"}, 0, 0, false},
		"deploy for another kiosk":      {reverbEvent{"kiosk.deploy", "private-kiosk.3"}, 0, 0, false},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// The error frame ends Listen, so every event before it has been handled when Listen returns.
			reverb, _ := url.Parse(fakeReverb(t, make(chan map[string]string, 1), tc.event, reverbEvent{"pusher:error", ""}).URL)

			client := tests.New(t, kioskEnv(map[string]string{
				"REVERB_HOST":    reverb.Hostname(),
				"REVERB_PORT":    reverb.Port(),
				"REVERB_APP_KEY": "app-key",
			}))
			httpclienttest.New(client).
				Respond("*/api/v1/kiosk/me", httpclienttest.JSON(map[string]any{"kiosk_id": 2})).
				Respond("*/api/v1/kiosk/subscription", httpclienttest.JSON(map[string]any{"auth": "app-key:signature"}))

			ctx, cancel := context.WithTimeout(client.Context(), 5*time.Second)
			defer cancel()

			reboots, deploys := 0, 0
			var changes <-chan struct{}
			err := terminal.Listen(ctx, func(int64) { changes = services.From(ctx).Cloud.AssignmentChanges() }, func() { reboots++ }, func() { deploys++ })
			changed := false
			select {
			case <-changes:
				changed = true
			default:
			}
			if changed != tc.changed {
				t.Errorf("assignment refresh = %t, want %t", changed, tc.changed)
			}

			if err == nil || !strings.Contains(err.Error(), "reverb refused") {
				t.Fatalf("Listen ended with %v", err)
			}
			if reboots != tc.reboots || deploys != tc.deploys {
				t.Errorf("rebooted %d and deployed %d times, want %d and %d", reboots, deploys, tc.reboots, tc.deploys)
			}
		})
	}
}

// never fails the test if Listen calls it.
func never(t *testing.T, did string) func() {
	return func() { t.Errorf("the kiosk %s", did) }
}

func TestListenNamesTheMissingSettings(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SERVER_URL": "", "KIOSK_TOKEN": ""}))

	err := terminal.Listen(client.Context(), func(int64) {}, never(t, "rebooted"), never(t, "deployed"))

	if err == nil || !strings.Contains(err.Error(), "KIOSK_TOKEN") {
		t.Errorf("got %v", err)
	}
}

func TestTheTerminalTickWaitsQuietlyWithoutSettings(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SERVER_URL": "", "KIOSK_TOKEN": ""}))
	server := httpclienttest.New(client)

	if err := client.Tick("kiosk-terminal"); err != nil {
		t.Fatalf("the tick failed: %v", err)
	}

	server.AssertNothingSent()
}

func TestStayConnectedReconnectsAfterTheConnectionDrops(t *testing.T) {
	subscribed := make(chan map[string]string, 2)
	// The error frame ends each connection, so the kiosk has to come back for a second subscription.
	reverb, _ := url.Parse(fakeReverb(t, subscribed, reverbEvent{"pusher:error", ""}).URL)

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

	stopped := make(chan error, 1)
	go func() { stopped <- terminal.StayConnected(ctx) }()

	wait := time.After(5 * time.Second)
	for attempt := 1; attempt <= 2; attempt++ {
		select {
		case <-subscribed:
		case err := <-stopped:
			t.Fatalf("StayConnected stopped early: %v", err)
		case <-wait:
			t.Fatalf("subscription %d never came", attempt)
		}
	}

	cancel()
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("StayConnected ended with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("StayConnected did not stop when its context ended")
	}
}
