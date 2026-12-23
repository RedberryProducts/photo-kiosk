package feature_test

import (
	"fmt"
	"testing"

	"app/tests"
)

func TestAnAdminDeletesAKioskAndItsTokenStopsWorking(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	createKiosk(t, client, "Bar", "other-token")
	admin := createUser(client, true)
	path := fmt.Sprintf("/admin/kiosks/%d", kiosk.ID)

	browser := inertiaAdmin(t, client.ActingAs(&admin))
	browser.Delete(path).
		AssertRedirect("/admin/kiosks").
		AssertFlash("kiosk_notice", "Entrance was deleted.")

	client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").AssertUnauthorized()
	client.WithToken("other-token").GetJSON("/api/v1/kiosk/me").AssertOK()
	browser.PutJSON(path, map[string]string{"name": "Lobby"}).AssertNotFound()
	browser.Delete(path).AssertNotFound()
}

func TestOnlyAnAdminCanDeleteAKiosk(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	member := createUser(client, false)
	path := fmt.Sprintf("/admin/kiosks/%d", kiosk.ID)

	client.Delete(path).AssertRedirect("/admin/login")
	client.ActingAs(&member).Delete(path).AssertForbidden()

	client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").AssertOK()
}
