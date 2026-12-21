package actions

import (
	"app/models"
	"context"
	"crypto/rand"
	"errors"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

type StorePhotoInput struct {
	Photo         *web.Upload
	KioskID       int64
	EventID       int64
	ClientPhotoID uuid.UUID
	CapturedAt    time.Time
}

func StorePhoto(ctx context.Context, input StorePhotoInput) (*models.Photo, error) {
	// check if photo already exists (case then kiosk cut power and re-sends same image)
	existing, err := model.Query[models.Photo]().
		WhereEq("kiosk_id", input.KioskID).
		WhereEq("client_photo_id", input.ClientPhotoID).First(ctx)

	if err == nil {
		return &existing, nil
	}

	if !db.IsNotFound(err) {
		return nil, err
	}

	// save photo to storage
	photoPath, err := input.Photo.Store(ctx, storage.From(ctx), "photos")

	if err != nil {
		return nil, err
	}

	photo := models.Photo{
		KioskID:       input.KioskID,
		EventID:       input.EventID,
		ClientPhotoID: &input.ClientPhotoID,
		CapturedAt:    input.CapturedAt,
		ShareToken:    rand.Text(),
		StoragePath:   photoPath,
		MimeType:      input.Photo.ContentType(),
		SizeBytes:     input.Photo.Size,
	}

	if err := model.Create(ctx, &photo); err != nil {
		// if we failed to save the photo record, delete the uploaded file to avoid orphaned files
		// return joined error with both the original error and the deletion error
		return nil, errors.Join(err, deleteStoredPhoto(ctx, photoPath))
	}

	return &photo, nil
}

type StoreSessionPhotoInput struct {
	Photo      *web.Upload
	Session    models.PhotoSession
	Position   int16
	CapturedAt time.Time
}

func StoreSessionPhoto(ctx context.Context, input StoreSessionPhotoInput) (*models.Photo, error) {
	photoPath, err := input.Photo.Store(ctx, storage.From(ctx), "photos")
	if err != nil {
		return nil, err
	}

	photo, err := SaveSessionPhoto(ctx, models.Photo{
		KioskID:        input.Session.KioskID,
		EventID:        input.Session.EventID,
		PhotoSessionID: &input.Session.ID,
		Position:       &input.Position,
		CapturedAt:     input.CapturedAt,
		ShareToken:     rand.Text(),
		StoragePath:    photoPath,
		MimeType:       input.Photo.ContentType(),
		SizeBytes:      input.Photo.Size,
	})
	if err != nil {
		return nil, err
	}
	return &photo, nil
}

// SaveSessionPhoto inserts an already stored photo into its session slot. When a concurrent upload
// took the slot first, it deletes this photo's file and returns the slot's photo instead.
func SaveSessionPhoto(ctx context.Context, photo models.Photo) (models.Photo, error) {
	now := date.Now(ctx).UTC()
	// on conflict do nothing: a failed insert would abort the surrounding transaction.
	inserted, err := db.Table("photos").InsertOrIgnore(ctx, db.Values{
		"event_id":         photo.EventID,
		"kiosk_id":         photo.KioskID,
		"photo_session_id": *photo.PhotoSessionID,
		"position":         *photo.Position,
		"storage_path":     photo.StoragePath,
		"share_token":      photo.ShareToken,
		"mime_type":        photo.MimeType,
		"size_bytes":       photo.SizeBytes,
		"captured_at":      photo.CapturedAt,
		"created_at":       now,
		"updated_at":       now,
	})
	if err != nil {
		return models.Photo{}, errors.Join(err, deleteStoredPhoto(ctx, photo.StoragePath))
	}
	if inserted == 0 {
		if err := deleteStoredPhoto(ctx, photo.StoragePath); err != nil {
			return models.Photo{}, err
		}
	}

	return model.Query[models.Photo]().
		WhereEq("photo_session_id", *photo.PhotoSessionID).
		WhereEq("position", *photo.Position).First(ctx)
}

// deleteStoredPhoto removes a file whose row was never saved, even if the request was canceled.
func deleteStoredPhoto(ctx context.Context, path string) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	return storage.Delete(cleanupCtx, path)
}
