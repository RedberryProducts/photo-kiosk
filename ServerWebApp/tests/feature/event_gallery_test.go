package feature

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEventGalleryIsPublic(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	link := fmt.Sprintf("/events/%d", event.ID)

	client.Get(link).AssertOK().AssertJSONPath("id", event.ID).
		AssertJSONCount("photos", 0).
		AssertJSONPath("next_page_url", "")
}

func TestEventGalleryReturnsNotFoundForMissingEvent(t *testing.T) {
	client := tests.New(t)

	client.Get("/events/999999").AssertNotFound()
}

func TestEventGalleryShowsOnlyEventPhotos(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	otherEvent := client.Create(factories.Event)

	photo := client.Create(factories.Photo.For("event", event))
	client.Create(factories.Photo.For("event", otherEvent))

	link := fmt.Sprintf("/events/%d", event.ID)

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

	link := fmt.Sprintf("/events/%d", event.ID)

	client.Get(link).AssertOK().
		AssertJSONPath("photos.0.id", newerPhoto.ID).
		AssertJSONPath("photos.1.id", olderPhoto.ID)
}

func TestEventGalleryLimitsPhotosToTwenty(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.CreateMany(21, factories.Photo.For("event", event))

	link := fmt.Sprintf("/events/%d", event.ID)

	client.Get(link).AssertOK().AssertJSONCount("photos", 20)
}

func TestEventGalleryLimitsPhotoURLLifetime(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()

	event := client.Create(factories.Event)
	client.Create(factories.Photo.For("event", event))

	link := fmt.Sprintf("/events/%d", event.ID)

	client.Get(link).AssertOK().
		AssertJSONPathWhere("photos.0.url", func(photoURL string) bool {
			parsedURL, err := url.Parse(photoURL)
			if err != nil {
				return false
			}

			query := parsedURL.Query()

			if query.Has("X-Amz-Expires") {
				return query.Get("X-Amz-Expires") == "900"
			}

			return query.Get("expires") == strconv.FormatInt(
				client.Now().Add(15*time.Minute).Unix(), 10,
			)
		})
}

func TestEventGalleryPaginatesPhotos(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	now := client.Now().UTC().Truncate(time.Second)
	oldest := client.Create(factories.Photo.For("event", event), func(p *models.Photo) {
		p.CapturedAt = now.Add(-time.Hour)
	})
	client.CreateMany(20, factories.Photo.For("event", event), func(p *models.Photo) {
		p.CapturedAt = now
	})

	link := fmt.Sprintf("/events/%d", event.ID)

	response := client.Get(link)

	response.AssertOK().AssertJSONCount("photos", 20)

	body := response.JSON[struct {
		NextPageURL string `json:"next_page_url"`
	}]()

	if body.NextPageURL == "" {
		t.Fatal("expected next page URL")
	}
	secondResponse := client.Get(body.NextPageURL)
	secondResponse.AssertOK().AssertJSONCount("photos", 1).
		AssertJSONPath("photos.0.id", oldest.ID).
		AssertJSONPath("next_page_url", "")
}

func TestEventGalleryHasNoNextPageForExactlyTwentyPhotos(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	client.CreateMany(20, factories.Photo.For("event", event))

	client.Get(fmt.Sprintf("/events/%d", event.ID)).AssertOK().
		AssertJSONCount("photos", 20).
		AssertJSONPath("next_page_url", "")
}

func TestEventGalleryKeepsEqualCaptureTimesInOrderAcrossNewUploads(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	capturedAt := client.Now().UTC().Truncate(time.Second)
	sameTime := func(p *models.Photo) { p.CapturedAt = capturedAt }
	photos := client.CreateMany(23, factories.Photo.For("event", event), sameTime)

	first := client.Get(fmt.Sprintf("/events/%d", event.ID))
	first.AssertOK().AssertJSONCount("photos", 20)
	for i := 0; i < 20; i++ {
		first.AssertJSONPath(fmt.Sprintf("photos.%d.id", i), photos[len(photos)-1-i].ID)
	}
	page := first.JSON[struct {
		NextPageURL string `json:"next_page_url"`
	}]()
	if page.NextPageURL == "" {
		t.Fatal("expected next page URL")
	}

	client.Create(factories.Photo.For("event", event), sameTime)
	second := client.Get(page.NextPageURL)
	second.AssertOK().AssertJSONCount("photos", 3).
		AssertJSONPath("photos.0.id", photos[2].ID).
		AssertJSONPath("photos.1.id", photos[1].ID).
		AssertJSONPath("photos.2.id", photos[0].ID).
		AssertJSONPath("next_page_url", "")
}
