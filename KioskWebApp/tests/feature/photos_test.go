package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

var serverEnv = laraveltest.Env(map[string]string{
	"SERVER_URL":  "https://server.test",
	"KIOSK_TOKEN": "kiosk-secret",
})

// assignedServer fakes a server that has this kiosk at event 7.
func assignedServer(client *laraveltest.Client) *httpclienttest.Fake {
	return httpclienttest.New(client).
		Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(map[string]any{"kiosk_id": 1, "event_id": 7}))
}

func turnFields() url.Values {
	return url.Values{
		"a_id":        {"7f9c1c3e-0a5b-4d43-9a39-3a5c4c1f0a01"},
		"b_id":        {"7f9c1c3e-0a5b-4d43-9a39-3a5c4c1f0a02"},
		"captured_at": {"2026-12-18T12:00:00Z"},
	}
}

func turnPhotos() []webtest.File {
	return []webtest.File{
		webtest.FakeImage("a", "a.png", 64, 48),
		webtest.FakeImage("b", "b.png", 64, 48),
	}
}

func TestATurnsPhotosGoToTheServer(t *testing.T) {
	client := tests.New(t, serverEnv)
	server := assignedServer(client)

	client.Upload("/api/photos", turnFields(), turnPhotos()...).AssertNoContent()

	// The kiosk asks for its event once, then sends both photos to it...
	server.AssertSentCount(3)
	for _, photo := range []struct{ field, id, leaderboard string }{
		{"a.png", turnFields().Get("a_id"), "false"},
		{"b.png", turnFields().Get("b_id"), "true"},
	} {
		server.AssertSent(func(req *httpclienttest.Request) bool {
			return req.Method == http.MethodPost &&
				req.HasHeader("Authorization", "Bearer kiosk-secret") &&
				req.HasFile("photo", photo.field) &&
				req.Data()["client_photo_id"] == photo.id &&
				req.Data()["event_id"] == "7" &&
				req.Data()["leaderboard"] == photo.leaderboard
		})
	}
}

func TestAKioskWithoutAServerSaysSo(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SERVER_URL": ""}))
	server := httpclienttest.New(client)

	client.Upload("/api/photos", turnFields(), turnPhotos()...).AssertStatus(http.StatusServiceUnavailable)

	server.AssertNothingSent()
}

func TestAKioskTheServerHasAtNoEventRunsOnItsOwn(t *testing.T) {
	client := tests.New(t, serverEnv)
	server := httpclienttest.New(client).
		Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(map[string]any{"kiosk_id": 1, "event_id": nil}))

	client.Upload("/api/photos", turnFields(), turnPhotos()...).AssertStatus(http.StatusServiceUnavailable)
	client.GetJSON("/api/leaderboard").AssertStatus(http.StatusServiceUnavailable)

	server.AssertNotSent(func(req *httpclienttest.Request) bool { return req.Method == http.MethodPost })
}

func TestAServerThatRefusesThePhotoIsABadGateway(t *testing.T) {
	client := tests.New(t, serverEnv)
	server := assignedServer(client).Respond("server.test/api/v1/photos", httpclienttest.Status(http.StatusUnauthorized))

	client.Upload("/api/photos", turnFields(), turnPhotos()...).AssertStatus(http.StatusBadGateway)

	// A refusal isn't sent again, and the photo that counts went first...
	posts := 0
	for _, req := range server.Sent() {
		if req.Method == http.MethodPost {
			posts++
			if !req.HasFile("photo", "b.png") {
				t.Fatalf("the first photo sent was %s, want the posed photo", req.URL)
			}
		}
	}
	if posts != 1 {
		t.Fatalf("%d photos sent, want 1", posts)
	}
}

func TestAPhotoIsSentAgainWhenTheServerStumbles(t *testing.T) {
	client := tests.New(t, serverEnv)
	assignedServer(client).Respond("server.test/api/v1/photos", httpclienttest.NewSequence(
		httpclienttest.Status(http.StatusInternalServerError),
		httpclienttest.Status(http.StatusOK),
		httpclienttest.Status(http.StatusOK),
	))

	client.Upload("/api/photos", turnFields(), turnPhotos()...).AssertNoContent()
}

