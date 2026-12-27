package actions

import (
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

	"app/models"
)

type StorePhotoInput struct {
	Photo         *web.Upload
	KioskID       int64
	EventID       int64
	ClientPhotoID uuid.UUID
	CapturedAt    time.Time
}

func StorePhoto(ctx context.Context, input StorePhotoInput) (*models.Photo, error) {
	slot := model.Query[models.Photo]().
		WhereEq("kiosk_id", input.KioskID).
		WhereEq("client_photo_id", input.ClientPhotoID)
	existing, err := slot.First(ctx)
	if err == nil {
		return &existing, nil
	}

	if !db.IsNotFound(err) {
		return nil, err
	}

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

	stored, err := savePhoto(ctx, photo, slot)
	if err != nil {
		return nil, err
	}
	return &stored, nil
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
	return savePhoto(ctx, photo, model.Query[models.Photo]().
		WhereEq("photo_session_id", *photo.PhotoSessionID).
		WhereEq("position", *photo.Position))
}

// A reconnect can replay a committed insert. Check which file the unique
// slot references before removing a competing upload.
func savePhoto(ctx context.Context, photo models.Photo, slot *model.Builder[models.Photo]) (models.Photo, error) {
	now := date.Now(ctx).UTC()
	// on conflict do nothing: a failed insert would abort the surrounding transaction.
	_, err := db.Table("photos").InsertOrIgnore(ctx, db.Values{
		"event_id":         photo.EventID,
		"kiosk_id":         photo.KioskID,
		"client_photo_id":  photo.ClientPhotoID,
		"photo_session_id": photo.PhotoSessionID,
		"position":         photo.Position,
		"storage_path":     photo.StoragePath,
		"share_token":      photo.ShareToken,
		"mime_type":        photo.MimeType,
		"size_bytes":       photo.SizeBytes,
		"captured_at":      photo.CapturedAt,
		"created_at":       now,
		"updated_at":       now,
	})
	// The database may already have committed when a connection drops.
	// Leave the file intact unless we can establish that no row owns it.
	if err != nil {
		if db.FailureOf(err) == db.LostConnection || db.FailureOf(err) == db.ConnectionFailure || ctx.Err() != nil {
			return models.Photo{}, err
		}
		return models.Photo{}, errors.Join(err, deleteStoredPhoto(ctx, photo.StoragePath))
	}
	stored, err := slot.First(db.ReadFromWriter(ctx))
	if err != nil {
		return models.Photo{}, err
	}
	if stored.StoragePath != photo.StoragePath {
		if err := deleteStoredPhoto(ctx, photo.StoragePath); err != nil {
			return models.Photo{}, err
		}
	}
	return stored, nil
}

// deleteStoredPhoto removes a file whose row was never saved, even if the request was canceled.
func deleteStoredPhoto(ctx context.Context, path string) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	return storage.Delete(cleanupCtx, path)
}
