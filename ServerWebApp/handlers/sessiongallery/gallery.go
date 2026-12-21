// Package sessiongallery serves the guest's private link to the photos of one booth visit.
package sessiongallery

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type galleryPhoto struct {
	ID         int64     `json:"id"`
	Position   int16     `json:"position"`
	URL        string    `json:"url"`
	CapturedAt time.Time `json:"captured_at"`
}

type gallery struct {
	SessionID       uuid.UUID      `json:"session_id"`
	EventName       string         `json:"event_name"`
	EventGalleryURL string         `json:"event_gallery_url"`
	Roast           *string        `json:"roast"`
	Photos          []galleryPhoto `json:"photos"`
}

// Show answers 404 for unknown, unfinished and expired links alike, so a token's existence never leaks.
func Show(r *web.Request) *web.Response {
	now := date.Now(r).UTC()
	session, err := model.Query[models.PhotoSession]().
		WhereEq("share_token", r.PathValue("share_token")).
		WhereEq("status", models.PhotoSessionCompleted).
		Where("gallery_expires_at", ">", now).First(r)
	if err != nil {
		return web.Fail(err)
	}
	event, err := models.Events().WhereEq("id", session.EventID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	photos, err := model.Query[models.Photo]().WhereEq("photo_session_id", session.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lifetime := min(15*time.Minute, session.GalleryExpiresAt.Sub(now))
	response := gallery{
		SessionID:       session.ID,
		EventName:       event.Name,
		EventGalleryURL: actions.EventGalleryURL(r, event),
		Roast:           session.Roast,
		Photos:          make([]galleryPhoto, 0, len(photos)),
	}
	for _, photo := range photos {
		link, err := storage.TemporaryURL(r, photo.StoragePath, lifetime)
		if err != nil {
			return web.Fail(err)
		}
		response.Photos = append(response.Photos, galleryPhoto{
			ID: photo.ID, Position: *photo.Position, URL: link, CapturedAt: photo.CapturedAt,
		})
	}

	return web.JSON(response)
}
