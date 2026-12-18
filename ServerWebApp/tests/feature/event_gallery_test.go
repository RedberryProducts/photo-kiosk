package feature

import (
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEventGalleryRejectsUnsignedURL(t *testing.T) {
	client := tests.New(t)

	client.Get("/events/global").AssertForbidden()
}

func TestEventGalleryAcceptsValidSignature(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	link := client.TemporarySignedRoute("events.show", time.Hour, "slug", event.Slug)

	response := client.Get(link)

	response.AssertOK().AssertJSONPath("slug", event.Slug)
}

func TestEventGalleryRejectsExpiredSignature(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	link := client.TemporarySignedRoute("events.show", -time.Hour, "slug", event.Slug)

	client.Get(link).AssertForbidden()
}

func TestEventGalleryRejectsTamperedSlug(t *testing.T) {
	client := tests.New(t)
	link := client.TemporarySignedRoute("events.show", time.Hour, "slug", "global")

	tamperedLink := strings.Replace(link, "/events/global", "/events/tampered", 1)

	client.Get(tamperedLink).AssertForbidden()
}

func TestEventGalleryReturnsNotFoundForMissingEvent(t *testing.T) {
	client := tests.New(t)
	link := client.TemporarySignedRoute("events.show", time.Hour, "slug", "missing-event")

	client.Get(link).AssertNotFound()
}

func TestEventGalleryShowsOnlyEventPhotos(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	otherEvent := client.Create(factories.Event)

	photo := client.Create(factories.Photo.For("event", event))
	otherPhoto := client.Create(factories.Photo.For("event", otherEvent))

	link := client.TemporarySignedRoute("events.show", time.Hour, "slug", event.Slug)

	client.Get(link).AssertOK().
		AssertJSONCount("photos", 1).
		AssertJSONPath("photos.0.id", photo.ID).
		AssertJSONMissing(map[string]any{
			"id":       otherPhoto.ID,
			"event_id": otherEvent.ID,
		})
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

	link := client.TemporarySignedRoute("events.show", time.Hour, "slug", event.Slug)

	client.Get(link).AssertOK().
		AssertJSONPath("photos.0.id", newerPhoto.ID).
		AssertJSONPath("photos.1.id", olderPhoto.ID)
}

func TestEventGalleryLimitsPhotosToTwenty(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.CreateMany(21, factories.Photo.For("event", event))

	link := client.TemporarySignedRoute("events.show", time.Hour, "slug", event.Slug)

	client.Get(link).AssertOK().AssertJSONCount("photos", 20)
}
