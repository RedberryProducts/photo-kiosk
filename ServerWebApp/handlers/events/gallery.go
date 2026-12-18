package events

import (
	"time"

	"app/models"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

type galleryPhoto struct {
	ID         int64     `json:"id"`
	URL        string    `json:"url"`
	CapturedAt time.Time `json:"captured_at"`
}

type galleryEvent struct {
	ID          int64          `json:"id"`
	Name        string         `json:"name"`
	Photos      []galleryPhoto `json:"photos"`
	NextPageURL string         `json:"next_page_url"`
}

func buildGalleryEvent(r *web.Request, event models.Event, photos []models.Photo) (galleryEvent, error) {
	gallery := galleryEvent{
		ID:     event.ID,
		Name:   event.Name,
		Photos: make([]galleryPhoto, 0, len(photos)),
	}

	for _, photo := range photos {
		tempURL, err := storage.TemporaryURL(r, photo.StoragePath, 15*time.Minute)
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
