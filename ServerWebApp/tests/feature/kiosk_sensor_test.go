package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/tests"
)

func TestAnAdminControlsEachKioskSensorIndependently(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	createKiosk(t, client, "Lobby", "other-token")
	path := fmt.Sprintf("/admin/kiosks/%d/sensor", kiosk.ID)
	admin := createUser(client, true)
	panel := inertiaAdmin(t, client.ActingAs(&admin))
	booth := client.NewBrowser().WithToken(kioskToken)
	booth.GetJSON("/api/v1/kiosk/me").AssertOK().AssertJSONPath("sensor_enabled", true)

	// Repeating a disable request must leave the sensor off.
	for _, enabled := range []bool{false, false, true} {
		panel.PutJSON(path, map[string]bool{"sensor_enabled": enabled}).
			AssertRedirect("/admin/kiosks").
			AssertProp("kiosks.0.sensor_enabled", enabled).
			AssertProp("kiosks.1.sensor_enabled", true)
		booth.GetJSON("/api/v1/kiosk/me").AssertOK().AssertJSONPath("sensor_enabled", enabled)
	}
}

func TestOnlyAnAdminCanChangeTheKioskSensor(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	member := createUser(client, false)
	path := fmt.Sprintf("/admin/kiosks/%d/sensor", kiosk.ID)
	form := url.Values{"sensor_enabled": {"false"}}

	client.Put(path, form).AssertRedirect("/admin/login")
	client.ActingAs(&member).Put(path, form).AssertForbidden()
	client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").AssertOK().AssertJSONPath("sensor_enabled", true)
}

func TestTheKioskSensorRequiresAValidSetting(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	admin := createUser(client, true)
	panel := inertiaAdmin(t, client.ActingAs(&admin))
	path := fmt.Sprintf("/admin/kiosks/%d/sensor", kiosk.ID)

	for _, body := range []map[string]any{{}, {"sensor_enabled": nil}, {"sensor_enabled": "invalid"}} {
		panel.PutJSON(path, body).AssertStatus(422).AssertInvalid("sensor_enabled")
	}
	client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").AssertOK().AssertJSONPath("sensor_enabled", true)
}

func TestAnAdminCannotChangeADeletedKioskSensor(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	admin := createUser(client, true)
	panel := inertiaAdmin(t, client.ActingAs(&admin))
	path := fmt.Sprintf("/admin/kiosks/%d", kiosk.ID)

	panel.Delete(path).AssertRedirect("/admin/kiosks")
	panel.PutJSON(path+"/sensor", map[string]bool{"sensor_enabled": false}).AssertNotFound()
	client.WithToken(kioskToken).GetJSON("/api/v1/kiosk/me").AssertUnauthorized()
}
