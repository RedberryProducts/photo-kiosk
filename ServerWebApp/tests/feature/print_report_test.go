package feature_test

import (
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/models"
)

func printPath(sessionID uuid.UUID) string {
	return photoSessionsPath + "/" + sessionID.String() + "/print"
}

// completedSession finishes one booth visit on the kiosk the client authenticates as.
func completedSession(t *testing.T, client *laraveltest.Client, assignment models.KioskAssignment) uuid.UUID {
	t.Helper()
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	completeSession(client, sessionID).AssertOK()

	return sessionID
}

// setPaper gives the kiosk a print limit, warning point, SMS number and printed count.
func setPaper(t *testing.T, client *laraveltest.Client, kioskID int64, limit any, warnAt int, phones []string, printed int) {
	t.Helper()
	if _, err := db.Exec(client.Context(),
		"update kiosks set print_limit = ?, print_warn_at = ?, sms_phones = ?, printed_count = ? where id = ?",
		limit, warnAt, db.NewJSON(append([]string{}, phones...)), printed, kioskID); err != nil {
		t.Fatal(err)
	}
}

func printedCount(t *testing.T, client *laraveltest.Client, kioskID int64) int {
	t.Helper()
	kiosk, err := model.Find[models.Kiosk](client.Context(), kioskID)
	if err != nil {
		t.Fatal(err)
	}

	return kiosk.PrintedCount
}

func TestAPrintIsCounted(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := completedSession(t, client, assignment)

	client.PostJSON(printPath(sessionID), nil).AssertNoContent()

	if got := printedCount(t, client, assignment.KioskID); got != 1 {
		t.Errorf("printed_count = %d, want 1", got)
	}
	session, err := model.Find[models.PhotoSession](client.Context(), sessionID)
	if err != nil || session.PrintedAt == nil {
		t.Errorf("the session was not marked printed (err %v)", err)
	}
}

func TestAPrintReportedTwiceCountsOnce(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := completedSession(t, client, assignment)

	client.PostJSON(printPath(sessionID), nil).AssertNoContent()
	client.PostJSON(printPath(sessionID), nil).AssertNoContent()

	if got := printedCount(t, client, assignment.KioskID); got != 1 {
		t.Errorf("printed_count = %d after a repeated report, want 1", got)
	}
}

func TestAnotherKiosksSessionCannotBePrinted(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := completedSession(t, client, assignment)
	other := newSecondKiosk(t, client, assignment.EventID)

	other.PostJSON(printPath(sessionID), nil).AssertForbidden()

	if got := printedCount(t, client, assignment.KioskID); got != 0 {
		t.Errorf("printed_count = %d, want 0", got)
	}
}

func TestAnUnfinishedSessionCannotBePrinted(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)

	client.PostJSON(printPath(sessionID), nil).AssertConflict()

	if got := printedCount(t, client, assignment.KioskID); got != 0 {
		t.Errorf("printed_count = %d, want 0", got)
	}
}

func TestAnUnknownSessionCannotBePrinted(t *testing.T) {
	client, _ := newPhotoUploader(t)

	client.PostJSON(printPath(uuid.NewV4()), nil).AssertNotFound()
}

func TestPrintReportsNeedAKioskToken(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := completedSession(t, client, assignment)

	client.NewBrowser().PostJSON(printPath(sessionID), nil).AssertUnauthorized()
}

func TestThePrintAtTheWarningPointQueuesTheSMS(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	queue := queuetest.New(client)
	setPaper(t, client, assignment.KioskID, 500, 20, []string{"+995555123456"}, 479)
	sessionID := completedSession(t, client, assignment)

	client.PostJSON(printPath(sessionID), nil).AssertNoContent()

	queue.AssertPushed[jobs.LowPaperSMS](func(job queuetest.Job[jobs.LowPaperSMS]) bool {
		return job.Job.KioskID == assignment.KioskID && job.Job.Phone == "+995555123456" &&
			job.Job.WarnedAt.Equal(*reloadKiosk(t, client, assignment.KioskID).LowPaperNotifiedAt)
	})
	kiosk, _ := model.Find[models.Kiosk](client.Context(), assignment.KioskID)
	if kiosk.LowPaperNotifiedAt == nil {
		t.Error("low_paper_notified_at was not set")
	}
}

func TestOnlyTheFirstPrintPastTheWarningPointQueuesTheSMS(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	queue := queuetest.New(client)
	setPaper(t, client, assignment.KioskID, 500, 20, []string{"+995555123456"}, 479)
	first, second := completedSession(t, client, assignment), completedSession(t, client, assignment)

	client.PostJSON(printPath(first), nil).AssertNoContent()
	client.PostJSON(printPath(second), nil).AssertNoContent()

	queue.AssertPushedTimes[jobs.LowPaperSMS](1)
	if got := printedCount(t, client, assignment.KioskID); got != 481 {
		t.Errorf("printed_count = %d, want 481", got)
	}
}

func TestNoSMSBeforeTheWarningPoint(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	queue := queuetest.New(client)
	setPaper(t, client, assignment.KioskID, 500, 20, []string{"+995555123456"}, 100)
	sessionID := completedSession(t, client, assignment)

	client.PostJSON(printPath(sessionID), nil).AssertNoContent()

	queue.AssertNothingPushed()
}

func TestNoSMSWithoutANumberOrALimit(t *testing.T) {
	for name, paper := range map[string]struct {
		limit  any
		phones []string
	}{
		"no number": {500, nil},
		"no limit":  {nil, []string{"+995555123456"}},
	} {
		t.Run(name, func(t *testing.T) {
			client, assignment := newPhotoUploader(t)
			queue := queuetest.New(client)
			setPaper(t, client, assignment.KioskID, paper.limit, 20, paper.phones, 490)
			sessionID := completedSession(t, client, assignment)

			client.PostJSON(printPath(sessionID), nil).AssertNoContent()

			queue.AssertNothingPushed()
			if got := printedCount(t, client, assignment.KioskID); got != 491 {
				t.Errorf("printed_count = %d, want 491", got)
			}
		})
	}
}

func TestLoweringTheLimitWarnsOnTheNextPrint(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	queue := queuetest.New(client)
	setPaper(t, client, assignment.KioskID, 1000, 20, []string{"+995555123456"}, 100)
	sessionID := completedSession(t, client, assignment)
	setPaper(t, client, assignment.KioskID, 110, 20, []string{"+995555123456"}, 100)

	client.PostJSON(printPath(sessionID), nil).AssertNoContent()

	queue.AssertPushedTimes[jobs.LowPaperSMS](1)
}

func TestThePrintAtTheWarningPointQueuesOneSMSPerNumber(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	queue := queuetest.New(client)
	setPaper(t, client, assignment.KioskID, 500, 20, []string{"+995555123456", "+995555000111"}, 479)
	sessionID := completedSession(t, client, assignment)

	client.PostJSON(printPath(sessionID), nil).AssertNoContent()

	queue.AssertPushedTimes[jobs.LowPaperSMS](2)
	for _, phone := range []string{"+995555123456", "+995555000111"} {
		queue.AssertPushed[jobs.LowPaperSMS](func(job queuetest.Job[jobs.LowPaperSMS]) bool { return job.Job.Phone == phone })
	}
}
