package feature_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"net/url"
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

func photoUploadFields(client *laraveltest.Client) url.Values {
	return url.Values{
		"event_id":        {"7"},
		"client_photo_id": {uuid.NewV4().String()},
		"captured_at":     {client.Now().UTC().Add(-time.Hour).Format(time.RFC3339)},
	}
}

func TestPhotoCanBeUploaded(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	client = attachedKiosk(t, client, 7)
	file := webtest.FakeImage("photo", "photo.png", 800, 600)
	fields := photoUploadFields(client)

	response := client.Upload(photoUploadPath, fields, file)

	response.AssertOK().
		AssertJSONPath("data.client_photo_id", fields.Get("client_photo_id")).
		AssertJSONPath("data.event_id", 7).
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
	client := tests.New(t, laraveltest.FakeDisk())
	client = attachedKiosk(t, client, 7)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 64, 48)), nil); err != nil {
		t.Fatal(err)
	}
	file := webtest.File{Field: "photo", Name: "photo.jpg", Content: buf.Bytes()}

	client.Upload(photoUploadPath, photoUploadFields(client), file).
		AssertOK().AssertJSONPath("data.mime_type", "image/jpeg")

	photo := onlyPhoto(t, client)
	assertOnlyPhotoFile(t, client, photo.StoragePath, file.Content)
}

func TestDuplicatePhotoUploadReturnsExistingPhoto(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	client = attachedKiosk(t, client, 7)
	fields := photoUploadFields(client)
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
	client := tests.New(t, laraveltest.FakeDisk())
	client = attachedKiosk(t, client, 7)
	original := webtest.FakeImage("photo", "original.png", 64, 48)
	client.Upload(photoUploadPath, photoUploadFields(client), original).AssertOK()
	stored := onlyPhoto(t, client)

	// Reject the second INSERT inside this test's transaction, after the file is stored.
	_, err := db.Exec(client.Context(), "ALTER TABLE photos ADD CONSTRAINT reject_test_event CHECK (event_id <> 8)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("kiosks").Update(client.Context(), db.Values{"event_id": 8}); err != nil {
		t.Fatal(err)
	}
	fields := photoUploadFields(client)
	fields.Set("event_id", "8")
	file := webtest.FakeImage("photo", "new.png", 32, 32)

	response := client.Upload(photoUploadPath, fields, file)

	response.AssertInternalServerError()
	if db.FailureOf(response.Cause) != db.CheckViolation {
		t.Fatalf("expected the database constraint error, got %v", response.Cause)
	}
	assertOnlyPhotoFile(t, client, stored.StoragePath, original.Content)
}

func TestPhotoUploadNeedsAKioskToken(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	attachedKiosk(t, client, 7)
	file := webtest.FakeImage("photo", "photo.png", 64, 48)

	client.Upload(photoUploadPath, photoUploadFields(client), file).AssertUnauthorized()
	client.WithToken("someone-elses-guess").Upload(photoUploadPath, photoUploadFields(client), file).AssertUnauthorized()

	client.AssertDatabaseEmpty("photos")
}

func TestAKioskWithoutAnEventCannotUploadPhotos(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	createKiosk(t, client, "Entrance", kioskToken)
	file := webtest.FakeImage("photo", "photo.png", 64, 48)

	client.WithToken(kioskToken).Upload(photoUploadPath, photoUploadFields(client), file).AssertForbidden()

	client.AssertDatabaseEmpty("photos")
}

func TestAKioskCannotUploadPhotosToAnotherEvent(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	client = attachedKiosk(t, client, 7)
	fields := photoUploadFields(client)
	fields.Set("event_id", "8")
	file := webtest.FakeImage("photo", "photo.png", 64, 48)

	client.Upload(photoUploadPath, fields, file).AssertForbidden()

	client.AssertDatabaseEmpty("photos")
}

func TestAnUploadedPhotoBelongsToTheKioskThatSentIt(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	client = attachedKiosk(t, client, 7)
	file := webtest.FakeImage("photo", "photo.png", 64, 48)

	client.Upload(photoUploadPath, photoUploadFields(client), file).AssertOK()

	kiosk, err := model.Query[models.Kiosk]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if photo := onlyPhoto(t, client); photo.KioskID != kiosk.ID {
		t.Errorf("expected the photo to belong to kiosk %d, got %d", kiosk.ID, photo.KioskID)
	}
}

func attachedKiosk(t *testing.T, client *laraveltest.Client, eventID int64) *laraveltest.Client {
	t.Helper()

	kiosk := createKiosk(t, client, "Entrance", kioskToken)
	if err := model.Update(client.Context(), &kiosk, db.Values{"event_id": eventID}); err != nil {
		t.Fatal(err)
	}

	return client.WithToken(kioskToken)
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
