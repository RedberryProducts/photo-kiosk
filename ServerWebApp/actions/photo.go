package actions

import (
	"context"
	"crypto/rand"
	"errors"
	"time"
	"uuid"

	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

type StorePhotoInput struct {
	Photo         *web.Upload
	KioskID       int64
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

	event, err := model.Query[models.Event]().
		WhereEq("slug", "global").
		First(ctx)
	if err != nil {
		return nil, err
	}

	// save photo to storage
	photoPath, err := input.Photo.Store(ctx, storage.From(ctx), "photos")
	if err != nil {
		return nil, err
	}

	photo := models.Photo{
		KioskID:       input.KioskID,
		EventID:       event.ID,
		ClientPhotoID: input.ClientPhotoID,
		CapturedAt:    input.CapturedAt,
		ShareToken:    rand.Text(),
		StoragePath:   photoPath,
		MimeType:      input.Photo.ContentType(),
		SizeBytes:     input.Photo.Size,
	}

	if err := model.Create(ctx, &photo); err != nil {
		// if we failed to save the photo record, delete the uploaded file to avoid orphaned files
		// return joined error with both the original error and the deletion error
		cleanupCtx, cancel := context.WithTimeout(
			context.WithoutCancel(ctx),
			5*time.Second,
		)
		defer cancel()

		deleteErr := storage.Delete(cleanupCtx, photoPath)
		return nil, errors.Join(err, deleteErr)
	}

	return &photo, nil
}
