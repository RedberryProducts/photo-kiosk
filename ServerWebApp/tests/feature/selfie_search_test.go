package feature_test

import (
	"errors"
	"image"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/faces"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

// sharedTurn takes a booth turn, completes it and returns the path of its gallery link.
func sharedTurn(t *testing.T, client *laraveltest.Client, eventID int64) string {
	t.Helper()
	enableFaceSearch(t, client, eventID)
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
		AssertProp("people.0.guest_id", people[0].GuestID)
}

func TestAGalleryNobodyWasRecognizedInListsNobody(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)

	client.GetJSON(sharedTurn(t, client, assignment.EventID)).AssertOK().AssertJSONCount("people", 0)
}

// searchSelfie uploads a selfie to an event's gallery and returns the search's answer once the queue has run.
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
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)

	searchSelfie(t, client, gallery, selfie()).AssertOK().
		AssertJSONPath("status", "found").
		AssertJSONPathWhere("url", func(link string) bool {
			return strings.HasPrefix(link, "/gallery/test-event?") && strings.Contains(link, "view=coverup") &&
				strings.Contains(link, "guest=")
		})
}

func TestASelfieSearchWaitsInItsOwnQueue(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)
	queued := queuetest.New(client, queuetest.Only(jobs.FindSelfie{}))

	client.WithHeader("Accept", "application/json").
		Upload(gallery+"/selfie-searches", url.Values{}, selfie()).
		AssertStatus(http.StatusAccepted)

	// A backlog of photos to recognize, on the default queue, can't hold up a guest who is waiting.
	queued.AssertPushed(func(job queuetest.Job[jobs.FindSelfie]) bool { return job.Queue == jobs.SelfiesQueue })
}

func TestASelfieOfNobodyFindsNothing(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, nil, []faces.Face{clearFace(fingerprint(0, 1))})
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)

	searchSelfie(t, client, gallery, selfie()).AssertOK().
		AssertJSONPath("status", "not_found").
		AssertJSONPath("url", nil)
}

func TestASelfieNeverFindsAGuestTheGalleryDoesntList(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me := clearFace(fingerprint(1))
	tests.FakeFaces(client, []faces.Face{me}, []faces.Face{me}, []faces.Face{clearFace(fingerprint(1, 0.2))})
	enableFaceSearch(t, client, assignment.EventID)
	// The guest's only visit was never finished.
	uploadSessionPhotos(t, client, newSession(t, client, assignment.EventID), 1, 2)
	_, gallery := galleryOf(t, client)

	searchSelfie(t, client, gallery, selfie()).AssertOK().
		AssertJSONPath("status", "not_found")
}

func TestASelfieWithoutAFaceSaysSo(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, nil, nil)
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)

	searchSelfie(t, client, gallery, selfie()).AssertOK().AssertJSONPath("status", "no_face")
}

func TestASelfieOfSeveralPeopleIsRefused(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me, friend := clearFace(fingerprint(1, 0.2)), clearFace(fingerprint(0, 1))
	me.Box, friend.Box = image.Rect(10, 10, 40, 40), image.Rect(40, 10, 60, 30)
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, nil, []faces.Face{me, friend})
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)

	searchSelfie(t, client, gallery, selfie()).AssertOK().AssertJSONPath("status", "many_faces")
}

func TestAnUnreadableSelfieSaysSo(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)

	searchSelfie(t, client, gallery, webtest.File{Field: "selfie", Name: "broken.png", Content: pngHeader(40, 30)}).
		AssertOK().
		AssertJSONPath("status", "unreadable")
}

func TestASelfieIsNeverKept(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me := clearFace(fingerprint(1))
	tests.FakeFaces(client, []faces.Face{me}, nil, []faces.Face{clearFace(fingerprint(1, 0.2))})
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)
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
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)
	id := uuid.NewV4()
	if err := cache.Put(client.Context(), "selfie-searches:"+id.String(), actions.SelfieSearch{EventID: assignment.EventID + 1, Status: "found"}, time.Hour); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(gallery + "/selfie-searches/" + id.String()).AssertNotFound()
	// One that expired, or never was, can just be tried again.
	client.GetJSON(gallery + "/selfie-searches/" + uuid.NewV4().String()).AssertStatus(http.StatusGone)
}

func TestASelfieMustBeAnImage(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)

	client.WithHeader("Accept", "application/json").
		Upload(gallery+"/selfie-searches", url.Values{}, webtest.File{Field: "selfie", Name: "notes.txt", Content: []byte("hello")}).
		AssertUnprocessable()
}

func TestSelfieSearchIsOffUntilTheEventTurnsItOn(t *testing.T) {
	client, _ := newPhotoUploader(t)
	_, gallery := galleryOf(t, client)

	client.WithHeader("Accept", "application/json").Upload(gallery+"/selfie-searches", url.Values{}, selfie()).AssertNotFound()
	client.GetJSON(gallery + "/selfie-searches/" + uuid.NewV4().String()).AssertNotFound()
	client.WithHeader("Accept", "application/json").Upload("/gallery/no-such-party/selfie-searches", url.Values{}, selfie()).AssertNotFound()
}

func TestASelfieSearchIsPendingUntilTheQueueRunsIt(t *testing.T) {
	client, assignment := newPhotoUploader(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1, 0.2))})
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)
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
		AssertJSONPathWhere("url", func(link string) bool { return strings.Contains(link, "guest=") })
}

func TestASelfieWaitingWhileFaceSearchIsTurnedOffIsNeverLookedAt(t *testing.T) {
	client, assignment := newPhotoUploader(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	tests.FakeFaces(client)
	sharedTurn(t, client, assignment.EventID)
	_, gallery := galleryOf(t, client)
	id := client.WithHeader("Accept", "application/json").
		Upload(gallery+"/selfie-searches", url.Values{}, selfie()).
		AssertStatus(http.StatusAccepted).
		JSON[struct {
		ID uuid.UUID `json:"id"`
	}]().ID

	// Face search is turned off while the search waits on the queue.
	if _, err := db.Exec(client.Context(), "update events set face_search = false"); err != nil {
		t.Fatal(err)
	}
	looked := false
	services.From(client.Context()).Faces = func() (faces.Finder, error) {
		looked = true
		return nil, errors.New("the selfie was looked at")
	}
	if err := (jobs.FindSelfie{SearchID: id}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	if looked {
		t.Fatal("the selfie went to face recognition")
	}
	search, ok, err := actions.SelfieSearchOf(client.Context(), id)
	if err != nil || !ok || search.Status != actions.SelfieSearchFailed {
		t.Fatalf("search %+v, %v, %v, want it failed", search, ok, err)
	}
	for file, err := range storage.Files(client.Context(), "selfies") {
		t.Fatalf("selfie left behind: %s, %v", file, err)
	}
}

func TestSelfiesASearchLeftBehindAreSweptAfterAnHour(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	if err := storage.Put(client.Context(), "selfies/left.jpg", []byte("selfie")); err != nil {
		t.Fatal(err)
	}

	if swept, err := actions.SweepSelfies(client.Context()); err != nil || swept != 0 {
		t.Fatalf("swept %d, %v; a fresh selfie may still be searched", swept, err)
	}

	client.Travel(61 * time.Minute)

	if swept, err := actions.SweepSelfies(client.Context()); err != nil || swept != 1 {
		t.Fatalf("swept %d, %v, want the selfie", swept, err)
	}
	if missing, err := storage.Missing(client.Context(), "selfies/left.jpg"); err != nil || !missing {
		t.Fatalf("the selfie is still there: %v", err)
	}
}
