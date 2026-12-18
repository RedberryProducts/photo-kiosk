package feature_test

import (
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
		AssertProp("roast", []string{"You booked a meeting.", "About having fewer meetings.", "Every Monday."})
}
