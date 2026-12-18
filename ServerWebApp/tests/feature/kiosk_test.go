package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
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

func TestAKioskCanJoinItsActivationChannelButNotAnothers(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))
	mine := createKiosk(t, client, "Entrance", kioskToken)
	other := createKiosk(t, client, "Bar", "other-token")

	subscribe := func(channel string) *webtest.Response {
		return client.WithToken(kioskToken).PostJSON("/api/v1/kiosk/subscription", map[string]string{
			"socket_id":    "1234.5678",
			"channel_name": channel,
		})
	}

	subscribe(fmt.Sprintf("private-kiosk.%d.activation", mine.ID)).AssertOK().AssertJSONStructure([]string{"auth"})
	subscribe(fmt.Sprintf("private-kiosk.%d.activation", other.ID)).AssertForbidden()
	subscribe(fmt.Sprintf("private-kiosk.%d.other", mine.ID)).AssertForbidden()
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

func TestAttachingAKioskToAnEventTellsTheKiosk(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)

	client.Command(fmt.Sprintf("kiosk:assign %d 7", kiosk.ID)).AssertSuccessful()

	client.AssertDatabaseHas("kiosks", db.Values{"id": kiosk.ID, "event_id": 7})
	client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").AssertOK().AssertJSONPath("event_id", float64(7))
	broadcasts.AssertBroadcasted(func(_ events.KioskAssigned, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == broadcast.Private(fmt.Sprintf("kiosk.%d.activation", kiosk.ID)) &&
			b.Payload()["event_id"] == float64(7)
	})
}

func TestDetachingAKioskBlocksItAgain(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	client.Command(fmt.Sprintf("kiosk:assign %d 7", kiosk.ID)).AssertSuccessful()
	broadcasts := broadcasttest.New(client)

	client.Command(fmt.Sprintf("kiosk:assign %d", kiosk.ID)).AssertSuccessful()

	client.AssertDatabaseHas("kiosks", db.Values{"id": kiosk.ID, "event_id": nil})
	broadcasts.AssertBroadcasted(func(_ events.KioskAssigned, b broadcasttest.Broadcast) bool {
		return b.Payload()["event_id"] == nil
	})
}

func TestAKioskCannotBeAttachedToAnEventThatCannotExist(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)

	for _, id := range []string{"0", "-3"} {
		client.CommandArgs([]string{"kiosk:assign", fmt.Sprint(kiosk.ID), "--", id}).AssertFailed()
	}

	client.AssertDatabaseHas("kiosks", db.Values{"id": kiosk.ID, "event_id": nil})
	broadcasts.AssertNothingBroadcasted()
}

func TestRegisteringAKioskPrintsATokenThatWorks(t *testing.T) {
	client := tests.New(t)

	client.Command("kiosk:register Main entrance").
		AssertSuccessful().
		AssertOutputContains("KIOSK_TOKEN=")

	client.AssertDatabaseHas("kiosks", db.Values{"name": "Main entrance"})
}
