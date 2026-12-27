package feature_test

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPhotoRowRequiresSessionAndPositionTogether(t *testing.T) {
	for _, position := range []any{nil, 3} {
		// A failed statement aborts the test's transaction, so each case needs its own client.
		t.Run(fmt.Sprint(position), func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			sessionID := uuid.NewV4()
			if _, err := db.Exec(ctx, `
				with kiosk as (insert into kiosks (name, token_hash) values ('Slot kiosk', 'slot-hash') returning id),
				event as (insert into events (name, slug, starts_at, ends_at) values ('Slot event', 'slot-event', now(), now()) returning id)
				insert into photo_sessions (id, kiosk_id, event_id, status) select ?, kiosk.id, event.id, 'in_progress' from kiosk, event
			`, sessionID); err != nil {
				t.Fatal(err)
			}

			_, err := db.Exec(ctx, `
				insert into photos (event_id, kiosk_id, photo_session_id, position, storage_path, share_token, mime_type, size_bytes, captured_at)
				select event_id, kiosk_id, id, ?, 'photos/x.png', 'slot-token', 'image/png', 1, now() from photo_sessions where id = ?
			`, position, sessionID)
			if db.FailureOf(err) != db.CheckViolation {
				t.Errorf("expected a check violation, got %v", err)
			}
		})
	}
}

const photoSessionsPath = "/api/v1/photo-sessions"

func startSession(client *laraveltest.Client, sessionID uuid.UUID, eventID int64) *webtest.Response {
	return client.PostJSON(photoSessionsPath, map[string]any{"session_id": sessionID, "event_id": eventID})
}

func TestPhotoSessionCanBeStarted(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := uuid.NewV4()

	startSession(client, sessionID, assignment.EventID).AssertCreated().
		AssertJSONPath("session_id", sessionID.String()).
		AssertJSONPath("status", models.PhotoSessionInProgress)

	client.AssertDatabaseCount("photo_sessions", 1)
	client.AssertDatabaseHas("photo_sessions", db.Values{
		"id": sessionID, "kiosk_id": assignment.KioskID, "event_id": assignment.EventID, "share_token": nil,
	})
}

func TestStartingSameSessionTwiceReturnsIt(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := uuid.NewV4()
	startSession(client, sessionID, assignment.EventID).AssertCreated()

	startSession(client, sessionID, assignment.EventID).AssertOK().
		AssertJSONPath("session_id", sessionID.String()).
		AssertJSONPath("status", models.PhotoSessionInProgress)

	client.AssertDatabaseCount("photo_sessions", 1)
}

func TestSessionIDCannotMoveToAnotherEvent(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	other := client.Create(factories.Event)
	sessionID := uuid.NewV4()
	if err := model.Create(client.Context(), &models.PhotoSession{
		ID: sessionID, KioskID: assignment.KioskID, EventID: other.ID, Status: models.PhotoSessionInProgress,
	}); err != nil {
		t.Fatal(err)
	}

	startSession(client, sessionID, assignment.EventID).AssertConflict()
}

func TestKioskCannotStartAnotherKiosksSession(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := uuid.NewV4()
	startSession(client, sessionID, assignment.EventID).AssertCreated()
	other := newSecondKiosk(t, client, assignment.EventID)

	startSession(other, sessionID, assignment.EventID).AssertForbidden()
}

func TestPhotoSessionRequiresActiveAssignment(t *testing.T) {
	client, assignment := newPhotoUploader(t)

	startSession(client, uuid.NewV4(), assignment.EventID+1).AssertForbidden()

	client.AssertDatabaseEmpty("photo_sessions")
}

func TestPhotoSessionValidation(t *testing.T) {
	client, _ := newPhotoUploader(t)

	client.PostJSON(photoSessionsPath, map[string]any{}).
		AssertUnprocessable().AssertInvalid("session_id", "event_id")
	client.PostJSON(photoSessionsPath, map[string]any{"session_id": uuid.UUID{}, "event_id": 0}).
		AssertUnprocessable().AssertInvalid("session_id", "event_id")
}

