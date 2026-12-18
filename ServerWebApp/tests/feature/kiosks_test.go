package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// asKiosk returns a client that calls the API the way a registered kiosk does, with its own token.
func asKiosk(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	client := tests.New(t, with...)
	createKiosk(t, client, "Entrance", kioskToken)

	return client.WithToken(kioskToken)
}

func TestThePhotoAndRoastAPINeedsARegisteredKiosk(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	createKiosk(t, client, "Entrance", kioskToken)

	for _, path := range []string{"/api/v1/photos", "/api/v1/roasts"} {
		client.PostJSON(path, map[string]any{}).AssertUnauthorized()
		client.WithToken("someone-elses-guess").PostJSON(path, map[string]any{}).AssertUnauthorized()
	}
}
