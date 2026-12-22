package feature_test

import (
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"

	"app/actions"
)

func TestCompletedVisitsAreNumberedPerEvent(t *testing.T) {
	client, assignment := newPhotoUploader(t)

	for want := 1; want <= 2; want++ {
		session := newSession(t, client, assignment.EventID)
		uploadSessionPhotos(t, client, session, 1, 2)
		completeSession(client, session).AssertOK().AssertJSONPath("report_number", want)
	}
}

func TestARetriedCompletionKeepsItsNumber(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	session := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, session, 1, 2)
	completeSession(client, session).AssertOK().AssertJSONPath("report_number", 1)

	completeSession(client, session).AssertOK().AssertJSONPath("report_number", 1)
}

func TestTheVisitPageShowsItsReportNumber(t *testing.T) {
	client, assignment := newPhotoUploader(t)

	client.Get(sharedTurn(t, client, assignment.EventID)).AssertOK().
		AssertInertia("Gallery").
		AssertProp("report.number", "0001")
}

func TestVisitsCompletedBeforeNumberingGetNumbersInOrder(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	var sessions []uuid.UUID
	for range 3 {
		session := newSession(t, client, assignment.EventID)
		uploadSessionPhotos(t, client, session, 1, 2)
		completeSession(client, session).AssertOK()
		sessions = append(sessions, session)
		client.Travel(time.Minute)
	}
	// The first two were completed before numbering; the third already has #3.
	if _, err := db.Exec(client.Context(), "update photo_sessions set report_number = null where id in (?, ?)", sessions[0], sessions[1]); err != nil {
		t.Fatal(err)
	}
	unfinished := newSession(t, client, assignment.EventID)

	if err := actions.NumberEarlierVisits(client.Context()); err != nil {
		t.Fatal(err)
	}

	for i, want := range []any{4, 5, 3, nil} {
		id := append(sessions, unfinished)[i]
		got, err := db.SelectOne[*int](client.Context(), "select report_number from photo_sessions where id = ?", id)
		if err != nil {
			t.Fatal(err)
		}
		if (want == nil) != (got == nil) || (got != nil && *got != want.(int)) {
			t.Fatalf("visit %d is numbered %v, want %v", i+1, got, want)
		}
	}
	_, gallery := galleryOf(t, client)
	client.Get(gallery).AssertOK().AssertProp("total", 3)
}
