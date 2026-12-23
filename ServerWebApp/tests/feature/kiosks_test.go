package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// asKiosk returns a client that calls the API the way a registered kiosk does, with its own token.
func asKiosk(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	client := tests.New(t, with...)
	createKiosk(t, client, "Entrance", kioskToken)

	return client.WithToken(kioskToken)
}

// kioskAtEvent is asKiosk for a kiosk assigned to an event that is on now; it returns the event too.
func kioskAtEvent(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, models.Event) {
	t.Helper()
	client := tests.New(t, with...)
	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	now := client.Now().UTC()
	// Faces are only looked for while the event's face search is on.
	event := models.Event{Name: "Party", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(4 * time.Hour), FaceSearch: true}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}
	assignment := models.KioskAssignment{KioskID: kiosk.ID, EventID: event.ID, AssignedAt: event.StartsAt, ExpiresAt: event.EndsAt}
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatal(err)
	}

	return client.WithToken(kioskToken), event
}

func TestThePhotoAndRoastAPINeedsARegisteredKiosk(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	createKiosk(t, client, "Entrance", kioskToken)

	for _, path := range []string{"/api/v1/photos", "/api/v1/roasts"} {
		client.PostJSON(path, map[string]any{}).AssertUnauthorized()
		client.WithToken("someone-elses-guess").PostJSON(path, map[string]any{}).AssertUnauthorized()
	}
}
