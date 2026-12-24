package feature_test

import (
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

const sessionID = "0b9b2f4e-6c1d-4c7a-9a43-3f0e2d7c8b15"

const galleryURL = "https://server.test/s/" + sessionID

func TestTheRelayStoresTheRoastWithPlainLineBreaks(t *testing.T) {
	client := connected(t)
	server := photoServer(client, assigned)

	client.Upload("/api/photo-sessions", deliverPhotos("one\r\ntwo\r\nthree"), photos()...).AssertOK()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/complete") && req.Data()["roast"] == "one\ntwo\nthree"
	})
}

func deliverPhotos(roast string) url.Values {
	return url.Values{"session_id": {sessionID}, "roast": {roast}}
}

func photos() []webtest.File {
	return []webtest.File{
		webtest.FakeImage("photo_a", "a.png", 8, 8),
		webtest.FakeImage("photo_b", "b.png", 8, 8),
	}
}

func photoServer(client *laraveltest.Client, me map[string]any) *httpclienttest.Fake {
	return httpclienttest.New(client).
		Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(me)).
		Respond("server.test/api/v1/photo-sessions/*/complete", httpclienttest.JSON(map[string]any{
			"session_id":          sessionID,
			"status":              "completed",
			"event_gallery_url":   "https://server.test/e/42",
			"session_gallery_url": galleryURL,
			"report_number":       257,
		})).
		Respond("server.test/api/v1/photo-sessions", httpclienttest.JSON(map[string]string{
			"session_id": sessionID,
			"status":     "in_progress",
		}).WithStatus(http.StatusCreated)).
		Respond("server.test/api/v1/photos", httpclienttest.JSON(map[string]any{"data": map[string]any{}})).
		PreventStrayRequests()
}

var assigned = map[string]any{"kiosk_id": 1, "name": "Booth", "event_id": 42}

func sentPhoto(position string) func(*httpclienttest.Request) bool {
	return func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost &&
			req.URL == "https://server.test/api/v1/photos" &&
			req.HasHeader("Authorization", "Bearer kiosk-secret") &&
			req.Data()["photo_session_id"] == sessionID &&
			req.Data()["position"] == position &&
			req.Data()["captured_at"] != "" &&
			len(req.Files) == 1 && req.Files[0].Field == "photo"
	}
}

func TestTheBoothDeliversASessionToTheServer(t *testing.T) {
	client := connected(t)
	server := photoServer(client, assigned)

	client.Upload("/api/photo-sessions", deliverPhotos("You booked a meeting.\nAbout fewer meetings.\nEvery Monday."), photos()...).
		AssertOK().
		AssertJSONPath("url", galleryURL).
		AssertJSONPath("number", 257)

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodGet &&
			req.URL == "https://server.test/api/v1/kiosk/me" &&
			req.HasHeader("Authorization", "Bearer kiosk-secret")
	})
	server.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost &&
			req.URL == "https://server.test/api/v1/photo-sessions" &&
			req.Data()["session_id"] == sessionID &&
			req.Data()["event_id"] == float64(42)
	})
	server.AssertSent(sentPhoto("1"))
	server.AssertSent(sentPhoto("2"))
	server.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost &&
			req.URL == "https://server.test/api/v1/photo-sessions/"+sessionID+"/complete" &&
			req.Data()["roast"] == "You booked a meeting.\nAbout fewer meetings.\nEvery Monday."
	})
	server.AssertSentCount(5)
}

func TestTheBoothTruncatesAnOverlongRoast(t *testing.T) {
	client := connected(t)
	server := photoServer(client, assigned)

	client.Upload("/api/photo-sessions", deliverPhotos(strings.Repeat("ő", 600)), photos()...).AssertOK()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/complete") && req.Data()["roast"] == strings.Repeat("ő", 500)
	})
}

func TestTheBoothGetsNoLinkWithoutAnActiveEvent(t *testing.T) {
	client := connected(t)
	server := photoServer(client, map[string]any{"kiosk_id": 1, "name": "Booth", "event_id": nil})

	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).
		AssertStatus(http.StatusServiceUnavailable).
		AssertJSONPath("error", "cloud: the kiosk has no active event")

	server.AssertSentCount(1)
}

