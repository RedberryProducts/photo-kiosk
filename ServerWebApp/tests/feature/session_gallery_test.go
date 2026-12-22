package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEventGalleryOpensBySlug(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	event := client.Create(factories.Event)
	client.Create(factories.Photo.For("event", event))

	bySlug := client.GetJSON("/gallery/"+event.Slug).AssertOK().
		AssertJSONPath("id", event.ID).
		AssertJSONCount("photos", 1)

	byID := client.GetJSON("/events/" + strconv.FormatInt(event.ID, 10)).AssertOK()
	if bySlug.Body != byID.Body {
		t.Errorf("expected the same gallery by slug and by ID:\n%s\n%s", bySlug.Body, byID.Body)
	}
}

func TestEventGalleryUnknownSlugIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/gallery/no-such-event").AssertNotFound()
}

func TestEventGalleryBySlugPaginates(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	now := client.Now().UTC().Truncate(time.Second)
	oldest := client.Create(factories.Photo.For("event", event), func(p *models.Photo) {
		p.CapturedAt = now.Add(-time.Hour)
	})
	client.CreateMany(20, factories.Photo.For("event", event), func(p *models.Photo) {
		p.CapturedAt = now
	})

	page := client.GetJSON("/gallery/"+event.Slug).AssertOK().AssertJSONCount("photos", 20).JSON[struct {
		NextPageURL string `json:"next_page_url"`
	}]()
	if page.NextPageURL == "" {
		t.Fatal("expected next page URL")
	}

	client.GetJSON(page.NextPageURL).AssertOK().
		AssertJSONCount("photos", 1).
		AssertJSONPath("photos.0.id", oldest.ID)
}

type sessionGallery struct {
	client    *laraveltest.Client
	sessionID uuid.UUID
	eventID   int64
	path      string
	photoIDs  map[int]int64
}

func newCompletedSession(t *testing.T) sessionGallery {
	t.Helper()
	client, assignment := newPhotoUploader(t)
	client.FreezeSecond()
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 2, 1)
	client.Upload(photoUploadPath, photoUploadFields(client, assignment.EventID),
		webtest.FakeImage("photo", "standalone.png", 32, 32)).AssertOK()

	completed := completeSession(client, sessionID).AssertOK().JSON[struct {
		SessionGalleryURL string `json:"session_gallery_url"`
	}]()
	link, err := url.Parse(completed.SessionGalleryURL)
	if err != nil {
		t.Fatal(err)
	}

	photos, err := model.Query[models.Photo]().WhereEq("photo_session_id", sessionID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ids := map[int]int64{}
	for _, photo := range photos {
		ids[int(*photo.Position)] = photo.ID
	}

	return sessionGallery{client: client, sessionID: sessionID, eventID: assignment.EventID, path: link.Path, photoIDs: ids}
}

func TestSessionGalleryShowsItsPhotosInOrder(t *testing.T) {
	gallery := newCompletedSession(t)

	response := gallery.client.WithHeader("Accept", "application/json").Get(gallery.path).AssertOK().
		AssertJSONPath("session_id", gallery.sessionID.String()).
		AssertJSONPath("event_name", "Test event").
		AssertJSONPathWhere("event_gallery_url", func(link string) bool { return link != "" }).
		AssertJSONCount("photos", 2).
		AssertJSONMissingPath("share_token")
	for i := range 2 {
		prefix := "photos." + strconv.Itoa(i)
		response.AssertJSONPath(prefix+".id", gallery.photoIDs[i+1]).
			AssertJSONPath(prefix+".position", i+1).
			AssertJSONPathWhere(prefix+".url", func(link string) bool { return link != "" }).
			AssertJSONMissingPath(prefix + ".storage_path").
			AssertJSONMissingPath(prefix + ".share_token")
	}
}

func TestSessionGalleryShowsTheRoast(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	completed := completeSessionWithRoast(client, sessionID, "line one\nline two").AssertOK().JSON[struct {
		SessionGalleryURL string `json:"session_gallery_url"`
	}]()
	link, err := url.Parse(completed.SessionGalleryURL)
	if err != nil {
		t.Fatal(err)
	}

	client.WithHeader("Accept", "application/json").Get(link.Path).AssertOK().AssertJSONPath("roast", "line one\nline two")
}

