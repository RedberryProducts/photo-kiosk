package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"

	"app/handlers/kioskreboots"
	"app/models"
	"app/tests"
)

func rebootPath(kiosk models.Kiosk) string {
	return fmt.Sprintf("/admin/kiosks/%d/reboot", kiosk.ID)
}

func TestAnAdminRebootsOnlyTheChosenKiosk(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	createKiosk(t, client, "Entrance", kioskToken)
	bar := createKiosk(t, client, "Bar", "other-token")
	admin := createUser(client, true)

	inertiaAdmin(t, client.ActingAs(&admin)).Post(rebootPath(bar), nil).
		AssertRedirect("/admin/kiosks").
		AssertFlash("kiosk_notice", "Reboot sent to Bar. If it is offline, nothing will happen.")

	sent := broadcasts.Broadcasts()
	if len(sent) != 1 || sent[0].Name != kioskreboots.Event ||
		len(sent[0].Channels) != 1 || sent[0].Channels[0] != broadcast.Private(fmt.Sprintf("kiosk.%d", bar.ID)) {
		t.Errorf("broadcast %v", sent)
	}
}

func TestAStrangerCannotRebootAKiosk(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)

	client.Post(rebootPath(kiosk), nil).AssertRedirect("/admin/login")
	client.PostJSON(rebootPath(kiosk), nil).AssertUnauthorized()

	broadcasts.AssertNothingBroadcasted()
}

func TestANonAdminUserCannotRebootAKiosk(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	member := createUser(client, false)
	client = client.ActingAs(&member)

	client.Post(rebootPath(kiosk), nil).AssertForbidden()
	client.PostJSON(rebootPath(kiosk), nil).AssertForbidden()

	broadcasts.AssertNothingBroadcasted()
}

func TestAKioskTokenCannotRebootAKiosk(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)

	client.WithToken(kioskToken).PostJSON(rebootPath(kiosk), nil).AssertUnauthorized()

	broadcasts.AssertNothingBroadcasted()
}

func TestRebootingAnUnknownKioskIsNotFound(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := createUser(client, true)

	client.ActingAs(&admin).Post(rebootPath(models.Kiosk{ID: 999}), nil).AssertNotFound()

	broadcasts.AssertNothingBroadcasted()
}

func TestAnAdminLearnsThatTheRebootWasNotSent(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
		"REVERB_HOST":          "127.0.0.1",
		"REVERB_PORT":          "1",
		"REVERB_SCHEME":        "http",
	}))
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	admin := createUser(client, true)

	client.ActingAs(&admin).From("/admin/kiosks").Post(rebootPath(kiosk), nil).
		AssertRedirectBackWithErrors("reboot")
}