func TestPhotoSessionRequiresKioskToken(t *testing.T) {
	client, assignment := newPhotoUploader(t)

	startSession(client.NewBrowser(), uuid.NewV4(), assignment.EventID).AssertUnauthorized()
}

// newSecondKiosk registers another kiosk on the same event and returns a client that uses its token.
func newSecondKiosk(t *testing.T, client *laraveltest.Client, eventID int64) *laraveltest.Client {
	t.Helper()
	token := rand.Text()
	kiosk := models.Kiosk{Name: "Second kiosk", TokenHash: models.HashKioskToken(token)}
	if err := model.Create(client.Context(), &kiosk); err != nil {
		t.Fatal(err)
	}
	event, err := model.Find[models.Event](client.Context(), eventID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.KioskAssignment{
		KioskID: kiosk.ID, EventID: eventID, AssignedAt: event.StartsAt, ExpiresAt: event.EndsAt,
	}); err != nil {
		t.Fatal(err)
	}
	return client.NewBrowser().WithHeader("Authorization", "Bearer "+token)
}

func sessionPhotoFields(client *laraveltest.Client, sessionID uuid.UUID, position int) url.Values {
	return url.Values{
		"photo_session_id": {sessionID.String()},
		"position":         {strconv.Itoa(position)},
		"captured_at":      {client.Now().UTC().Add(-time.Minute).Format(time.RFC3339)},
	}
}

func uploadSessionPhoto(client *laraveltest.Client, sessionID uuid.UUID, position int, file webtest.File) *webtest.Response {
	return client.Upload(photoUploadPath, sessionPhotoFields(client, sessionID, position), file)
}

func newSession(t *testing.T, client *laraveltest.Client, eventID int64) uuid.UUID {
	t.Helper()
	sessionID := uuid.NewV4()
	startSession(client, sessionID, eventID).AssertCreated()
	return sessionID
}

func TestSessionPhotosFillBothPositions(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)

	for position := 1; position <= 2; position++ {
		uploadSessionPhoto(client, sessionID, position, webtest.FakeImage("photo", "photo.png", 32, 32)).AssertOK().
			AssertJSONPath("data.photo_session_id", sessionID.String()).
			AssertJSONPath("data.position", position).
			AssertJSONPath("data.client_photo_id", nil)
	}

	client.AssertDatabaseCount("photos", 2)
	for position := 1; position <= 2; position++ {
		client.AssertDatabaseHas("photos", db.Values{
			"photo_session_id": sessionID, "position": position, "client_photo_id": nil,
			"event_id": assignment.EventID, "kiosk_id": assignment.KioskID,
		})
	}
}

func TestRetriedSessionPhotoKeepsOriginalImage(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	original := webtest.FakeImage("photo", "original.png", 64, 48)
	uploadSessionPhoto(client, sessionID, 1, original).AssertOK()
	stored := onlyPhoto(t, client)

	uploadSessionPhoto(client, sessionID, 1, webtest.FakeImage("photo", "retry.png", 32, 32)).
		AssertOK().AssertJSONPath("data.id", stored.ID)

	assertOnlyPhotoFile(t, client, stored.StoragePath, original.Content)
}

func TestKioskCannotUploadToAnotherKiosksSession(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	other := newSecondKiosk(t, client, assignment.EventID)

	uploadSessionPhoto(other, sessionID, 1, webtest.FakeImage("photo", "photo.png", 32, 32)).AssertForbidden()

	client.AssertDatabaseEmpty("photos")
}

func TestSessionPhotoRejectsUnknownSession(t *testing.T) {
	client, _ := newPhotoUploader(t)

	uploadSessionPhoto(client, uuid.NewV4(), 1, webtest.FakeImage("photo", "photo.png", 32, 32)).AssertNotFound()
}

