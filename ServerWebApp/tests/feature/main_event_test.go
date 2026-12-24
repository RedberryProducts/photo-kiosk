package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHomePageOpensTheMainEventsGallery(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Event)
	main := client.Create(factories.Event, func(e *models.Event) {
		e.IsMain = true
		e.StartsAt = client.Now().Add(-48 * time.Hour)
		e.EndsAt = client.Now().Add(-24 * time.Hour)
	})

	client.Get("/").AssertRedirect("/gallery/" + main.Slug)
}

func TestSavingAnEventAsMainReplacesTheMainEvent(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)
	first := client.Create(factories.Event, func(e *models.Event) { e.IsMain = true })
	second := client.Create(factories.Event)

	panel.PutJSON(fmt.Sprintf("/admin/events/%d", second.ID), mainEventInput(second, true)).
		AssertProp("event.is_main", true)
	client.AssertDatabaseHas("events", db.Values{"id": first.ID, "is_main": false})
	client.AssertDatabaseHas("events", db.Values{"id": second.ID, "is_main": true})

	// Saving the main event again keeps it main.
	panel.PutJSON(fmt.Sprintf("/admin/events/%d", second.ID), mainEventInput(second, true)).
		AssertProp("event.is_main", true)

	panel.PostJSON("/admin/events", mainEventInput(models.Event{
		Name: "New party", StartsAt: client.Now(), EndsAt: client.Now().Add(time.Hour),
	}, true)).AssertProp("event.is_main", true)
	client.AssertDatabaseHas("events", db.Values{"id": second.ID, "is_main": false})
	client.Get("/").AssertRedirect("/gallery/new-party")
}

func TestSavingAnotherEventKeepsTheMainEvent(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)
	main := client.Create(factories.Event, func(e *models.Event) { e.IsMain = true })
	other := client.Create(factories.Event)

	panel.PutJSON(fmt.Sprintf("/admin/events/%d", other.ID), mainEventInput(other, false)).
		AssertProp("event.is_main", false)

	client.Get("/").AssertRedirect("/gallery/" + main.Slug)
}

func TestHomePageListsEventsOnceNoneIsMain(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)
	event := client.Create(factories.Event, func(e *models.Event) { e.IsMain = true })
	eventURL := fmt.Sprintf("/admin/events/%d", event.ID)

	panel.PutJSON(eventURL, mainEventInput(event, false)).AssertProp("event.is_main", false)

	client.Get("/").AssertOK().AssertInertia("Events/Index").AssertProp("events.0.id", event.ID)
}

func TestDeletingTheMainEventClearsIt(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)
	event := client.Create(factories.Event, func(e *models.Event) { e.IsMain = true })

	panel.Delete(fmt.Sprintf("/admin/events/%d", event.ID)).AssertRedirect("/admin/events")

	client.AssertDatabaseHas("events", db.Values{"id": event.ID, "is_main": false})
	client.Get("/").AssertOK().AssertInertia("Events/Index")
}

// The form leaves is_main out unless the admin changed it, so a form opened before another admin chose a main event
// doesn't undo that choice.
func TestSavingAnEventWithoutTheMainFlagKeepsIt(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)
	main := client.Create(factories.Event, func(e *models.Event) { e.IsMain = true })
	other := client.Create(factories.Event)

	for _, event := range []models.Event{main, other} {
		input := mainEventInput(event, false)
		delete(input, "is_main")
		input["name"] = "Renamed party"
		panel.PutJSON(fmt.Sprintf("/admin/events/%d", event.ID), input).
			AssertProp("event.name", "Renamed party").
			AssertProp("event.is_main", event.IsMain)
	}

	client.Get("/").AssertRedirect("/gallery/" + main.Slug)
}

func mainEventInput(event models.Event, isMain bool) map[string]any {
	return map[string]any{
		"name": event.Name, "starts_at": event.StartsAt, "ends_at": event.EndsAt, "is_main": isMain,
	}
}
