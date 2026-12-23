package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestAnAdminRenamesAKioskWithoutChangingItsTokenOrEvent(t *testing.T) {
	client, event := kioskAtEvent(t)
	var id int64
	client.GetJSON("/api/v1/kiosk/me").AssertOK().
		AssertJSONPathWhere("kiosk_id", func(value int64) bool { id = value; return id > 0 })

	admin := createUser(client, true)
	browser := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))
	browser.PutJSON(fmt.Sprintf("/admin/kiosks/%d", id), map[string]string{"name": "Lobby"}).
		AssertRedirect("/admin/kiosks").
		AssertProp("kiosks.0.name", "Lobby").
		AssertFlash("kiosk_notice", "Kiosk renamed to Lobby.").
		AssertFlashMissing("kiosk_token")

	client.GetJSON("/api/v1/kiosk/me").AssertOK().
		AssertJSONPath("kiosk_id", id).
		AssertJSONPath("name", "Lobby").
		AssertJSONPath("event_id", event.ID)
}

func TestRenamingAKioskRequiresAnAdminAndAValidName(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	path := fmt.Sprintf("/admin/kiosks/%d", kiosk.ID)
	member, admin := createUser(client, false), createUser(client, true)

	client.Put(path, url.Values{"name": {"Lobby"}}).AssertRedirect("/admin/login")
	client.ActingAs(&member).Put(path, url.Values{"name": {"Lobby"}}).AssertForbidden()
	for _, name := range []string{"   ", strings.Repeat("x", 121)} {
		client.ActingAs(&admin).Put(path, url.Values{"name": {name}}).AssertInvalid("name")
	}
	client.AssertDatabaseHas("kiosks", db.Values{"id": kiosk.ID, "name": "Entrance"})
}
