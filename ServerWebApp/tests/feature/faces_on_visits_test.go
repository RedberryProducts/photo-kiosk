package feature_test

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/faces"
	"app/models"
	"app/tests"
)

func enableFaceSearch(t *testing.T, client *laraveltest.Client, eventID int64) {
	t.Helper()
	if _, err := model.Query[models.Event]().WhereEq("id", eventID).
		Update(client.Context(), db.Values{"face_search": true}); err != nil {
		t.Fatal(err)
	}
}

// faceAt is a clear face with its box's left edge at x, on the 32×32 photos the tests upload.
func faceAt(x int, embedding []float32) faces.Face {
	return faces.Face{Embedding: embedding, Score: 0.9, Box: image.Rect(x, 4, x+8, 12)}
}

// guestAt is the guest whose face has its left edge at x in the session's photos.
func guestAt(t *testing.T, client *laraveltest.Client, x int) int64 {
	t.Helper()
	id, err := db.SelectOne[int64](client.Context(), `
		select guest_id from photo_faces where (box->>0)::int = ? limit 1`, x)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestRecognitionKeepsThePhotoSize(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	enableFaceSearch(t, client, assignment.EventID)

	turn(t, client, assignment.EventID)

	client.AssertDatabaseHas("photos", db.Values{"position": 1, "width": 64, "height": 48})
}

func TestTheFacesOfAVisitGoLeftToRightOnThePosedPhoto(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	candidOnly, posedLeft, posedRight := fingerprint(1), fingerprint(0, 1), fingerprint(0, 0, 1)
	tests.FakeFaces(client,
		[]faces.Face{faceAt(1, candidOnly), faceAt(20, posedRight)},
		[]faces.Face{faceAt(14, posedRight), faceAt(3, posedLeft)},
	)

	gallery := sharedTurn(t, client, assignment.EventID)

	people := peopleIn(t, client, gallery)
	want := []int64{guestAt(t, client, 3), guestAt(t, client, 14), guestAt(t, client, 1)}
	if len(people) != 3 || people[0].GuestID != want[0] || people[1].GuestID != want[1] || people[2].GuestID != want[2] {
		t.Fatalf("people %+v, want guests %v", people, want)
	}
	client.Get(gallery).AssertOK().
		AssertProp("faces.guestsUrl", "/gallery/test-event/guests").
		AssertProp("faces.exclude", 1).
		AssertProp("faces.recognizing", false)
}

func TestAVisitWaitingForRecognitionSaysSo(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client, []faces.Face{faceAt(2, fingerprint(1))}, nil)
	gallery := sharedTurn(t, client, assignment.EventID)
	if _, err := db.Exec(client.Context(), "update photos set recognized_at = null where position = 2"); err != nil {
		t.Fatal(err)
	}

	// The page checks again until the faces are in, unless this build can't recognize any.
	client.Get(gallery).AssertOK().AssertProp("faces.recognizing", faces.Available)

	// A photo still unrecognized long after its upload failed, and waits for the schedule instead.
	client.Travel(10 * time.Minute)
	client.Get(gallery).AssertOK().AssertProp("faces.recognizing", false)
}

func TestFacesAreLookedForOnlyWhileFaceSearchIsOn(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me := fingerprint(1)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 30), "b")
	event, gallery := galleryOf(t, client)

	// Off: nobody's face is looked for, and the visit shows none.
	assertFaceData(t, client, 0, 0, 4)
	client.Get(gallery+"/1").AssertOK().AssertProp("people", []any{}).AssertProp("faces", nil)

	// Turned on, the photos the event already took are recognized.
	tests.FakeFaces(client, []faces.Face{faceAt(2, me)}, []faces.Face{faceAt(2, me)}, nil, nil)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	panel := inertiaAdmin(t, client.ActingAs(&admin))
	edit := func(faceSearch bool) {
		t.Helper()
		panel.PutJSON(fmt.Sprintf("/admin/events/%d", event.ID), map[string]any{
			"name": event.Name, "starts_at": event.StartsAt, "ends_at": event.EndsAt, "face_search": faceSearch,
		}).AssertProp("event.face_search", faceSearch)
	}
	edit(true)
	assertFaceData(t, client, 1, 2, 0)
	guest := guestAt(t, client, 2)
	client.GetJSON(fmt.Sprintf("%s/guests/%d/visits", gallery, guest)).AssertOK().AssertJSONPath("total", 1)

	// Turned off, everything recognition learned is deleted, and the photos wait again.
	edit(false)
	assertFaceData(t, client, 0, 0, 4)
	client.GetJSON(fmt.Sprintf("%s/guests/%d/visits", gallery, guest)).AssertNotFound()

	// So is a deleted event's.
	tests.FakeFaces(client, []faces.Face{faceAt(2, me)}, nil, nil, nil)
	edit(true)
	assertFaceData(t, client, 1, 1, 0)
	panel.Delete(fmt.Sprintf("/admin/events/%d", event.ID))
	assertFaceData(t, client, 0, 0, 4)
}

