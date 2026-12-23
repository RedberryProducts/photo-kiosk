package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/tests"
)

var seed = map[string]any{
	"theme": "WORK_BREAKDOWN",
	"scene": "putting off a deadline",
	"shape": "story",
	"avoid": []string{},
}

func connected(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{
		"SERVER_URL":  "https://server.test",
		"KIOSK_TOKEN": "kiosk-secret",
	}))
}

func TestTheBoothGetsItsRoastFromTheServer(t *testing.T) {
	client := connected(t)
	server := httpclienttest.New(client).
		Respond("server.test/api/v1/roasts", httpclienttest.JSON(map[string]string{"punchline": "Every Monday."}))

	client.PostJSON("/api/roasts", seed).AssertOK().AssertJSONPath("punchline", "Every Monday.")

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost &&
			req.URL == "https://server.test/api/v1/roasts" &&
			req.HasHeader("Authorization", "Bearer kiosk-secret") &&
			req.Data()["theme"] == "WORK_BREAKDOWN" &&
			req.Data()["scene"] == "putting off a deadline" &&
			req.Data()["shape"] == "story"
	})
}

func TestTheBoothFallsBackWhenTheServerCantRoast(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).Respond("server.test/*", httpclienttest.Status(http.StatusServiceUnavailable))

	client.PostJSON("/api/roasts", seed).AssertStatus(http.StatusServiceUnavailable)
}

func TestTheBoothFallsBackWhenTheServerIsUnreachable(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).Respond("server.test/*", httpclienttest.FailedConnection())

	client.PostJSON("/api/roasts", seed).AssertStatus(http.StatusServiceUnavailable)
}

func TestTheBoothFallsBackWithoutAServerConfigured(t *testing.T) {
	client := tests.New(t)
	server := httpclienttest.New(client)

	client.PostJSON("/api/roasts", seed).AssertStatus(http.StatusServiceUnavailable)
	server.AssertNothingSent()
}
