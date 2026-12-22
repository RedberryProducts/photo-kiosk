package feature_test

import (
	"testing"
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