func TestFacesGoWhenTheirGalleryExpires(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	enableFaceSearch(t, client, assignment.EventID)
	me, friend := fingerprint(1), fingerprint(0, 1)
	tests.FakeFaces(client,
		[]faces.Face{faceAt(2, me)}, []faces.Face{faceAt(2, me)},
		[]faces.Face{faceAt(8, friend)}, nil,
	)
	first := visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 30), "b")
	assertFaceData(t, client, 2, 3, 0)

	// The first visit's gallery has expired.
	if _, err := db.Exec(client.Context(), "update photo_sessions set gallery_expires_at = ? where report_number = ?",
		client.Now().UTC().Add(-time.Minute), first); err != nil {
		t.Fatal(err)
	}
	if err := actions.ForgetExpiredFaces(client.Context()); err != nil {
		t.Fatal(err)
	}

	assertFaceData(t, client, 1, 1, 0)
	guestAt(t, client, 8)
}

func TestFacesOfAVisitNeverFinishedGoAfterADay(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	enableFaceSearch(t, client, assignment.EventID)
	tests.FakeFaces(client, []faces.Face{faceAt(2, fingerprint(1))}, nil, []faces.Face{faceAt(8, fingerprint(0, 1))}, nil)
	abandoned := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, abandoned, 1, 2)
	fresh := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, fresh, 1, 2)
	assertFaceData(t, client, 2, 2, 0)

	// The kiosk never finished the first visit, a day and more ago.
	if _, err := db.Exec(client.Context(), "update photo_sessions set created_at = ? where id = ?",
		client.Now().UTC().Add(-25*time.Hour), abandoned); err != nil {
		t.Fatal(err)
	}
	if err := actions.ForgetExpiredFaces(client.Context()); err != nil {
		t.Fatal(err)
	}

	assertFaceData(t, client, 1, 1, 0)
	guestAt(t, client, 8)

	// Queued late, its photos are no longer recognized.
	if _, err := db.Exec(client.Context(), "update photos set recognized_at = null where photo_session_id = ?", abandoned); err != nil {
		t.Fatal(err)
	}
	tests.FakeFaces(client, []faces.Face{faceAt(2, fingerprint(1))}, nil)
	for _, id := range photoIDsOf(t, client, abandoned) {
		if err := actions.RecognizeFaces(client.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	assertFaceData(t, client, 1, 1, 2)
}

func photoIDsOf(t *testing.T, client *laraveltest.Client, session uuid.UUID) []int64 {
	t.Helper()
	ids, err := db.Select[int64](client.Context(), "select id from photos where photo_session_id = ? order by position", session)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// assertFaceData checks how many guests and faces the app keeps, and how many photos wait for recognition.
func assertFaceData(t *testing.T, client *laraveltest.Client, guests, faces, waiting int) {
	t.Helper()
	var got [3]int
	for i, query := range []string{
		"select count(*) from guests", "select count(*) from photo_faces",
		"select count(*) from photos where recognized_at is null",
	} {
		count, err := db.SelectOne[int](client.Context(), query)
		if err != nil {
			t.Fatal(err)
		}
		got[i] = count
	}
	if got != [3]int{guests, faces, waiting} {
		t.Fatalf("%d guests, %d faces and %d photos waiting, want %d, %d and %d", got[0], got[1], got[2], guests, faces, waiting)
	}
}

func TestAGuestsOtherVisitsComeNewestFirst(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me, friend := fingerprint(1), fingerprint(0, 1)
	enableFaceSearch(t, client, assignment.EventID)
	tests.FakeFaces(client,
		[]faces.Face{faceAt(8, me)}, []faces.Face{faceAt(8, me)}, // #1
		[]faces.Face{faceAt(2, friend)}, []faces.Face{faceAt(2, friend)}, // #2, without me
		[]faces.Face{faceAt(8, me)}, nil, // #3, me only in the candid photo
		[]faces.Face{faceAt(8, me)}, []faces.Face{faceAt(8, me)}, // #4
		[]faces.Face{faceAt(8, me)}, []faces.Face{faceAt(8, me)}, // #5, the one I'm looking at
	)
	for i := range 5 {
		visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, i*10), "r")
	}
	_, gallery := galleryOf(t, client)
	guest := guestAt(t, client, 8)

	found := client.GetJSON(fmt.Sprintf("%s/guests/%d/visits?exclude=5", gallery, guest)).AssertOK().
		AssertJSONPath("total", 3).
		AssertJSONCount("visits", 3).
		AssertJSONPath("visits.0.number", "0004").
		AssertJSONPath("visits.1.number", "0003").
		AssertJSONPath("visits.1.candidOnly", true).
		AssertJSONPath("visits.1.markAfter", nil).
		AssertJSONPath("visits.2.number", "0001").
		AssertJSONPath("visits.2.candidOnly", false).
		AssertJSONPath("visits.2.markAfter", map[string]any{"x": 0.25, "y": 0.125, "w": 0.25, "h": 0.25}).
		JSON[struct {
		URL string `json:"url"`
	}]()
	if !strings.Contains(found.URL, fmt.Sprintf("guest=%d", guest)) || !strings.Contains(found.URL, "view=coverup") {
		t.Fatalf("list URL %q", found.URL)
	}

	client.GetJSON(fmt.Sprintf("%s/guests/%d/visits?exclude=3000000000", gallery, guest)).AssertOK().
		AssertJSONPath("total", 4)

	client.Get(found.URL).AssertOK().
		AssertProp("total", 4).
		AssertProp("search.kind", "face").
		AssertProp("search.guest", guest).
		AssertProp("query.view", "coverup").
		AssertProp("visits.0.number", "0005")
}

