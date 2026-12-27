package feature_test

import (
	"bytes"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/services"
	"app/tests"
)

const sessionID = "0b9b2f4e-6c1d-4c7a-9a43-3f0e2d7c8b15"

const galleryURL = "https://server.test/s/k-" + sessionID

func TestTheRelayStoresTheRoastWithPlainLineBreaks(t *testing.T) {
	client := connected(t)
	server := photoServer(client, assigned)

	client.Upload("/api/photo-sessions", deliverPhotos("one\r\ntwo\r\nthree"), photos()...).AssertOK()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/complete") && req.Data()["roast"] == "one\ntwo\nthree"
	})
}

func deliverPhotos(roast string) url.Values {
	return url.Values{"session_id": {sessionID}, "captured_at": {"2025-01-01T00:00:00Z"}, "roast": {roast}}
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
		Respond("server.test/api/v1/offline-photo-sessions", httpclienttest.JSON(map[string]string{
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
			req.Data()["captured_at"] == "2025-01-01T00:00:00Z" &&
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
			req.URL == "https://server.test/api/v1/offline-photo-sessions" &&
			req.Data()["session_id"] == sessionID &&
			req.Data()["captured_at"] == "2025-01-01T00:00:00Z"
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

func TestRejectedVisitsKeepFilesWithoutIssuingALink(t *testing.T) {
	for _, test := range []struct {
		path   string
		status int
	}{
		{"kiosk/me", http.StatusUnauthorized},
		{"offline-photo-sessions", http.StatusForbidden},
		{"photos", http.StatusUnprocessableEntity},
		{"photo-sessions/*/complete", http.StatusConflict},
	} {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			root := t.TempDir()
			client := tests.New(t, laraveltest.Env(map[string]string{
				"PHOTO_QUEUE_DIR": root, "SERVER_URL": "https://server.test", "KIOSK_TOKEN": "kiosk-secret",
			}))
			httpclienttest.New(client).
				Respond("server.test/api/v1/"+test.path, httpclienttest.Status(test.status)).
				Respond("server.test/*", httpclienttest.JSON(assigned))
			client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).AssertStatus(http.StatusServiceUnavailable)
			for _, name := range []string{"data.json", "photo-1.png", "photo-2.png"} {
				if _, err := os.Stat(filepath.Join(root, sessionID, name)); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestTheBoothKeepsItsLinkWhenTheServerFails(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).
		Respond("server.test/api/v1/photos", httpclienttest.Status(http.StatusInternalServerError)).
		Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(assigned)).
		Respond("server.test/*", httpclienttest.JSON(map[string]string{"session_gallery_url": galleryURL}))

	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).
		AssertOK().AssertJSONPath("url", galleryURL)
}

func TestTheBoothKeepsItsLinkWhenTheServerIsUnreachable(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"PHOTO_QUEUE_DIR": t.TempDir(), "SERVER_URL": "http://127.0.0.1", "GALLERY_URL": "https://server.test/", "KIOSK_TOKEN": "kiosk-secret",
	}))
	httpclienttest.New(client).Respond("127.0.0.1/*", httpclienttest.FailedConnection())

	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).
		AssertOK().AssertJSONPath("url", galleryURL)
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

func TestPendingVisitSurvivesRestartAndRequiresMatchingCompletion(t *testing.T) {
	root := t.TempDir()
	booth := func() *laraveltest.Client {
		return tests.New(t, laraveltest.Env(map[string]string{
			"PHOTO_QUEUE_DIR": root, "SERVER_URL": "https://server.test", "KIOSK_TOKEN": "kiosk-secret",
		}))
	}
	first := booth()
	httpclienttest.New(first).Respond("server.test/*", httpclienttest.FailedConnection())
	files := photos()
	first.Upload("/api/photo-sessions", withDamage(deliverPhotos("remember me"), meetingDamage), files...).AssertOK().AssertJSONPath("url", galleryURL)
	dir := filepath.Join(root, sessionID)
	check := func() {
		t.Helper()
		for i, name := range []string{"photo-1.png", "photo-2.png"} {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil || !bytes.Equal(data, files[i].Content) {
				t.Fatalf("missing or changed %s: %v", name, err)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "data.json")); err != nil {
			t.Fatal(err)
		}
	}
	check()
	replay := deliverPhotos("changed")
	replay.Set("captured_at", "2025-01-02T00:00:00Z")
	first.Upload("/api/photo-sessions", replay, photos()...).AssertOK().AssertJSONPath("url", galleryURL)
	check()
	data, err := os.ReadFile(filepath.Join(dir, "data.json"))
	if err != nil || !bytes.Contains(data, []byte("2025-01-01T00:00:00Z")) || !bytes.Contains(data, []byte("remember me")) {
		t.Fatal("retry replaced pending manifest", err)
	}
	retry := func(client *laraveltest.Client) {
		t.Helper()
		ctx := client.Context()
		if err := services.From(ctx).Photos.Retry(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// Simulate an older kiosk restarting with a queued capture.
	if err := os.Rename(filepath.Join(dir, "data.json"), filepath.Join(dir, "pending.json")); err != nil {
		t.Fatal(err)
	}
	second := booth()
	httpclienttest.New(second).
		Respond("server.test/api/v1/photo-sessions/*/complete", httpclienttest.JSON(map[string]string{"status": "completed", "session_id": sessionID, "session_gallery_url": "https://server.test/s/wrong"})).
		Respond("server.test/*", httpclienttest.JSON(map[string]any{}))
	retry(second)
	check()
	third := booth()
	server := photoServer(third, assigned)
	retry(third)
	server.AssertSent(sentPhoto("1"))
	server.AssertSent(sentPhoto("2"))
	server.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/complete") && req.Data()["roast"] == "remember me" && sentDamage(req)["repair"] == meetingDamage["repair"]
	})
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("delivered folder remains: %v", err)
	}
	retry(third)
	server.AssertSentCount(4)
}

