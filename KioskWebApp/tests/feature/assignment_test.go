package feature_test

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"

	"app/bootstrap"
	"app/services"
	"app/tests"
)

func TestBoothRemembersAssignmentDuringOutages(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).Respond("server.test/api/v1/kiosk/me", httpclienttest.NewSequence(
		httpclienttest.FailedConnection(),
		httpclienttest.JSON(map[string]any{"event_id": nil}),
		httpclienttest.FailedConnection(),
		httpclienttest.JSON(assigned),
		httpclienttest.FailedConnection(),
		httpclienttest.Status(http.StatusUnauthorized),
	))
	ctx := client.Context()
	cloud := services.From(ctx).Cloud
	for i, want := range []bool{true, false, false, true, true, false} {
		if got := cloud.Assigned(ctx); got != want {
			t.Errorf("check %d: assigned=%t, want %t", i, got, want)
		}
	}
	unconfigured := tests.New(t).Context()
	if services.From(unconfigured).Cloud.Assigned(unconfigured) {
		t.Error("unconfigured kiosk started")
	}
}

func TestAssignmentStreamUpdatesTheOpenBooth(t *testing.T) {
	var active atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/kiosk/me" || r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unexpected request", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if active.Load() {
			fmt.Fprint(w, `{"event_id":42}`)
		} else {
			fmt.Fprint(w, `{"event_id":null}`)
		}
	}))
	defer upstream.Close()
	options := bootstrap.Options()
	options.Env = config.NewEnv(map[string]string{
		"APP_ENV": "testing", "APP_KEY": "01234567890123456789012345678901",
		"SERVER_URL": upstream.URL, "KIOSK_TOKEN": "test-token",
		"SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync",
		"PHOTO_QUEUE_DIR": t.TempDir(),
	})
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	booth := httptest.NewServer(app)
	defer booth.Close()
	client := booth.Client()
	client.Timeout = 5 * time.Second
	res, err := client.Get(booth.URL + "/api/assignment")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	scanner := bufio.NewScanner(res.Body)
	cloud := services.From(app.Context(t.Context())).Cloud
	for i, want := range []bool{false, true, false} {
		if i > 0 {
			active.Store(want)
			cloud.AssignmentChanged()
		}
		for _, expected := range []string{"event: assignment", fmt.Sprintf("data: %t", want), ""} {
			if !scanner.Scan() || strings.TrimSpace(scanner.Text()) != expected {
				t.Fatalf("expected %q, got %q (%v)", expected, scanner.Text(), scanner.Err())
			}
		}
	}
}
