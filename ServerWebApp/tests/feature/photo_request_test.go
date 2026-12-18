package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/storage"
	"go.laravel.com/webtest"
)

func TestPhotoUploadRejectsRequestsOverItsMultipartLimits(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	fields := photoUploadFields(client, assignment.EventID)
	photo := webtest.FakeImage("photo", "photo.png", 64, 48)
	extra := webtest.FakeImage("extra", "extra.png", 64, 48)

	client.Upload(photoUploadPath, fields, photo, extra).AssertStatus(http.StatusRequestEntityTooLarge)
	client.Upload(photoUploadPath, fields, webtest.FakeFile("photo", "oversized.png", 11*1024)).
		AssertStatus(http.StatusRequestEntityTooLarge)
	client.AssertDatabaseEmpty("photos")
}

func TestOfflinePhotoKeepsOriginalCaptureTime(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	client.FreezeSecond()
	capturedAt := client.Now().Add(-24 * time.Hour)
	fields := photoUploadFields(client, assignment.EventID)
	fields.Set("captured_at", capturedAt.In(time.FixedZone("GET", 4*60*60)).Format(time.RFC3339))
	file := webtest.FakeImage("photo", "offline.png", 64, 48)

	client.Upload(photoUploadPath, fields, file).AssertOK()

	photo := onlyPhoto(t, client)
	if !photo.CapturedAt.Equal(capturedAt) {
		t.Errorf("expected the capture time to be 24 hours before upload, got %v", photo.CapturedAt)
	}
}

func TestPhotoUploadRejectsFutureCaptureTime(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	fields := photoUploadFields(client, assignment.EventID)
	fields.Set("captured_at", client.Now().Add(2*time.Minute).Format(time.RFC3339))
	file := webtest.FakeImage("photo", "future.png", 64, 48)

	client.Upload(photoUploadPath, fields, file).
		AssertUnprocessable().AssertInvalid("captured_at")

	client.AssertDatabaseEmpty("photos")
}

func TestPhotoUploadValidation(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	fields := photoUploadFields(client, assignment.EventID)
	png := webtest.FakeImage("photo", "photo.png", 64, 48)

	client.Upload(photoUploadPath, nil).
		AssertUnprocessable().AssertInvalid("photo", "client_photo_id", "event_id", "captured_at")

	client.Upload(photoUploadPath, fields, webtest.FakeFile("photo", "fake.jpg", 1)).
		AssertUnprocessable().AssertInvalid("photo")

	oversized := png
	oversized.Content = append(oversized.Content, make([]byte, 10*1024*1024)...)
	client.Upload(photoUploadPath, fields, oversized).
		AssertUnprocessable().AssertInvalid("photo")

	client.Upload(photoUploadPath, url.Values{
		"client_photo_id": {"invalid"},
		"event_id":        {"0"},
		"captured_at":     {"yesterday"},
	}, png).AssertUnprocessable().AssertInvalid("client_photo_id", "event_id", "captured_at")

	fields.Set("client_photo_id", "00000000-0000-0000-0000-000000000000")
	client.Upload(photoUploadPath, fields, png).
		AssertUnprocessable().AssertInvalid("client_photo_id")

	client.AssertDatabaseEmpty("photos")
	for name, err := range storage.AllFiles(client.Context(), "") {
		if err != nil {
			t.Fatal(err)
		}
		t.Errorf("invalid upload left a file on disk: %s", name)
	}
}