func TestSessionPhotoValidatesPosition(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	file := webtest.FakeImage("photo", "photo.png", 32, 32)

	for _, position := range []string{"0", "3", ""} {
		fields := sessionPhotoFields(client, sessionID, 1)
		fields.Set("position", position)
		client.Upload(photoUploadPath, fields, file).AssertUnprocessable().AssertInvalid("position")
	}
	client.AssertDatabaseEmpty("photos")
}

func TestSessionPhotoRetryWorksAfterAssignmentEnds(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	file := webtest.FakeImage("photo", "photo.png", 32, 32)
	uploadSessionPhoto(client, sessionID, 1, file).AssertOK()
	stored := onlyPhoto(t, client)

	client.TravelTo(assignment.ExpiresAt.Add(time.Minute))

	uploadSessionPhoto(client, sessionID, 1, file).AssertOK().AssertJSONPath("data.id", stored.ID)
	uploadSessionPhoto(client, sessionID, 2, file).AssertForbidden()
	client.AssertDatabaseCount("photos", 1)
}

func TestStandalonePhotoStillRequiresClientPhotoID(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	fields := photoUploadFields(client, assignment.EventID)
	fields.Del("client_photo_id")

	client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 32, 32)).
		AssertUnprocessable().AssertInvalid("client_photo_id")
}

func TestSessionPhotoReplayedInsertKeepsCommittedFile(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	id := newSession(t, client, assignment.EventID)
	original := webtest.FakeImage("photo", "original.png", 64, 48)
	uploadSessionPhoto(client, id, 1, original).AssertOK()
	stored := onlyPhoto(t, client)
	replayed, err := actions.SaveSessionPhoto(client.Context(), stored)
	if err != nil || replayed.ID != stored.ID {
		t.Fatalf("replayed insert returned photo %d: %v", replayed.ID, err)
	}
	client.AssertDatabaseCount("photos", 1)
	assertOnlyPhotoFile(t, client, stored.StoragePath, original.Content)
}

func TestSessionPhotoLosingInsertRaceDeletesItsFile(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	original := webtest.FakeImage("photo", "original.png", 64, 48)
	uploadSessionPhoto(client, sessionID, 1, original).AssertOK()
	stored := onlyPhoto(t, client)

	// The losing request has already written its file when its insert finds the slot taken.
	loser := stored
	loser.ID = 0
	loser.StoragePath = "photos/loser.png"
	loser.ShareToken = rand.Text()
	if err := storage.Put(client.Context(), loser.StoragePath, []byte("loser")); err != nil {
		t.Fatal(err)
	}

	photo, err := actions.SaveSessionPhoto(client.Context(), loser)
	if err != nil {
		t.Fatal(err)
	}
	if photo.ID != stored.ID {
		t.Errorf("expected the existing photo %d, got %d", stored.ID, photo.ID)
	}
	client.AssertDatabaseCount("photos", 1)
	assertOnlyPhotoFile(t, client, stored.StoragePath, original.Content)
}

func completeSession(client *laraveltest.Client, sessionID uuid.UUID) *webtest.Response {
	return client.PostJSON(photoSessionsPath+"/"+sessionID.String()+"/complete", nil)
}

func completeSessionWithRoast(client *laraveltest.Client, sessionID uuid.UUID, roast string) *webtest.Response {
	return client.PostJSON(photoSessionsPath+"/"+sessionID.String()+"/complete", map[string]string{"roast": roast})
}

func uploadSessionPhotos(t *testing.T, client *laraveltest.Client, sessionID uuid.UUID, positions ...int) {
	t.Helper()
	for _, position := range positions {
		uploadSessionPhoto(client, sessionID, position, webtest.FakeImage("photo", "photo.png", 32, 32)).AssertOK()
	}
}

func TestCompletingSessionWithMissingSlotConflicts(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1)

	completeSession(client, sessionID).AssertConflict()

	client.AssertDatabaseHas("photo_sessions", db.Values{
		"id": sessionID, "status": models.PhotoSessionInProgress, "share_token": nil, "completed_at": nil,
	})
}

