package feature_test

import (
	"fmt"
	"image"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/cache"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/faces"
	"app/jobs"
	"app/models"
	"app/tests"
)

// sharedTurn takes a booth turn, completes it and returns the path of its gallery link.
func sharedTurn(t *testing.T, client *laraveltest.Client, eventID int64) string {
	t.Helper()
	session := newSession(t, client, eventID)
	uploadSessionPhotos(t, client, session, 1, 2)
	completed := completeSession(client, session).AssertOK().JSON[struct {
		SessionGalleryURL string `json:"session_gallery_url"`
	}]()
	link, err := url.Parse(completed.SessionGalleryURL)
	if err != nil {
		t.Fatal(err)
	}

	return link.Path
}

type person struct {
	GuestID   int64  `json:"guest_id"`
	Thumbnail string `json:"thumbnail"`
}

func peopleIn(t *testing.T, client *laraveltest.Client, gallery string) []person {
	t.Helper()
	return client.GetJSON(gallery).AssertOK().JSON[struct {
		People []person `json:"people"`
	}]().People
}

func TestASessionGalleryListsThePeopleInItsPhotos(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me, friend := clearFace(fingerprint(1)), clearFace(fingerprint(0, 1))
	tests.FakeFaces(client, []faces.Face{me}, []faces.Face{me, friend})

	gallery := sharedTurn(t, client, assignment.EventID)

	people := peopleIn(t, client, gallery)
	if len(people) != 2 {
		t.Fatalf("%d people, want 2", len(people))
	}
	for _, p := range people {
		if !strings.HasPrefix(p.Thumbnail, "data:image/jpeg;base64,") {
			t.Fatalf("thumbnail %.40q is not a JPEG data URL", p.Thumbnail)
		}
	}
	client.Get(gallery).AssertOK().
		AssertInertia("Gallery").
		AssertProp("people.0.guest_id", people[0].GuestID).
		AssertProp("findYourself.guestsUrl", gallery+"/guests").
		AssertProp("findYourself.selfieUrl", gallery+"/selfie-searches")
}

func TestAGalleryNobodyWasRecognizedInListsNobody(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)

	client.GetJSON(sharedTurn(t, client, assignment.EventID)).AssertOK().AssertJSONCount("people", 0)
}

func TestTappingAPersonListsTheirPhotosInTheEvent(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me, friend := clearFace(fingerprint(1)), clearFace(fingerprint(0, 1))
	tests.FakeFaces(client, []faces.Face{me}, []faces.Face{me}, []faces.Face{friend}, []faces.Face{me, friend})
	mine := sharedTurn(t, client, assignment.EventID)
	client.Travel(time.Minute)
	sharedTurn(t, client, assignment.EventID)

	people := peopleIn(t, client, mine)
	if len(people) != 1 {
		t.Fatalf("%d people in my turn, want 1", len(people))
	}
	newest, err := model.Query[models.Photo]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.GetJSON(fmt.Sprintf("%s/guests/%d/photos", mine, people[0].GuestID)).AssertOK().
		AssertJSONCount("photos", 3).
		AssertJSONPath("photos.0.id", newest.ID).
		AssertJSONPathWhere("photos.0.url", func(link string) bool { return link != "" }).
		AssertJSONMissingPath("photos.0.storage_path")
}

func TestAGuestOfAnotherEventShowsNoPhotos(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))})
	gallery := sharedTurn(t, client, assignment.EventID)
	now := client.Now().UTC()
	other := models.Event{Name: "Other", Slug: "other", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour)}
	if err := model.Create(client.Context(), &other); err != nil {
		t.Fatal(err)
	}
	guest, err := model.Query[models.Guest]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.PhotoFace]().Update(client.Context(), map[string]any{"event_id": other.ID}); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(fmt.Sprintf("%s/guests/%d/photos", gallery, guest.ID)).AssertOK().AssertJSONCount("photos", 0)
}

func TestAPersonsPhotosNeedALiveLink(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/s/unknown/guests/1/photos").AssertNotFound()
}

// searchSelfie uploads a selfie under a gallery link and returns the search's answer once the queue has run.
func searchSelfie(t *testing.T, client *laraveltest.Client, gallery string, file webtest.File) *webtest.Response {
	t.Helper()
	started := client.WithHeader("Accept", "application/json").
		Upload(gallery+"/selfie-searches", url.Values{}, file).
		AssertStatus(http.StatusAccepted).
		AssertJSONPath("status", "pending").
		JSON[struct {
		ID string `json:"id"`
	}]()

	return client.GetJSON(gallery + "/selfie-searches/" + started.ID)
}

func selfie() webtest.File {
	return webtest.FakeImage("selfie", "selfie.png", 64, 48)
}