func TestLocalSaveFailureDoesNotIssueADeadLink(t *testing.T) {
	root := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(root, nil, 0600); err != nil {
		t.Fatal(err)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{
		"PHOTO_QUEUE_DIR": root, "SERVER_URL": "https://server.test", "KIOSK_TOKEN": "kiosk-secret",
	}))
	server := httpclienttest.New(client)
	client.Upload("/api/photo-sessions", deliverPhotos("roast"), photos()...).AssertStatus(http.StatusServiceUnavailable)
	server.AssertNothingSent()
}

func TestPendingVisitCanRecoverCompletionAfterTheEventEnds(t *testing.T) {
	root := t.TempDir()
	booth := func() *laraveltest.Client {
		return tests.New(t, laraveltest.Env(map[string]string{
			"PHOTO_QUEUE_DIR": root, "SERVER_URL": "https://server.test", "KIOSK_TOKEN": "kiosk-secret",
		}))
	}
	first := booth()
	httpclienttest.New(first).Respond("server.test/*", httpclienttest.FailedConnection())
	first.Upload("/api/photo-sessions", deliverPhotos("test"), photos()...).AssertOK()
	second := booth()
	photoServer(second, map[string]any{"event_id": nil})
	second.Upload("/api/photo-sessions", deliverPhotos("test"), photos()...).AssertOK().AssertJSONPath("number", 257)
}

func TestNoActiveEventDoesNotIssueLink(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(map[string]any{"event_id": nil}))
	client.Upload("/api/photo-sessions", deliverPhotos("test"), photos()...).AssertStatus(http.StatusServiceUnavailable)
}

func TestCaptureTimeRequiredAndNotInFuture(t *testing.T) {
	client := connected(t)
	for _, value := range []string{"", "wrong", "2999-01-01T00:00:00Z"} {
		form := deliverPhotos("test")
		form.Set("captured_at", value)
		client.Upload("/api/photo-sessions", form, photos()...).AssertUnprocessable()
	}
}

func TestRetryRemovesOnlyAbandonedStaging(t *testing.T) {
	root := t.TempDir()
	dir, err := os.MkdirTemp(root, ".saving-")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "photo-1.jpg"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := tests.New(t, laraveltest.Env(map[string]string{"PHOTO_QUEUE_DIR": root})).Context()
	if err := services.From(ctx).Photos.Retry(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("staging was left behind")
	}
}

func TestOutageStopsScanButRejectedVisitsDoNot(t *testing.T) {
	root := t.TempDir()
	booth := func() *laraveltest.Client {
		return tests.New(t, laraveltest.Env(map[string]string{"PHOTO_QUEUE_DIR": root, "SERVER_URL": "https://server.test", "KIOSK_TOKEN": "kiosk-secret"}))
	}
	first := booth()
	httpclienttest.New(first).Respond("server.test/*", httpclienttest.FailedConnection())
	for _, id := range []string{sessionID, "abc12345-1111-4444-8888-123456789abc"} {
		form := deliverPhotos("test")
		form.Set("session_id", id)
		first.Upload("/api/photo-sessions", form, photos()...).AssertOK()
	}
	for _, tc := range []struct {
		answer httpclienttest.Answer
		count  int
	}{
		{httpclienttest.FailedConnection(), 1},
		{httpclienttest.Status(http.StatusForbidden), 2},
	} {
		client := booth()
		server := httpclienttest.New(client).Respond("server.test/*", tc.answer)
		ctx := client.Context()
		if err := services.From(ctx).Photos.Retry(ctx); err != nil {
			t.Fatal(err)
		}
		server.AssertSentCount(tc.count)
	}
}
