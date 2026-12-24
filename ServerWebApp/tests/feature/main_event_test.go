package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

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

func TestFailingToCreateAMainEventKeepsTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)
	main := client.Create(factories.Event, func(e *models.Event) { e.IsMain = true })
	input := mainEventInput(models.Event{
		Name: "New party", StartsAt: client.Now(), EndsAt: client.Now().Add(time.Hour),
	}, true)
	input["kiosk_ids"] = []int64{999_999} // no such kiosk

	panel.PostJSON("/admin/events", input).AssertUnprocessable().AssertInvalid("kiosk_ids")

	client.AssertDatabaseMissing("events", db.Values{"name": "New party"})
	client.AssertDatabaseHas("events", db.Values{"id": main.ID, "is_main": true})
	client.Get("/").AssertRedirect("/gallery/" + main.Slug)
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

func TestTwoAdminsChoosingAMainEventAtOnceBothSucceed(t *testing.T) {
	client := tests.NewCommitting(t)
	ctx := context.WithoutCancel(client.Context())
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	first := client.Create(factories.Event)
	second := client.Create(factories.Event)
	t.Cleanup(func() {
		if _, err := db.Exec(ctx, "delete from events where id in (?, ?)", first.ID, second.ID); err != nil {
			t.Error(err)
		}
		if _, err := db.Exec(ctx, "delete from users where id = ?", admin.ID); err != nil {
			t.Error(err)
		}
	})
	panel := inertiaAdmin(t, client.ActingAs(&admin))

	// Holding both events keeps either save from finishing until both are under way.
	hold, err := db.From(ctx).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var saving sync.WaitGroup
	defer func() {
		// Even a failed test lets both saves finish before the cleanup deletes their events.
		_ = hold.Rollback(ctx)
		saving.Wait()
	}()
	if _, err := hold.Exec(ctx, "select id from events where id in (?, ?) for update", first.ID, second.ID); err != nil {
		t.Fatal(err)
	}

	saves := make(chan *webtest.Response, 2)
	for _, event := range []models.Event{first, second} {
		saving.Go(func() {
			saves <- panel.PutJSON(fmt.Sprintf("/admin/events/%d", event.ID), mainEventInput(event, true))
		})
	}
	waitForBlockedQueries(t, ctx, 2)
	if err := hold.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	saving.Wait()
	close(saves)
	for save := range saves {
		if save.Status != http.StatusOK {
			t.Errorf("a save answered %d: %v", save.Status, save.Cause)
		}
	}
	mains, err := models.Events().WhereEq("is_main", true).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if mains != 1 {
		t.Errorf("%d events are main, want 1", mains)
	}
}

// waitForBlockedQueries returns once n of the test database's queries are waiting for a lock.
func waitForBlockedQueries(t *testing.T, ctx context.Context, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		blocked, err := db.SelectOne[int](ctx, `
			select count(*) from pg_stat_activity
			where datname = current_database() and wait_event_type = 'Lock'
		`)
		if err != nil {
			t.Fatal(err)
		}
		if blocked >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d queries are waiting for a lock, want %d", blocked, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func mainEventInput(event models.Event, isMain bool) map[string]any {
	return map[string]any{
		"name": event.Name, "starts_at": event.StartsAt, "ends_at": event.EndsAt, "is_main": isMain,
	}
}