func TestASelfieFindsTheGuestsPhotos(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me, friend := clearFace(fingerprint(1)), clearFace(fingerprint(0, 1))
	// The selfie shows a stranger in the back, smaller than the guest...
	stranger := clearFace(fingerprint(0, 0, 1))
	stranger.Box = image.Rect(0, 0, 5, 5)
	mine := clearFace(fingerprint(1, 0.2))
	mine.Box = image.Rect(10, 10, 40, 40)
	tests.FakeFaces(client, []faces.Face{me}, []faces.Face{me, friend}, []faces.Face{stranger, mine})
	gallery := sharedTurn(t, client, assignment.EventID)

	searchSelfie(t, client, gallery, selfie()).AssertOK().
		AssertJSONPath("status", "found").
		AssertJSONCount("photos", 2).
		AssertJSONPathWhere("photos.0.url", func(link string) bool { return link != "" })
}

func TestASelfieOfNobodyFindsNothing(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, nil, []faces.Face{clearFace(fingerprint(0, 1))})
	gallery := sharedTurn(t, client, assignment.EventID)

	searchSelfie(t, client, gallery, selfie()).AssertOK().
		AssertJSONPath("status", "not_found").
		AssertJSONCount("photos", 0)
}

func TestASelfieWithoutAFaceSaysSo(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, nil, nil)
	gallery := sharedTurn(t, client, assignment.EventID)

	searchSelfie(t, client, gallery, selfie()).AssertOK().AssertJSONPath("status", "no_face")
}

func TestAnUnreadableSelfieFails(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	gallery := sharedTurn(t, client, assignment.EventID)

	searchSelfie(t, client, gallery, webtest.File{Field: "selfie", Name: "broken.png", Content: pngHeader(40, 30)}).
		AssertOK().
		AssertJSONPath("status", "failed")
}

func TestASelfieIsNeverKept(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me := clearFace(fingerprint(1))
	tests.FakeFaces(client, []faces.Face{me}, nil, []faces.Face{clearFace(fingerprint(1, 0.2))})
	gallery := sharedTurn(t, client, assignment.EventID)
	before, err := model.Query[models.Guest]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	searchSelfie(t, client, gallery, selfie()).AssertOK().AssertJSONPath("status", "found")

	for file, err := range storage.AllFiles(client.Context(), "selfies") {
		if err != nil {
			t.Fatal(err)
		}
		t.Fatalf("the selfie was kept: %s", file)
	}
	after, err := model.Find[models.Guest](client.Context(), before.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Embeddings.V) != len(before.Embeddings.V) {
		t.Fatalf("the selfie joined the guest's gallery: %d fingerprints, had %d", len(after.Embeddings.V), len(before.Embeddings.V))
	}
}

func TestASearchOfAnotherEventIsNotFound(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	gallery := sharedTurn(t, client, assignment.EventID)
	id := uuid.NewV4()
	if err := cache.Put(client.Context(), "selfie-searches:"+id.String(), actions.SelfieSearch{EventID: assignment.EventID + 1, Status: "found"}, time.Hour); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(gallery + "/selfie-searches/" + id.String()).AssertNotFound()
	client.GetJSON(gallery + "/selfie-searches/" + uuid.NewV4().String()).AssertNotFound()
}

func TestASelfieMustBeAnImage(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	gallery := sharedTurn(t, client, assignment.EventID)

	client.WithHeader("Accept", "application/json").
		Upload(gallery+"/selfie-searches", url.Values{}, webtest.File{Field: "selfie", Name: "notes.txt", Content: []byte("hello")}).
		AssertUnprocessable()
}

func TestASelfieSearchNeedsALiveLink(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())

	client.WithHeader("Accept", "application/json").Upload("/s/unknown/selfie-searches", url.Values{}, selfie()).AssertNotFound()
}

func TestASelfieSearchIsPendingUntilTheQueueRunsIt(t *testing.T) {
	client, assignment := newPhotoUploader(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1, 0.2))})
	gallery := sharedTurn(t, client, assignment.EventID)
	photos, err := model.Query[models.Photo]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, photo := range photos {
		if err := actions.RecognizeFaces(client.Context(), photo.ID); err != nil {
			t.Fatal(err)
		}
	}
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))})

	id := client.WithHeader("Accept", "application/json").
		Upload(gallery+"/selfie-searches", url.Values{}, selfie()).
		AssertStatus(http.StatusAccepted).
		JSON[struct {
		ID uuid.UUID `json:"id"`
	}]().ID
	client.GetJSON(gallery+"/selfie-searches/"+id.String()).AssertOK().AssertJSONPath("status", "pending")

	if err := (jobs.FindSelfie{SearchID: id}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(gallery+"/selfie-searches/"+id.String()).AssertOK().
		AssertJSONPath("status", "found").
		AssertJSONCount("photos", 1)
}