func TestAVisitOpenedForAMergedGuestKeepsTheirList(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	me := fingerprint(1)
	enableFaceSearch(t, client, assignment.EventID)
	tests.FakeFaces(client,
		[]faces.Face{faceAt(8, me)}, []faces.Face{faceAt(8, me)}, // #1
		[]faces.Face{faceAt(2, fingerprint(0, 1))}, nil, // #2, without me
		[]faces.Face{faceAt(8, me)}, []faces.Face{faceAt(8, me)}, // #3
	)
	for i := range 3 {
		visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, i*10), "r")
	}
	_, gallery := galleryOf(t, client)
	guest := guestAt(t, client, 8)
	// The link was made for a guest since merged into this one.
	if _, err := db.Exec(client.Context(), "insert into guest_merges (guest_id, merged_into) values (?, ?)", guest+1000, guest); err != nil {
		t.Fatal(err)
	}

	until := client.Now().UnixMilli()
	client.Get(fmt.Sprintf("%s/3?guest=%d&until=%d", gallery, guest+1000, until)).AssertOK().
		AssertProp("guest", guest).
		AssertProp("nextUrl", fmt.Sprintf("%s/1?guest=%d&until=%d", gallery, guest, until))

	// "More from your night" from a page loaded before the merge.
	more := client.GetJSON(fmt.Sprintf("%s/guests/%d/visits?exclude=3", gallery, guest+1000)).AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("visits.0.number", "0001").
		JSON[struct {
		URL string `json:"url"`
	}]()
	if !strings.Contains(more.URL, fmt.Sprintf("guest=%d&", guest)) {
		t.Fatalf("list URL %q", more.URL)
	}
}

func TestAGuestOfAnotherEventHasNoVisitsHere(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, []faces.Face{clearFace(fingerprint(1))})
	enableFaceSearch(t, client, assignment.EventID)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "r")
	guest, err := db.SelectOne[int64](client.Context(), "select id from guests")
	if err != nil {
		t.Fatal(err)
	}
	own, err := model.Find[models.Event](client.Context(), assignment.EventID)
	if err != nil {
		t.Fatal(err)
	}
	// At home, with a visit listed, the guest is a search.
	client.Get(fmt.Sprintf("/gallery/%s?guest=%d", own.Slug, guest)).AssertOK().AssertProp("query.guest", guest)
	other := client.Create(factories.Event)
	enableFaceSearch(t, client, other.ID)
	gallery := "/gallery/" + other.Slug

	client.GetJSON(fmt.Sprintf("%s/guests/%d/visits", gallery, guest)).AssertNotFound()
	client.GetJSON(gallery + "/guests/999999/visits").AssertNotFound()

	// A list of their visits is the whole gallery.
	for _, guestID := range []int64{guest, 999999} {
		client.Get(fmt.Sprintf("%s?guest=%d", gallery, guestID)).AssertOK().
			AssertProp("search", nil).
			AssertProp("query.guest", nil)
	}
}