func TestATurnNeedsBothPhotos(t *testing.T) {
	client := tests.New(t, serverEnv)
	server := httpclienttest.New(client)

	client.Upload("/api/photos", turnFields(), turnPhotos()[0]).AssertStatus(http.StatusUnprocessableEntity)

	server.AssertNothingSent()
}

func TestATurnsPhotosNeedTheirIDs(t *testing.T) {
	client := tests.New(t, serverEnv)
	server := httpclienttest.New(client)
	fields := turnFields()
	fields.Set("b_id", "not-a-uuid")

	client.Upload("/api/photos", fields, turnPhotos()...).AssertStatus(http.StatusUnprocessableEntity)

	server.AssertNothingSent()
}

func TestTheBoothShowsTheServersLeaderboard(t *testing.T) {
	client := tests.New(t, serverEnv)
	top := []map[string]any{{"guest_id": 3, "rank": 1, "photos": 4, "thumbnail": "data:image/png;base64,AA=="}}
	mine := []map[string]any{{"guest_id": 8, "rank": 9, "photos": 1, "thumbnail": "data:image/png;base64,AA=="}}
	server := assignedServer(client).
		Respond("server.test/api/v1/events/7/leaderboard*", httpclienttest.JSON(map[string]any{"data": top, "total": 1, "in_photos": mine, "waiting": 1}))

	client.GetJSON("/api/leaderboard?photos=a-id,b-id&offset=10&limit=10").AssertOK().
		AssertJSON(map[string]any{"data": top, "total": 1, "in_photos": mine, "waiting": 1})

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodGet &&
			req.HasHeader("Authorization", "Bearer kiosk-secret") &&
			strings.HasSuffix(req.URL, "/api/v1/events/7/leaderboard?limit=10&offset=10&photos=a-id%2Cb-id")
	})
}

func TestTheBoothAsksForAPageFromAnyPlace(t *testing.T) {
	client := tests.New(t, serverEnv)
	server := assignedServer(client).
		Respond("server.test/api/v1/events/7/leaderboard*", httpclienttest.JSON(map[string]any{"data": []any{}, "total": 0, "in_photos": []any{}, "waiting": 0}))

	client.GetJSON("/api/leaderboard?offset=10").AssertOK()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/api/v1/events/7/leaderboard?offset=10&photos=")
	})
}

func TestTheLeaderboardOfAKioskWithoutAServer(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SERVER_URL": ""}))
	server := httpclienttest.New(client)

	client.GetJSON("/api/leaderboard").AssertStatus(http.StatusServiceUnavailable)

	server.AssertNothingSent()
}

func TestAnUnreachableLeaderboardIsABadGateway(t *testing.T) {
	client := tests.New(t, serverEnv)
	assignedServer(client).Respond("server.test/api/v1/events/*", httpclienttest.Status(http.StatusInternalServerError))

	client.GetJSON("/api/leaderboard").AssertStatus(http.StatusBadGateway)
}

func TestAKioskMovedToAnotherEventSendsItsPhotosThere(t *testing.T) {
	client := tests.New(t, serverEnv)
	server := httpclienttest.New(client).
		Respond("server.test/api/v1/kiosk/me", httpclienttest.NewSequence(
			httpclienttest.JSON(map[string]any{"kiosk_id": 1, "event_id": 7}),
			httpclienttest.JSON(map[string]any{"kiosk_id": 1, "event_id": 8}),
		)).
		Respond("server.test/api/v1/photos", httpclienttest.NewSequence(
			httpclienttest.Status(http.StatusForbidden),
			httpclienttest.Status(http.StatusOK),
			httpclienttest.Status(http.StatusOK),
		))

	client.Upload("/api/photos", turnFields(), turnPhotos()...).AssertNoContent()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.HasFile("photo", "b.png") && req.Data()["event_id"] == "8"
	})
}

func TestATurnWhoseCountingPhotoIsStoredStillShowsItsBoard(t *testing.T) {
	client := tests.New(t, serverEnv)
	// The posed photo goes first and is stored; the candid one is refused...
	assignedServer(client).Respond("server.test/api/v1/photos", httpclienttest.NewSequence(
		httpclienttest.Status(http.StatusOK),
		httpclienttest.Status(http.StatusUnprocessableEntity),
	))

	client.Upload("/api/photos", turnFields(), turnPhotos()...).AssertNoContent()
}
