package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/tests"
)

const boardOf = "server.test/api/v1/photo-sessions/" + sessionID + "/leaderboard*"

func TestTheBoothShowsTheServersLeaderboard(t *testing.T) {
	client := connected(t)
	top := []map[string]any{{"guest_id": 3, "rank": 1, "photos": 4, "thumbnail": "data:image/png;base64,AA=="}}
	mine := []map[string]any{{"guest_id": 8, "rank": 9, "photos": 1, "thumbnail": "data:image/png;base64,AA=="}}
	server := httpclienttest.New(client).
		Respond(boardOf, httpclienttest.JSON(map[string]any{"data": top, "total": 1, "in_photos": mine, "waiting": 1})).
		PreventStrayRequests()

	client.GetJSON("/api/leaderboard?session=" + sessionID + "&offset=10&limit=10").AssertOK().
		AssertJSON(map[string]any{"data": top, "total": 1, "in_photos": mine, "waiting": 1})

	// The session names the event, so the kiosk doesn't ask the server which one it is at...
	server.AssertSentCount(1)
	server.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodGet &&
			req.HasHeader("Authorization", "Bearer kiosk-secret") &&
			strings.HasSuffix(req.URL, "/api/v1/photo-sessions/"+sessionID+"/leaderboard?limit=10&offset=10")
	})
}

func TestTheBoothAsksForAPageFromAnyPlace(t *testing.T) {
	client := connected(t)
	server := httpclienttest.New(client).
		Respond(boardOf, httpclienttest.JSON(map[string]any{"data": []any{}, "total": 0, "in_photos": []any{}, "waiting": 0}))

	client.GetJSON("/api/leaderboard?session=" + sessionID + "&offset=10").AssertOK()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/leaderboard?offset=10")
	})
}

func TestTheLeaderboardNeedsTheTurnsSession(t *testing.T) {
	client := connected(t)
	server := httpclienttest.New(client)

	client.GetJSON("/api/leaderboard").AssertStatus(http.StatusUnprocessableEntity)
	client.GetJSON("/api/leaderboard?session=not-a-uuid").AssertStatus(http.StatusUnprocessableEntity)

	server.AssertNothingSent()
}

func TestTheLeaderboardOfAKioskWithoutAServer(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SERVER_URL": ""}))
	server := httpclienttest.New(client)

	client.GetJSON("/api/leaderboard?session=" + sessionID).AssertStatus(http.StatusServiceUnavailable)

	server.AssertNothingSent()
}

func TestAnUnreachableLeaderboardIsABadGateway(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).Respond(boardOf, httpclienttest.Status(http.StatusInternalServerError))

	client.GetJSON("/api/leaderboard?session=" + sessionID).AssertStatus(http.StatusBadGateway)
}
