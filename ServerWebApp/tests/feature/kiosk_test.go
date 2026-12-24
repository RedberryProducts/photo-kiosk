package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const kioskToken = "test-kiosk-token"

func createKiosk(t *testing.T, client *laraveltest.Client, name, token string) models.Kiosk {
	t.Helper()

	kiosk := models.Kiosk{Name: name, TokenHash: models.HashKioskToken(token)}
	if err := model.Create(client.Context(), &kiosk); err != nil {
		t.Fatal(err)
	}

	return kiosk
}

func TestAKioskLearnsWhoItIsFromItsToken(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)

	client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").
		AssertOK().
		AssertJSONPath("kiosk_id", float64(kiosk.ID)).
		AssertJSONPath("event_id", nil)
}

func TestTheKioskAPIRefusesAMissingOrUnknownToken(t *testing.T) {
	client := tests.New(t)
	createKiosk(t, client, "Entrance", kioskToken)

	client.GetJSON("/api/v1/kiosk/me").AssertUnauthorized()
	client.WithToken("someone-elses-guess").GetJSON("/api/v1/kiosk/me").AssertUnauthorized()
}

func TestAKioskCanOnlySubscribeToItsOwnChannel(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))
	mine := createKiosk(t, client, "Entrance", kioskToken)
	other := createKiosk(t, client, "Bar", "other-token")

	subscribe := func(kiosk models.Kiosk) *webtest.Response {
		return client.WithToken(kioskToken).PostJSON("/api/v1/kiosk/subscription", map[string]string{
			"socket_id":    "1234.5678",
			"channel_name": fmt.Sprintf("private-kiosk.%d", kiosk.ID),
		})
	}

	subscribe(mine).AssertOK().AssertJSONStructure([]string{"auth"})
	subscribe(other).AssertForbidden()
}

func createUser(client *laraveltest.Client, admin bool) models.User {
	return client.Create(factories.User, func(user *models.User) { user.IsAdmin = admin })
}

func TestOnlyAnAdminJoinsAKiosksChannel(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	admin, member := createUser(client, true), createUser(client, false)

	join := func(client *laraveltest.Client) *webtest.Response {
		return client.PostJSON("/broadcasting/auth", map[string]any{
			"socket_id":    "1234.5678",
			"channel_name": fmt.Sprintf("private-kiosk.%d", kiosk.ID),
		})
	}

	join(client.ActingAs(&admin)).AssertOK().AssertJSONStructure([]string{"auth"})
	join(client.ActingAs(&member)).AssertForbidden()
	join(client).AssertForbidden()
}

func TestTheKiosksPageIsForAdminsOnly(t *testing.T) {
	client := tests.New(t)
	createKiosk(t, client, "Entrance", kioskToken)
	admin, member := createUser(client, true), createUser(client, false)

	client.Get("/admin/kiosks").AssertRedirect("/admin/login")
	client.Post("/admin/kiosks", url.Values{"name": {"Bar"}}).AssertRedirect("/admin/login")
	client.ActingAs(&member).Get("/admin/kiosks").AssertForbidden()
	client.ActingAs(&member).Post("/admin/kiosks", url.Values{"name": {"Bar"}}).AssertForbidden()
	client.AssertDatabaseCount("kiosks", 1)

	client.ActingAs(&admin).Get("/admin/kiosks").AssertOK().AssertInertia("Admin/Kiosks")
}

func TestAnAdminAddsAKioskAndSeesItsTokenOnce(t *testing.T) {
	client := tests.New(t)
	admin := createUser(client, true)
	client = client.ActingAs(&admin)

	client.Post("/admin/kiosks", url.Values{"name": {"Entrance"}}).AssertRedirect("/admin/kiosks")
	client.AssertDatabaseHas("kiosks", db.Values{"name": "Entrance"})

	client.Post("/admin/kiosks", url.Values{"name": {""}}).AssertInvalid("name")
}

func TestAdminControlsPrintingPerKiosk(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	createKiosk(t, client, "Lobby", "other")
	path := fmt.Sprintf("/admin/kiosks/%d/printing", kiosk.ID)
	admin := createUser(client, true)
	browser := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))
	client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").AssertJSONPath("printing_disabled", false)
	for _, mode := range []string{"off", "on"} {
		browser.PutJSON(path, map[string]string{"mode": mode}).AssertRedirect("/admin/kiosks").AssertProp("kiosks.0.printing_disabled", mode == "off")
		client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").AssertJSONPath("printing_disabled", mode == "off")
		client.WithToken("other").GetJSON("/api/v1/kiosk/me").AssertJSONPath("printing_disabled", false)
	}
}
