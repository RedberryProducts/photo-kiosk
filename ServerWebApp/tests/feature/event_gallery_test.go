package feature

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEventGalleryRejectsUnsignedURL(t *testing.T) {
	client := tests.New(t)

	client.Get("/events/1").AssertForbidden()
}

func TestEventGalleryAcceptsValidSignature(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	link := client.TemporarySignedRoute("events.show", time.Hour, "event", event.ID)

	response := client.Get(link)

	response.AssertOK().AssertJSONPath("id", event.ID)
}

func TestEventGalleryRejectsExpiredSignature(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	link := client.TemporarySignedRoute("events.show", -time.Hour, "event", event.ID)

	client.Get(link).AssertForbidden()
}

func TestEventGalleryRejectsTamperedID(t *testing.T) {
	client := tests.New(t)
	link := client.TemporarySignedRoute("events.show", time.Hour, "event", "1")

	tamperedLink := strings.Replace(link, "/events/1", "/events/2", 1)

	client.Get(tamperedLink).AssertForbidden()
}

func TestEventGalleryReturnsNotFoundForMissingEvent(t *testing.T) {
	client := tests.New(t)
	link := client.TemporarySignedRoute("events.show", time.Hour, "event", 999999)

	client.Get(link).AssertNotFound()
}

func TestEventGalleryShowsOnlyEventPhotos(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	otherEvent := client.Create(factories.Event)

	photo := client.Create(factories.Photo.For("event", event))
	client.Create(factories.Photo.For("event", otherEvent))

	link := client.TemporarySignedRoute("events.show", time.Hour, "event", event.ID)

	client.Get(link).AssertOK().
		AssertJSONCount("photos", 1).
		AssertJSONPath("photos.0.id", photo.ID).
		AssertJSONPathWhere("photos.0.url", func(url string) bool {
			return url != ""
		}).
		AssertJSONMissingPath("photos.0.storage_path").
		AssertJSONMissingPath("photos.0.share_token")
}

func TestEventGalleryOrdersPhotosByCaptureTime(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	now := time.Now().Truncate(time.Second)

	newerPhoto := client.Create(factories.Photo.For("event", event), func(p *models.Photo) {
		p.CapturedAt = now
	})

	olderPhoto := client.Create(factories.Photo.For("event", event), func(p *models.Photo) {
		p.CapturedAt = now.Add(-time.Hour)
	})

	link := client.TemporarySignedRoute("events.show", time.Hour, "event", event.ID)

	client.Get(link).AssertOK().
		AssertJSONPath("photos.0.id", newerPhoto.ID).
		AssertJSONPath("photos.1.id", olderPhoto.ID)
}

func TestEventGalleryLimitsPhotosToTwenty(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.CreateMany(21, factories.Photo.For("event", event))

	link := client.TemporarySignedRoute("events.show", time.Hour, "event", event.ID)

	client.Get(link).AssertOK().AssertJSONCount("photos", 20)
}

func TestEventGalleryRejectsLinkWithLessThanOneSecondRemaining(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()

	event := client.Create(factories.Event)
	link := client.TemporarySignedRoute("events.show", 10*time.Second, "event", event.ID)

	client.Travel(9500 * time.Millisecond)

	client.Get(link).AssertForbidden()
}

func TestEventGalleryLimitsPhotoURLLifetime(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()

	event := client.Create(factories.Event)
	client.Create(factories.Photo.For("event", event))
	link := client.TemporarySignedRoute("events.show", time.Hour, "event", event.ID)

	client.Get(link).AssertOK().
		AssertJSONPathWhere("photos.0.url", func(photoURL string) bool {
			parsedURL, err := url.Parse(photoURL)
			if err != nil {
				return false
			}

			return parsedURL.Query().Get("X-Amz-Expires") == "900"
		})
}

func TestEventGalleryPhotoURLDoesNotOutliveGallery(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()

	event := client.Create(factories.Event)
	client.Create(factories.Photo.For("event", event))
	link := client.TemporarySignedRoute("events.show", 5*time.Minute, "event", event.ID)

	client.Get(link).AssertOK().
		AssertJSONPathWhere("photos.0.url", func(photoURL string) bool {
			parsedURL, err := url.Parse(photoURL)
			if err != nil {
				return false
			}
			return parsedURL.Query().Get("X-Amz-Expires") == "300"
		})
}
