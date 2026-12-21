package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPhotoStoresCaptureTimeSeparatelyFromUploadTime(t *testing.T) {
	client := tests.New(t)
	capturedAt := time.Date(2026, 12, 16, 16, 0, 0, 0, time.UTC)
	client.TravelTo(capturedAt.Add(45 * time.Minute))
	photo := client.Create(factories.Photo, func(p *models.Photo) {
		p.CapturedAt = capturedAt
	})

	stored, err := model.Find[models.Photo](client.Context(), photo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stored.CapturedAt.Equal(capturedAt) || !stored.CreatedAt.Equal(capturedAt.Add(45*time.Minute)) {
		t.Errorf("expected a 45-minute upload delay, got captured_at=%v, created_at=%v", stored.CapturedAt, stored.CreatedAt)
	}
	if *stored.ClientPhotoID != *photo.ClientPhotoID || stored.StoragePath != photo.StoragePath || stored.ShareToken != photo.ShareToken {
		t.Error("photo ID, storage path or share token changed after saving")
	}
}

func TestPhotoRejectsDuplicateClientPhotoIDForSameKiosk(t *testing.T) {
	client := tests.New(t)
	photo := client.Create(factories.Photo)
	duplicate := client.Make(factories.Photo)
	duplicate.KioskID = photo.KioskID
	duplicate.ClientPhotoID = photo.ClientPhotoID

	if err := model.Create(client.Context(), &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("expected duplicate photo to violate the unique index, got %v", err)
	}
}

func TestPhotoAllowsSameClientPhotoIDForDifferentKiosks(t *testing.T) {
	client := tests.New(t)
	photo := client.Create(factories.Photo)
	client.Create(factories.Photo, func(p *models.Photo) {
		p.KioskID = photo.KioskID + 1
		p.ClientPhotoID = photo.ClientPhotoID
	})

	client.AssertDatabaseCount("photos", 2)
}

func TestPhotoRejectsDuplicateShareToken(t *testing.T) {
	client := tests.New(t)
	photo := client.Create(factories.Photo)
	other := client.Make(factories.Photo)
	other.ShareToken = photo.ShareToken

	if err := model.Create(client.Context(), &other); !db.IsUniqueViolation(err) {
		t.Fatalf("expected duplicate share token to violate the unique index, got %v", err)
	}
}
