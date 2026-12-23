package feature_test

import (
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/database/migrations"
	"app/models"
)

func TestCompletedVisitsAreNumberedPerEvent(t *testing.T) {
	client, assignment := newPhotoUploader(t)

	for want := 1; want <= 2; want++ {
		session := newSession(t, client, assignment.EventID)
		uploadSessionPhotos(t, client, session, 1, 2)
		completeSession(client, session).AssertOK().AssertJSONPath("report_number", want)
	}

	// The kiosk's next event counts from 1 again.
	next := moveKiosk(t, client, assignment)
	session := newSession(t, client, next)
	uploadSessionPhotos(t, client, session, 1, 2)
	completeSession(client, session).AssertOK().AssertJSONPath("report_number", 1)
}

// moveKiosk assigns the test kiosk to a new event that has started, and returns that event's ID.
func moveKiosk(t *testing.T, client *laraveltest.Client, assignment models.KioskAssignment) int64 {
	t.Helper()
	event := client.Create(factories.Event, func(event *models.Event) { event.StartsAt = client.Now().Add(-time.Hour) })
	if _, err := db.Exec(client.Context(), "update kiosk_assignments set event_id = ? where id = ?", event.ID, assignment.ID); err != nil {
		t.Fatal(err)
	}

	return event.ID
}

func TestARetriedCompletionKeepsItsNumber(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	session := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, session, 1, 2)
	completeSession(client, session).AssertOK().AssertJSONPath("report_number", 1)

	completeSession(client, session).AssertOK().AssertJSONPath("report_number", 1)
}

func TestAVisitAnOlderServerLeftUnnumberedGetsANumber(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	var sessions []uuid.UUID
	for range 3 {
		session := newSession(t, client, assignment.EventID)
		uploadSessionPhotos(t, client, session, 1, 2)
		completeSession(client, session).AssertOK()
		sessions = append(sessions, session)
	}
	// An older server, still running during a deploy, completed the last two without numbers.
	if _, err := db.Exec(client.Context(), "update photo_sessions set report_number = null where id in (?, ?)", sessions[1], sessions[2]); err != nil {
		t.Fatal(err)
	}

	// The kiosk retrying its completion gets one...
	completeSession(client, sessions[2]).AssertOK().AssertJSONPath("report_number", 2)
	completeSession(client, sessions[2]).AssertOK().AssertJSONPath("report_number", 2)

	// ...and the schedule numbers the rest.
	if err := actions.NumberUnnumberedVisits(client.Context()); err != nil {
		t.Fatal(err)
	}
	number, err := db.SelectOne[*int](client.Context(), "select report_number from photo_sessions where id = ?", sessions[1])
	if err != nil || number == nil || *number != 3 {
		t.Fatalf("the unnumbered visit got %v, %v, want 3", number, err)
	}
	client.Get("/gallery/test-event").AssertOK().AssertProp("total", 3)
}

func TestARetriedCompletionFillsTheSearchedRoastAnOlderServerLeftOut(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	session := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, session, 1, 2)
	completeSessionWithRoast(client, session, "You booked a meeting.").AssertOK()
	if _, err := db.Exec(client.Context(), "update photo_sessions set searched_roast = null"); err != nil {
		t.Fatal(err)
	}

	completeSessionWithRoast(client, session, "You booked a meeting.").AssertOK().AssertJSONPath("report_number", 1)

	client.AssertDatabaseHas("photo_sessions", db.Values{"id": session, "searched_roast": "booked meeting"})
}

func TestTheVisitPageShowsItsReportNumber(t *testing.T) {
	client, assignment := newPhotoUploader(t)

	client.Get(sharedTurn(t, client, assignment.EventID)).AssertOK().
		AssertInertia("Gallery").
		AssertProp("report.number", "0001")
}

func TestVisitsCompletedBeforeNumberingGetNumbersInOrder(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	visit := func(eventID int64) uuid.UUID {
		session := newSession(t, client, eventID)
		uploadSessionPhotos(t, client, session, 1, 2)
		completeSession(client, session).AssertOK()
		client.Travel(time.Minute)
		return session
	}
	var sessions []uuid.UUID
	for range 3 {
		sessions = append(sessions, visit(assignment.EventID))
	}
	unfinished := newSession(t, client, assignment.EventID)
	next := moveKiosk(t, client, assignment)
	sessions = append(sessions, visit(next), visit(next))
	// The first two of each event were completed before numbering; the third here already has #3, the first there #1.
	if _, err := db.Exec(client.Context(), "update photo_sessions set report_number = null where id in (?, ?, ?)",
		sessions[0], sessions[1], sessions[4]); err != nil {
		t.Fatal(err)
	}

	if err := migrations.NumberEarlierVisits(client.Context()); err != nil {
		t.Fatal(err)
	}

	for i, want := range []any{4, 5, 3, 1, 2, nil} {
		id := append(sessions, unfinished)[i]
		got, err := db.SelectOne[*int](client.Context(), "select report_number from photo_sessions where id = ?", id)
		if err != nil {
			t.Fatal(err)
		}
		if (want == nil) != (got == nil) || (got != nil && *got != want.(int)) {
			t.Fatalf("visit %d is numbered %v, want %v", i+1, got, want)
		}
	}
	client.Get("/gallery/test-event").AssertOK().AssertProp("total", 3)
}