func TestTheBoothGetsNoLinkWhenTheServerFails(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).
		Respond("server.test/api/v1/photos", httpclienttest.Status(http.StatusInternalServerError)).
		Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(assigned)).
		Respond("server.test/*", httpclienttest.JSON(map[string]string{"session_gallery_url": galleryURL}))

	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).
		AssertStatus(http.StatusServiceUnavailable)
}

func TestTheBoothGetsNoLinkWhenTheServerIsUnreachable(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).Respond("server.test/*", httpclienttest.FailedConnection())

	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).
		AssertStatus(http.StatusServiceUnavailable)
}

func TestTheBoothGetsNoLinkWithoutAServerConfigured(t *testing.T) {
	client := tests.New(t)
	server := httpclienttest.New(client)

	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).
		AssertStatus(http.StatusServiceUnavailable)
	server.AssertNothingSent()
}

func TestTheRelayRejectsAPhotoTheServerWouldRefuse(t *testing.T) {
	client := connected(t)
	server := photoServer(client, assigned)
	oversized := webtest.FakeImage("photo_b", "b.png", 8, 8)
	oversized.Content = append(oversized.Content, make([]byte, 10<<20)...)

	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()[0], oversized).
		AssertUnprocessable().AssertInvalid("photo_b")

	server.AssertNothingSent()
}

func TestTheRelayThrottlesDeliveries(t *testing.T) {
	client := connected(t)
	photoServer(client, assigned)

	for range 10 {
		client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).AssertOK()
	}

	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).AssertStatus(http.StatusTooManyRequests)
}

func withDamage(form url.Values, damage map[string]string) url.Values {
	for key, value := range damage {
		form.Set("damage["+key+"]", value)
	}

	return form
}

var meetingDamage = map[string]string{
	"item_a":      "One meeting",
	"item_b":      "Weekly repeat",
	"condition":   "You added a meeting to remove one.",
	"repair":      "Cancel Monday’s meeting. Goal reached.",
	"warranty":    "Void if we meet to celebrate.",
	"bright_side": "You just gave everyone an hour of Monday back.",
}

func sentDamage(req *httpclienttest.Request) map[string]any {
	damage, _ := req.Data()["damage"].(map[string]any)
	return damage
}

func TestTheRelaySendsTheDamageReportWithTheRoast(t *testing.T) {
	client := connected(t)
	server := photoServer(client, assigned)

	client.Upload("/api/photo-sessions", withDamage(deliverPhotos("roast"), meetingDamage), photos()...).AssertOK()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		damage := sentDamage(req)
		if !strings.HasSuffix(req.URL, "/complete") || len(damage) != len(meetingDamage) {
			return false
		}
		for key, value := range meetingDamage {
			if damage[key] != value {
				return false
			}
		}
		return true
	})
}

func TestTheRelayCutsAnOverlongDamageReportPart(t *testing.T) {
	client := connected(t)
	server := photoServer(client, assigned)
	damage := maps.Clone(meetingDamage)
	damage["repair"] = strings.Repeat("ő", 250)

	client.Upload("/api/photo-sessions", withDamage(deliverPhotos("roast"), damage), photos()...).AssertOK()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/complete") && sentDamage(req)["repair"] == strings.Repeat("ő", 200)
	})
}

func TestTheRelayLeavesOutADamageReportWithAGap(t *testing.T) {
	client := connected(t)
	server := photoServer(client, assigned)
	damage := maps.Clone(meetingDamage)
	damage["warranty"] = " "

	client.Upload("/api/photo-sessions", withDamage(deliverPhotos("roast"), damage), photos()...).AssertOK()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		_, sent := req.Data()["damage"]
		return strings.HasSuffix(req.URL, "/complete") && req.Data()["roast"] == "roast" && !sent
	})
}

func TestDisabledPrintingStillDeliversTheGalleryLink(t *testing.T) {
	client := connected(t)
	photoServer(client, map[string]any{"event_id": 42, "printing_disabled": true})
	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).AssertOK().
		AssertJSONPath("url", galleryURL).AssertJSONPath("printing_disabled", true)
}