func TestAVisitNotFinishedWithinADayCantBeFinished(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	full := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, full, 1, 2)
	half := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, half, 1)
	if _, err := db.Exec(client.Context(), "update photo_sessions set created_at = ?", client.Now().UTC().Add(-25*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Its faces are gone by now, so it never gets a gallery that would show none.
	completeSession(client, full).AssertStatus(http.StatusGone)
	uploadSessionPhoto(client, half, 2, webtest.FakeImage("photo", "photo.png", 32, 32)).AssertStatus(http.StatusGone)
	// A retried upload of a photo it already has still answers with it.
	uploadSessionPhoto(client, half, 1, webtest.FakeImage("photo", "photo.png", 32, 32)).AssertOK()
	client.AssertDatabaseHas("photo_sessions", db.Values{"id": full, "status": models.PhotoSessionInProgress})
}

func TestCompletingSessionReturnsBothGalleryURLs(t *testing.T) {
	client, assignment := newPhotoUploader(t, laraveltest.Env(map[string]string{"APP_URL": "https://photos.test"}))
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	event, err := model.Find[models.Event](client.Context(), assignment.EventID)
	if err != nil {
		t.Fatal(err)
	}

	response := completeSession(client, sessionID).AssertOK().
		AssertJSONPath("session_id", sessionID.String()).
		AssertJSONPath("status", models.PhotoSessionCompleted).
		AssertJSONPath("event_gallery_url", "https://photos.test/gallery/"+event.Slug)

	session, err := model.Find[models.PhotoSession](client.Context(), sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.ShareToken == nil || session.CompletedAt == nil || session.GalleryExpiresAt == nil {
		t.Fatal("expected the completed session to have a share token, completion time and gallery expiry")
	}
	response.AssertJSONPath("session_gallery_url", "https://photos.test/s/"+*session.ShareToken)
}

func TestRetryingCompletionKeepsTokenAndExpiry(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	client.FreezeSecond()
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	first := completeSession(client, sessionID).AssertOK()
	completed, err := model.Find[models.PhotoSession](client.Context(), sessionID)
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(time.Hour)
	second := completeSession(client, sessionID).AssertOK()

	if first.Body != second.Body {
		t.Errorf("retry changed the response:\n%s\n%s", first.Body, second.Body)
	}
	retried, err := model.Find[models.PhotoSession](client.Context(), sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if *retried.ShareToken != *completed.ShareToken ||
		!retried.GalleryExpiresAt.Equal(*completed.GalleryExpiresAt) ||
		!retried.CompletedAt.Equal(*completed.CompletedAt) {
		t.Error("retry changed the share token, gallery expiry or completion time")
	}
	if want := completed.CompletedAt.Add(30 * 24 * time.Hour); !completed.GalleryExpiresAt.Equal(want) {
		t.Errorf("expected the gallery to expire at %v, got %v", want, *completed.GalleryExpiresAt)
	}
}

func TestCompletionStoresTheRoastShownOnScreen(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	roast := "YOU PROMISED TO CALL\nTHE PHONE DISAGREES\nSO DOES THE HAMMER"

	completeSessionWithRoast(client, sessionID, roast).AssertOK()

	client.AssertDatabaseHas("photo_sessions", db.Values{"id": sessionID, "roast": roast})
}

func TestRetriedCompletionKeepsTheFirstRoast(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	completeSessionWithRoast(client, sessionID, "first roast").AssertOK()

	completeSessionWithRoast(client, sessionID, "second roast").AssertOK()

	client.AssertDatabaseHas("photo_sessions", db.Values{"id": sessionID, "roast": "first roast"})
}

func TestCompletionWithoutRoastStoresNone(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)

	completeSession(client, sessionID).AssertOK()

	client.AssertDatabaseHas("photo_sessions", db.Values{"id": sessionID, "roast": nil})
}

func TestCompletionRejectsOverlongRoast(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)

	completeSessionWithRoast(client, sessionID, strings.Repeat("x", 501)).
		AssertUnprocessable().AssertInvalid("roast")

	client.AssertDatabaseHas("photo_sessions", db.Values{"id": sessionID, "status": models.PhotoSessionInProgress})
}

func TestKioskCannotCompleteAnotherKiosksSession(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	other := newSecondKiosk(t, client, assignment.EventID)

	completeSession(other, sessionID).AssertForbidden()

	client.AssertDatabaseHas("photo_sessions", db.Values{"id": sessionID, "status": models.PhotoSessionInProgress})
}

func TestCompletingUnknownSessionIsNotFound(t *testing.T) {
	client, _ := newPhotoUploader(t)

	completeSession(client, uuid.NewV4()).AssertNotFound()
}

func TestOfflinePhotoSessionUsesActiveEventEvenWhenCapturedBeforeAssignment(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	id := uuid.NewV4()
	captured := assignment.AssignedAt.Add(-time.Minute).UTC().Truncate(time.Second)
	form := map[string]any{"session_id": id, "captured_at": captured}
	client.PostJSON("/api/v1/offline-photo-sessions", form).AssertCreated()
	client.PostJSON("/api/v1/offline-photo-sessions", form).AssertOK()
	path := "/s/k-" + id.String()
	client.Get(path).AssertOK().AssertInertia("GalleryUploading")
	for _, pos := range []int{1, 1, 2} {
		fields := sessionPhotoFields(client, id, pos)
		fields.Set("captured_at", captured.Format(time.RFC3339Nano))
		client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 32, 32)).AssertOK()
	}
	completeSession(client, id).AssertOK()
	client.WithHeader("Accept", "application/json").Get(path).AssertOK().AssertJSONPath("session_id", id.String())
	client.AssertDatabaseCount("photos", 2)
	client.AssertDatabaseHas("photos", db.Values{"photo_session_id": id, "event_id": assignment.EventID, "captured_at": captured})
	client.AssertDatabaseHas("photo_sessions", db.Values{"id": id, "event_id": assignment.EventID, "share_token": "k-" + id.String(), "status": "completed"})
}