func TestSessionGalleryWithoutRoastReturnsNull(t *testing.T) {
	gallery := newCompletedSession(t)

	gallery.client.WithHeader("Accept", "application/json").Get(gallery.path).AssertOK().AssertJSONPath("roast", nil)
}

func TestInProgressSessionIsNotExposed(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	if _, err := db.Exec(client.Context(), "update photo_sessions set share_token = 'early-token' where id = ?", sessionID); err != nil {
		t.Fatal(err)
	}

	event, _ := galleryOf(t, client)
	client.Get("/s/early-token").AssertNotFound().
		AssertInertia("GalleryExpired").
		AssertProp("galleryUrl", "/gallery/"+event.Slug)
}

func TestUnknownShareTokenIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/s/no-such-token").AssertNotFound().
		AssertInertia("GalleryExpired").
		AssertProp("galleryUrl", nil)
	client.WithHeader("Accept", "application/json").Get("/s/no-such-token").AssertNotFound()
}

func TestAnUnknownShareTokenLeadsToTheLatestGallery(t *testing.T) {
	client, _ := newPhotoUploader(t)
	event, gallery := galleryOf(t, client)

	client.Get("/s/no-such-token").AssertNotFound().
		AssertInertia("GalleryExpired").
		AssertProp("galleryUrl", gallery).
		AssertProp("venue", event.Name+" \u00a0/\u00a0 "+event.StartsAt.In(actions.GalleryLocation).Format("02.01.2006"))
}

func TestExpiredSessionGalleryIsNotFound(t *testing.T) {
	gallery := newCompletedSession(t)
	gallery.client.Get(gallery.path).AssertOK()

	gallery.client.Travel(31 * 24 * time.Hour)

	_, list := galleryOf(t, gallery.client)
	gallery.client.Get(gallery.path).AssertNotFound().
		AssertInertia("GalleryExpired").
		AssertProp("galleryUrl", list)
}

func TestSessionPhotoURLsDoNotOutliveTheLink(t *testing.T) {
	gallery := newCompletedSession(t)
	session, err := model.Find[models.PhotoSession](gallery.client.Context(), gallery.sessionID)
	if err != nil {
		t.Fatal(err)
	}
	gallery.client.TravelTo(session.GalleryExpiresAt.Add(-5 * time.Minute))

	gallery.client.WithHeader("Accept", "application/json").Get(gallery.path).AssertOK().
		AssertJSONPathWhere("photos.0.url", func(photoURL string) bool {
			parsedURL, err := url.Parse(photoURL)
			if err != nil {
				return false
			}
			query := parsedURL.Query()
			if query.Has("X-Amz-Expires") {
				return query.Get("X-Amz-Expires") == "300"
			}
			return query.Get("expires") == strconv.FormatInt(gallery.client.Now().Add(5*time.Minute).Unix(), 10)
		})
}

func TestADeletedEventsPhotosAreGone(t *testing.T) {
	gallery := newCompletedSession(t)
	gallery.client.Get(gallery.path + "/photos/1").AssertOK()
	if _, err := db.Exec(gallery.client.Context(), "update events set deleted_at = now()"); err != nil {
		t.Fatal(err)
	}

	gallery.client.Get(gallery.path).AssertNotFound()
	gallery.client.Get(gallery.path + "/photos/1").AssertNotFound()
	gallery.client.Get(gallery.path + "/photos/1?size=card").AssertNotFound()
}

func TestAPhotoIsNotCachedPastTheGallerysExpiry(t *testing.T) {
	gallery := newCompletedSession(t)
	for _, size := range []string{"", "?size=card"} {
		gallery.client.Get(gallery.path+"/photos/1"+size).AssertOK().
			AssertHeader("Cache-Control", "private, max-age=86400")
	}

	session, err := model.Find[models.PhotoSession](gallery.client.Context(), gallery.sessionID)
	if err != nil {
		t.Fatal(err)
	}
	gallery.client.TravelTo(session.GalleryExpiresAt.Add(-5 * time.Minute))
	for _, size := range []string{"", "?size=card"} {
		gallery.client.Get(gallery.path+"/photos/1"+size).AssertOK().
			AssertHeader("Cache-Control", "private, max-age=300")
	}
}
