package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestTheDemoGalleryShowsTheSamplePairAndRoast(t *testing.T) {
	client := tests.New(t)

	client.Get("/photos/demo").
		AssertOK().
		AssertInertia("Gallery").
		AssertProp("photos.0.url", "http://example.com/gallery/demo/before.jpg").
		AssertProp("photos.1.url", "http://example.com/gallery/demo/after.jpg").
		AssertProp("roast", []string{"You booked a meeting.", "About having fewer meetings.", "Every Monday."}).
		AssertProp("report.number", "0257").
		AssertProp("report.venue", "Zeche").
		AssertProp("damage.item_a", "One meeting").
		AssertProp("galleryUrl", nil)
}

func TestTheSessionLinkOpensTheGalleryPage(t *testing.T) {
	gallery := newCompletedSession(t)

	gallery.client.Get(gallery.path).
		AssertOK().
		AssertInertia("Gallery").
		AssertProp("photos.0.filename", "before.jpg").
		AssertProp("photos.1.filename", "after.jpg").
		AssertProp("roast", []string{}).
		AssertProp("report.number", nil).
		AssertProp("damage", nil)
}

func TestTheSessionGalleryPageSplitsTheRoastIntoLines(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	completed := completeSessionWithRoast(client, sessionID, "You booked a meeting.\nEvery Monday.").AssertOK().JSON[struct {
		SessionGalleryURL string `json:"session_gallery_url"`
	}]()
	link, err := url.Parse(completed.SessionGalleryURL)
	if err != nil {
		t.Fatal(err)
	}

	client.Get(link.Path).
		AssertOK().
		AssertInertia("Gallery").
		AssertProp("roast", []string{"You booked a meeting.", "Every Monday."})
}