func TestOfflinePhotoSessionRequiresActiveAssignmentForNewUploads(t *testing.T) {
	for _, reason := range []string{"event ended", "detached", "assignment expired"} {
		t.Run(reason, func(t *testing.T) {
			client, assignment := newPhotoUploader(t)
			captured := client.Now().Add(-time.Minute)
			start := func(id uuid.UUID) *webtest.Response {
				return client.PostJSON("/api/v1/offline-photo-sessions", map[string]any{"session_id": id, "captured_at": captured})
			}
			id := uuid.NewV4()
			start(id).AssertCreated()
			upload := func(slot int) *webtest.Response {
				fields := sessionPhotoFields(client, id, slot)
				fields.Set("captured_at", captured.Format(time.RFC3339Nano))
				return client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 32, 32))
			}
			upload(1).AssertOK()
			var err error
			switch reason {
			case "event ended":
				_, err = db.Exec(client.Context(), "update events set ends_at = ? where id = ?", client.Now(), assignment.EventID)
			case "detached":
				_, err = db.Exec(client.Context(), "update kiosk_assignments set detached_at = ? where kiosk_id = ?", client.Now(), assignment.KioskID)
			case "assignment expired":
				_, err = db.Exec(client.Context(), "update kiosk_assignments set expires_at = ? where kiosk_id = ?", client.Now(), assignment.KioskID)
			}
			if err != nil {
				t.Fatal(err)
			}
			start(uuid.NewV4()).AssertForbidden()
			upload(2).AssertForbidden()
			upload(1).AssertOK()
			client.AssertDatabaseCount("photos", 1)
			client.AssertDatabaseCount("photo_sessions", 1)
		})
	}
}
