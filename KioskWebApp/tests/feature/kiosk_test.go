package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/webtest"

	"app/tests"
)

func assertSetup(res *webtest.Response, status string, kioskID any) {
	res.AssertOK().AssertInertia("Kiosk").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Scope("setup", func(setup *webtest.JSON) {
			setup.Equals("status", status)
			if kioskID == nil {
				setup.Missing("kiosk_id")
			} else {
				setup.Equals("kiosk_id", kioskID)
			}
		})
	})
}

func TestAKioskAttachedToAnEventIsReady(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	server := httpclienttest.New(client).
		Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(map[string]any{"kiosk_id": 2, "event_id": 7}))

	assertSetup(client.Get("/"), "ready", 2)

	server.AssertSent(func(r *httpclienttest.Request) bool {
		return r.Header.Get("Authorization") == "Bearer kiosk-token"
	})
}

func TestAKioskWithoutAnEventIsBlockedUntilConfigured(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	httpclienttest.New(client).
		Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(map[string]any{"kiosk_id": 2, "event_id": nil}))

	assertSetup(client.Get("/"), "unconfigured", 2)
}

func TestAKioskWithAnUnknownTokenIsBlocked(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	httpclienttest.New(client).Respond("server.test/api/v1/kiosk/me", httpclienttest.Status(401))

	assertSetup(client.Get("/"), "unregistered", nil)
}

func TestAKioskWithoutATokenIsBlockedWithoutAskingTheServer(t *testing.T) {
	client := tests.New(t, kioskEnv(map[string]string{"KIOSK_TOKEN": ""}))
	server := httpclienttest.New(client)

	assertSetup(client.Get("/"), "unregistered", nil)

	server.AssertNothingSent()
}

func TestAKioskThatCannotReachTheServerIsBlocked(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	httpclienttest.New(client).
		Respond("server.test/*", httpclienttest.FailedConnection())

	assertSetup(client.Get("/"), "offline", nil)
}

func TestAServerErrorBlocksTheKiosk(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	httpclienttest.New(client).Respond("server.test/*", httpclienttest.Status(500))

	assertSetup(client.Get("/"), "offline", nil)
}

func TestTheBoothJoinsItsChannelThroughTheServer(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	server := httpclienttest.New(client).
		Respond("server.test/api/v1/kiosk/subscription", httpclienttest.JSON(map[string]any{"auth": "key:signature"}))

	client.PostJSON("/api/kiosk/subscription", map[string]string{
		"socket_id":    "1234.5678",
		"channel_name": "private-kiosk.2.activation",
	}).AssertOK().AssertJSONPath("auth", "key:signature")

	server.AssertSent(func(r *httpclienttest.Request) bool {
		return r.Header.Get("Authorization") == "Bearer kiosk-token" &&
			r.Data()["channel_name"] == "private-kiosk.2.activation"
	})
}

func TestTheBoothJoinsWithPushersFormEncodedRequest(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	httpclienttest.New(client).
		Respond("server.test/api/v1/kiosk/subscription", httpclienttest.JSON(map[string]any{"auth": "key:signature"}))

	client.Post("/api/kiosk/subscription", url.Values{
		"socket_id":    {"1234.5678"},
		"channel_name": {"private-kiosk.2.activation"},
	}).AssertOK().AssertJSONPath("auth", "key:signature")
}

func TestTheBoothCannotJoinAChannelTheServerRefuses(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	httpclienttest.New(client).Respond("server.test/api/v1/kiosk/subscription", httpclienttest.Status(403))

	client.PostJSON("/api/kiosk/subscription", map[string]string{
		"socket_id":    "1234.5678",
		"channel_name": "private-kiosk.3.activation",
	}).AssertForbidden()
}

func TestTheBoothCannotJoinTheTerminalChannel(t *testing.T) {
	client := tests.New(t, kioskEnv(nil))
	server := httpclienttest.New(client)

	for _, channel := range []string{"private-kiosk.2", "private-kiosk.2.shell", "private-other.2.activation", "presence-kiosk.2.activation"} {
		client.PostJSON("/api/kiosk/subscription", map[string]string{
			"socket_id":    "1234.5678",
			"channel_name": channel,
		}).AssertForbidden()
	}

	server.AssertNothingSent()
}

func TestTheKioskFlowPreviewRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/flow").AssertOK().AssertInertia("KioskFlow")
}
