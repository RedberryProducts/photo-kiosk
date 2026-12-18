package events

import (
	"net/http"
	"strconv"
	"time"

	"app/models"

	"go.laravel.com/date"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

type galleryPhoto struct {
	ID         int64     `json:"id"`
	URL        string    `json:"url"`
	CapturedAt time.Time `json:"captured_at"`
}

type galleryEvent struct {
	ID     int64          `json:"id"`
	Name   string         `json:"name"`
	Slug   string         `json:"slug"`
	Photos []galleryPhoto `json:"photos"`
}

func buildGalleryEvent(r *web.Request, event models.Event) (galleryEvent, error) {
	gallery := galleryEvent{
		ID:     event.ID,
		Name:   event.Name,
		Slug:   event.Slug,
		Photos: make([]galleryPhoto, 0, len(event.Photos)),
	}

	expires := r.URL.Query().Get("expires")

	timestamp, err := strconv.ParseInt(expires, 10, 64)
	if err != nil {
		return galleryEvent{}, err
	}

	expiresAt := time.Unix(timestamp, 0)

	remaining := expiresAt.Sub(date.Now(r))

	if remaining < time.Second {
		return galleryEvent{}, &web.Error{
			Status:  http.StatusForbidden,
			Message: "This link has expired.",
		}
	}

	lifetime := min(remaining, 15*time.Minute)

	for _, photo := range event.Photos {
		tempURL, err := storage.TemporaryURL(r, photo.StoragePath, lifetime)
		if err != nil {
			return galleryEvent{}, err
		}

		gallery.Photos = append(gallery.Photos, galleryPhoto{
			ID:         photo.ID,
			URL:        tempURL,
			CapturedAt: photo.CapturedAt,
		})
	}

	return gallery, nil
}