func TestAdminsTurnFaceSearchOnAndOff(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, time.December, 18, 10, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	panel := inertiaAdmin(t, client.ActingAs(&admin))

	panel.PostJSON("/admin/events", map[string]any{
		"name": "Party", "starts_at": now, "ends_at": now.Add(time.Hour), "face_search": true,
	}).AssertProp("event.face_search", true)
	event, err := model.Query[models.Event]().WhereEq("name", "Party").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	panel.PutJSON(fmt.Sprintf("/admin/events/%d", event.ID), map[string]any{
		"name": "Party", "starts_at": now, "ends_at": now.Add(time.Hour),
	}).AssertProp("event.face_search", false)
}

func TestAGuestWithNoListedVisitShowsNoFace(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	enableFaceSearch(t, client, assignment.EventID)
	tests.FakeFaces(client,
		[]faces.Face{faceAt(8, fingerprint(1))}, []faces.Face{faceAt(8, fingerprint(1))}, // #1
		[]faces.Face{faceAt(2, fingerprint(0, 1))}, nil, // a turn not finished yet
	)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "r")
	unfinished := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, unfinished, 1, 2)
	_, gallery := galleryOf(t, client)
	seen, waiting := guestAt(t, client, 8), guestAt(t, client, 2)

	client.Get(fmt.Sprintf("%s?guest=%d", gallery, seen)).AssertOK().AssertProp("search.kind", "face")
	client.Get(fmt.Sprintf("%s?guest=%d", gallery, waiting)).AssertOK().AssertProp("search", nil)
	client.GetJSON(fmt.Sprintf("%s/guests/%d/visits", gallery, waiting)).AssertNotFound()

	// Once the gallery has expired, nobody's face shows.
	client.Travel(31 * 24 * time.Hour)
	client.Get(fmt.Sprintf("%s?guest=%d", gallery, seen)).AssertOK().AssertProp("search", nil)
	client.GetJSON(fmt.Sprintf("%s/guests/%d/visits", gallery, seen)).AssertNotFound()
}

func TestResumedOfflineVisitPollsForRequeuedPhotos(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	enableFaceSearch(t, client, assignment.EventID)
	id := uuid.NewV4()
	client.PostJSON("/api/v1/offline-photo-sessions", map[string]any{"session_id": id, "captured_at": client.Now().UTC()}).AssertCreated()
	uploadSessionPhotos(t, client, id, 1, 2)
	client.Travel(25 * time.Hour)
	completeSession(client, id).AssertOK()
	if _, err := model.Query[models.Photo]().WhereEq("photo_session_id", id).Update(client.Context(), db.Values{"recognized_at": nil}); err != nil {
		t.Fatal(err)
	}
	path := "/s/k-" + id.String()
	client.Get(path).AssertOK().AssertProp("faces.recognizing", faces.Available)
	client.Travel(6 * time.Minute)
	completeSession(client, id).AssertOK()
	client.Get(path).AssertOK().AssertProp("faces.recognizing", false)
}

func TestResumedOfflineVisitRestoresExpiredFaces(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	enableFaceSearch(t, client, assignment.EventID)
	tests.FakeFaces(client, []faces.Face{faceAt(2, fingerprint(1))}, nil)
	id := uuid.NewV4()
	client.PostJSON("/api/v1/offline-photo-sessions", map[string]any{"session_id": id, "captured_at": client.Now().UTC()}).AssertCreated()
	uploadSessionPhotos(t, client, id, 1, 2)
	assertFaceData(t, client, 1, 1, 0)
	ctx := client.Context()
	if _, err := model.Query[models.PhotoSession]().WhereEq("id", id).Update(ctx, db.Values{"created_at": client.Now().UTC().Add(-25 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := actions.ForgetExpiredFaces(ctx); err != nil {
		t.Fatal(err)
	}
	assertFaceData(t, client, 0, 0, 0)
	tests.FakeFaces(client, []faces.Face{faceAt(2, fingerprint(1))}, nil)
	completeSession(client, id).AssertOK()
	assertFaceData(t, client, 1, 1, 0)
	completeSession(client, id).AssertOK()
	assertFaceData(t, client, 1, 1, 0)
}
