package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

const kioskToken = "test-kiosk-token"

// asKiosk returns a client that calls the API the way a kiosk does, with the shared kiosk token.
func asKiosk(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	with = append(with, laraveltest.Env(map[string]string{"KIOSK_TOKEN": kioskToken}))

	return tests.New(t, with...).WithToken(kioskToken)
}

func TestTheKioskAPINeedsTheKioskToken(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk(), laraveltest.Env(map[string]string{"KIOSK_TOKEN": kioskToken}))

	for _, path := range []string{"/api/v1/photos", "/api/v1/roasts"} {
		client.PostJSON(path, map[string]any{}).AssertUnauthorized()
		client.WithToken("wrong").PostJSON(path, map[string]any{}).AssertUnauthorized()
	}
}

func TestTheKioskAPIIsClosedWhenNoKioskTokenIsConfigured(t *testing.T) {
	client := tests.New(t)

	client.WithToken("").PostJSON("/api/v1/roasts", map[string]any{}).AssertUnauthorized()
}
