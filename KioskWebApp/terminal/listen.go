// Package terminal connects this kiosk to the server and serves the web terminal's shell.
package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"go.laravel.com/httpclient"
	"golang.org/x/net/websocket"

	"app/services"
)

// How long one message may take to leave before the connection counts as dead.
const writeWithin = 10 * time.Second

// frame is one Pusher protocol message. Reverb sends Data as a JSON string holding JSON.
type frame struct {
	Event   string          `json:"event"`
	Channel string          `json:"channel,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// decode reads a frame's data whether it arrived as an object or as a string holding one.
func (f frame) decode(into any) error {
	data := f.Data
	var text string
	if json.Unmarshal(data, &text) == nil {
		data = json.RawMessage(text)
	}

	return json.Unmarshal(data, into)
}

type identity struct {
	KioskID int64 `json:"kiosk_id"`
}

type grant struct {
	Auth string `json:"auth"`
}

// The event the server sends to restart this kiosk. It has no client- prefix, so a browser cannot send it.
const rebootEvent = "kiosk.reboot"

// The event the server sends to install the latest release on this kiosk. A browser cannot send it either.
const deployEvent = "kiosk.deploy"

// Listen connects to the server, subscribes to this kiosk's channel and serves the web terminal on it.
// It calls reboot when the server asks this kiosk to restart, and deploy when it asks for the latest release.
// Neither may block for long: no other event is read meanwhile.
// It returns when the connection drops or ctx ends; the caller decides whether to connect again.
func Listen(ctx context.Context, ready func(kioskID int64), reboot, deploy func()) error {
	server := services.From(ctx).Server
	if server.URL == "" || server.Token == "" {
		return errors.New("set SERVER_URL and KIOSK_TOKEN in .env")
	}

	me, err := httpclient.Token(server.Token).GetJSON[identity](ctx, server.URL+"/api/v1/kiosk/me")
	if err != nil {
		return fmt.Errorf("the server did not accept this kiosk's token: %w", err)
	}
	channel := "private-kiosk." + strconv.FormatInt(me.KioskID, 10)

	config, err := websocket.NewConfig(server.Socket, server.URL)
	if err != nil {
		return err
	}
	conn, err := config.DialContext(ctx)
	if err != nil {
		return fmt.Errorf("could not reach Reverb: %w", err)
	}
	defer conn.Close()

	// Closing the connection is the only way to interrupt a blocked read.
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	var writing sync.Mutex
	send := func(f frame) error {
		writing.Lock()
		defer writing.Unlock()

		// A connection that stopped taking bytes must not hold the shell up: give up and let Listen reconnect.
		if err := conn.SetWriteDeadline(time.Now().Add(writeWithin)); err != nil {
			conn.Close()
			return fmt.Errorf("setting the Reverb write deadline: %w", err)
		}
		err := websocket.JSON.Send(conn, f)
		if err != nil {
			slog.WarnContext(ctx, "Could not send a Reverb event.", "event", f.Event, "error", err)
			conn.Close()
		}

		return err
	}

	shell := newReverbShell(ctx, func(event string, payload shellPayload) error {
		data, _ := json.Marshal(payload)

		return send(frame{Event: event, Channel: channel, Data: data})
	})
	defer shell.shutdown()

	silence := 30 * time.Second
	for {
		// Twice the ping interval without a word means the connection is dead.
		if err := conn.SetReadDeadline(time.Now().Add(2*silence + 5*time.Second)); err != nil {
			return fmt.Errorf("setting the Reverb read deadline: %w", err)
		}

		var in frame
		if err := websocket.JSON.Receive(conn, &in); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			return fmt.Errorf("connection lost: %w", err)
		}

		switch in.Event {
		case "pusher:connection_established":
			var hello struct {
				SocketID        string `json:"socket_id"`
				ActivityTimeout int    `json:"activity_timeout"`
			}
			if err := in.decode(&hello); err != nil {
				return err
			}
			if hello.ActivityTimeout > 0 {
				silence = time.Duration(hello.ActivityTimeout) * time.Second
			}

			auth, err := authorize(ctx, server, hello.SocketID, channel)
			if err != nil {
				return err
			}
			data, _ := json.Marshal(map[string]string{"channel": channel, "auth": auth})
			if err := send(frame{Event: "pusher:subscribe", Data: data}); err != nil {
				return err
			}

			go keepAlive(ctx, silence, func() error { return send(frame{Event: "pusher:ping"}) })

		case "pusher_internal:subscription_succeeded":
			services.From(ctx).Cloud.AssignmentChanged()
			ready(me.KioskID)

		case "pusher:ping":
			if err := send(frame{Event: "pusher:pong"}); err != nil {
				return err
			}

		case "pusher:error", "pusher:subscription_error":
			return fmt.Errorf("reverb refused the connection: %s", in.Data)

		case "kiosk.assignment.changed":
			if in.Channel == channel {
				services.From(ctx).Cloud.AssignmentChanged()
			}
		case rebootEvent:
			// The payload is ignored on purpose: nothing in the message may change what the reboot does.
			if in.Channel == channel {
				reboot()
			}

		case deployEvent:
			// The payload is ignored here too: the kiosk alone decides what a deploy runs.
			if in.Channel == channel {
				deploy()
			}

		case shellInput, shellResize, shellPing, shellClose:
			var payload shellPayload
			if err := in.decode(&payload); err != nil {
				slog.WarnContext(ctx, "Could not decode a terminal event.", "event", in.Event, "error", err)
				continue
			}
			shell.handle(in.Event, payload)
		}
	}
}

// authorize asks the server to sign this socket's subscription to the kiosk's own channel.
func authorize(ctx context.Context, server services.Server, socketID, channel string) (string, error) {
	grant, err := httpclient.Token(server.Token).
		JSON(map[string]string{"socket_id": socketID, "channel_name": channel}).
		PostJSON[grant](ctx, server.URL+"/api/v1/kiosk/subscription")
	if err != nil {
		return "", fmt.Errorf("the server refused the subscription: %w", err)
	}

	return grant.Auth, nil
}

// keepAlive pings so both sides notice a dead connection; a failed ping ends with the read loop's own error.
func keepAlive(ctx context.Context, every time.Duration, ping func() error) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := ping(); err != nil {
				slog.WarnContext(ctx, "Could not send the Reverb heartbeat.", "error", err)
				return
			}
		}
	}
}
