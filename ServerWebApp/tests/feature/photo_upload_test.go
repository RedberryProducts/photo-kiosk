package feature_test

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"image"
	"image/jpeg"
	"net/url"
	"strconv"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

const photoUploadPath = "/api/v1/photos"

func photoUploadFields(client *laraveltest.Client, eventID int64) url.Values {
	return url.Values{
		"event_id":        {strconv.FormatInt(eventID, 10)},
		"client_photo_id": {uuid.NewV4().String()},
		"captured_at":     {client.Now().UTC().Add(-time.Hour).Format(time.RFC3339)},
	}
}

func TestPhotoCanBeUploaded(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	file := webtest.FakeImage("photo", "photo.png", 800, 600)
	fields := photoUploadFields(client, assignment.EventID)

	response := client.Upload(photoUploadPath, fields, file)

	response.AssertOK().
		AssertJSONPath("data.client_photo_id", fields.Get("client_photo_id")).
		AssertJSONPath("data.event_id", assignment.EventID).
		AssertJSONPath("data.kiosk_id", assignment.KioskID).
		AssertJSONPath("data.captured_at", fields.Get("captured_at")).
		AssertJSONPath("data.mime_type", "image/png").
		AssertJSONPath("data.size_bytes", len(file.Content)).
		AssertJSONMissingPath("data.storage_path").
		AssertJSONMissingPath("data.share_token")

	photo := onlyPhoto(t, client)
	response.AssertJSONPath("data.id", photo.ID)
	if photo.ShareToken == "" {
		t.Error("expected a share token for the uploaded photo")
	}
}

func TestPhotoIsStoredOnDisk(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 64, 48)), nil); err != nil {
		t.Fatal(err)
	}
	file := webtest.File{Field: "photo", Name: "photo.jpg", Content: buf.Bytes()}

	client.Upload(photoUploadPath, photoUploadFields(client, assignment.EventID), file).
		AssertOK().AssertJSONPath("data.mime_type", "image/jpeg")

	photo := onlyPhoto(t, client)
	assertOnlyPhotoFile(t, client, photo.StoragePath, file.Content)
}

func TestDuplicatePhotoUploadReturnsExistingPhoto(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	fields := photoUploadFields(client, assignment.EventID)
	file := webtest.FakeImage("photo", "photo.png", 64, 48)
	client.Upload(photoUploadPath, fields, file).AssertOK()
	original := onlyPhoto(t, client)

	client.Upload(photoUploadPath, fields, file).
		AssertOK().AssertJSONPath("data.id", original.ID)

	stored := onlyPhoto(t, client)
	if stored.StoragePath != original.StoragePath || stored.ShareToken != original.ShareToken {
		t.Error("retry changed the original storage path or share token")
	}
	assertOnlyPhotoFile(t, client, original.StoragePath, file.Content)
}

func TestPhotoIsDeletedWhenDatabaseInsertFails(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	original := webtest.FakeImage("photo", "original.png", 64, 48)
	client.Upload(photoUploadPath, photoUploadFields(client, assignment.EventID), original).AssertOK()
	stored := onlyPhoto(t, client)

	// Reject the second INSERT inside this test's transaction, after the file is stored.
	file := webtest.FakeImage("photo", "new.png", 32, 32)
	_, err := db.Exec(client.Context(), fmt.Sprintf("ALTER TABLE photos ADD CONSTRAINT reject_test_photo CHECK (size_bytes <> %d)", len(file.Content)))
	if err != nil {
		t.Fatal(err)
	}
	fields := photoUploadFields(client, assignment.EventID)

	response := client.Upload(photoUploadPath, fields, file)

	response.AssertInternalServerError()
	if db.FailureOf(response.Cause) != db.CheckViolation {
		t.Fatalf("expected the database constraint error, got %v", response.Cause)
	}
	assertOnlyPhotoFile(t, client, stored.StoragePath, original.Content)
}

func newPhotoUploader(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, models.KioskAssignment) {
	t.Helper()
	client := tests.New(t, append([]laraveltest.Option{laraveltest.FakeDisk()}, with...)...)
	now := client.Now().UTC()
	token := rand.Text()
	kiosk := models.Kiosk{Name: "Test kiosk", TokenHash: models.HashKioskToken(token)}
	event := models.Event{Name: "Test event", Slug: "test-event", StartsAt: now.Add(-48 * time.Hour), EndsAt: now.Add(time.Hour)}
	if err := model.Create(client.Context(), &kiosk); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}
	assignment := models.KioskAssignment{
		KioskID: kiosk.ID, EventID: event.ID, AssignedAt: event.StartsAt, ExpiresAt: event.EndsAt,
	}
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatal(err)
	}

	return client.WithHeader("Authorization", "Bearer "+token), assignment
}

func onlyPhoto(t *testing.T, client *laraveltest.Client) models.Photo {
	t.Helper()
	photo, err := model.Query[models.Photo]().Sole(client.Context())
	if err != nil {
		t.Fatalf("expected exactly one saved photo: %v", err)
	}
	return photo
}

func assertOnlyPhotoFile(t *testing.T, client *laraveltest.Client, path string, want []byte) {
	t.Helper()
	got, err := storage.Get(client.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("stored file %q differs from the uploaded image", path)
	}
	for name, err := range storage.AllFiles(client.Context(), "") {
		if err != nil {
			t.Fatal(err)
		}
		if name != path {
			t.Errorf("unexpected extra file %q", name)
		}
	}
}
