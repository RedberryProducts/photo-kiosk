package feature_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/faces"
	"app/models"
	"app/tests"
)

// fingerprint builds a unit embedding from its first few components.
func fingerprint(components ...float64) []float32 {
	v := make([]float32, 512)
	var sum float64
	for _, c := range components {
		sum += c * c
	}
	for i, c := range components {
		v[i] = float32(c / math.Sqrt(sum))
	}

	return v
}

func clearFace(embedding []float32) faces.Face {
	return faces.Face{Embedding: embedding, Score: 0.9}
}

func uploadPhotos(t *testing.T, client *laraveltest.Client, event int64, count int) {
	t.Helper()
	for range count {
		client.Upload(photoUploadPath, photoUploadFields(client, event), webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	}
}

// turnAt takes a booth turn whose photos were captured at the given time: a session with both photos, of which the
// leaderboard counts the posed second one.
func turnAt(t *testing.T, client *laraveltest.Client, event int64, capturedAt time.Time) uuid.UUID {
	t.Helper()
	session := newSession(t, client, event)
	for position := 1; position <= models.PhotoSessionSize; position++ {
		fields := sessionPhotoFields(client, session, position)
		fields.Set("captured_at", capturedAt.UTC().Format(time.RFC3339))
		client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	}

	return session
}

func turn(t *testing.T, client *laraveltest.Client, event int64) uuid.UUID {
	t.Helper()
	return turnAt(t, client, event, client.Now().Add(-time.Minute))
}

// boardPath is where a kiosk reads the leaderboard for one of its turns.
func boardPath(session uuid.UUID) string {
	return photoSessionsPath + "/" + session.String() + "/leaderboard"
}

func leaderboard(t *testing.T, client *laraveltest.Client, event int64) []int64 {
	t.Helper()
	entries, err := actions.Leaderboard(client.Context(), event, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	var photos []int64
	for _, e := range entries {
		photos = append(photos, e.Photos)
	}

	return photos
}

func guestCount(t *testing.T, client *laraveltest.Client) int {
	t.Helper()
	count, err := model.Query[models.Guest]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func assertLeaderboard(t *testing.T, client *laraveltest.Client, event int64, want ...int64) {
	t.Helper()
	got := leaderboard(t, client, event)
	if len(got) != len(want) {
		t.Fatalf("leaderboard %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("leaderboard %v, want %v", got, want)
		}
	}
}

func TestAGuestIsRecognizedAcrossPhotos(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0.9, 0.3)), clearFace(fingerprint(0, 1))},
	)

	uploadPhotos(t, client, event.ID, 2)

	if got := guestCount(t, client); got != 2 {
		t.Fatalf("%d guests, want 2", got)
	}
	assertLeaderboard(t, client, event.ID, 2, 1)
}

func TestRecognizingAPhotoTwiceCountsItOnce(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, []faces.Face{clearFace(fingerprint(1))})
	fields := photoUploadFields(client, event.ID)

	for range 2 {
		client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	}

	assertLeaderboard(t, client, event.ID, 1)
}

func TestTwoFacesInOnePhotoAreTwoGuests(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1)), clearFace(fingerprint(1, 0.2))})

	uploadPhotos(t, client, event.ID, 1)

	if got := guestCount(t, client); got != 2 {
		t.Fatalf("%d guests, want 2", got)
	}
	assertLeaderboard(t, client, event.ID, 1, 1)
}

func TestAPoorFaceWaitsForItsGuest(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	blurry := faces.Face{Embedding: fingerprint(1, 0.3), Score: 0.9, Quality: "blurry"}
	tests.FakeFaces(client, []faces.Face{blurry}, []faces.Face{clearFace(fingerprint(1))})

	uploadPhotos(t, client, event.ID, 1)
	if got := guestCount(t, client); got != 0 {
		t.Fatalf("a blurry face made %d guests", got)
	}

	uploadPhotos(t, client, event.ID, 1)
	assertLeaderboard(t, client, event.ID, 2)
}

func TestTwoPoorFacesThatAgreeMakeAGuest(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1, 0.3), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{{Embedding: fingerprint(1, 0.35), Score: 0.9, Quality: "turned"}},
	)

	uploadPhotos(t, client, event.ID, 2)

	assertLeaderboard(t, client, event.ID, 2)
}

func TestAPoorFaceJoinsTheGuestTwoOthersMake(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	// The first two don't match each other; the third matches both...
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{{Embedding: fingerprint(0, 1), Score: 0.9, Quality: "turned"}},
		[]faces.Face{{Embedding: fingerprint(1, 1), Score: 0.9, Quality: "blurry"}},
	)

	uploadPhotos(t, client, event.ID, 3)

	assertLeaderboard(t, client, event.ID, 3)
}

func TestTwoPoorFacesOfDifferentPeopleKeepWaiting(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{{Embedding: fingerprint(0, 1), Score: 0.9, Quality: "turned"}},
	)

	uploadPhotos(t, client, event.ID, 2)

	if got := guestCount(t, client); got != 0 {
		t.Fatalf("two poor faces of different people made %d guests", got)
	}
}

func TestTwoGuestsWhoProveToBeOnePersonAreMerged(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
		[]faces.Face{clearFace(fingerprint(1, 1))},
	)

	uploadPhotos(t, client, event.ID, 2)
	if got := guestCount(t, client); got != 2 {
		t.Fatalf("%d guests before the bridging photo, want 2", got)
	}

	uploadPhotos(t, client, event.ID, 1)
	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests after the bridging photo, want 1", got)
	}
	assertLeaderboard(t, client, event.ID, 3)
}

func TestTheKioskGetsTheTopFiveAndTheGuestsOfItsTurn(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	var photos [][]faces.Face
	for i := range 6 {
		// Guest i+1 is in 6-i photos, so guest 6 is sixth...
		for range 6 - i {
			embedding := make([]float64, i+1)
			embedding[i] = 1
			photos = append(photos, []faces.Face{clearFace(fingerprint(embedding...))})
		}
	}
	tests.FakeFaces(client, photos...)
	uploadPhotos(t, client, event.ID, len(photos)-1)
	last := turn(t, client, event.ID)

	client.GetJSON(boardPath(last)).AssertOK().
		AssertJSONCount("data", 5).
		AssertJSONPath("total", 6).
		AssertJSONPath("data.0.rank", 1).
		AssertJSONPath("data.0.photos", 6).
		AssertJSONCount("in_photos", 1).
		AssertJSONPath("in_photos.0.rank", 6).
		AssertJSONPath("in_photos.0.photos", 1)
}

func TestOfTiedGuestsTheOnePhotographedLastRanksHigher(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
	)
	uploadPhotos(t, client, event.ID, 1)
	// Taken half an hour after the first, so capture time breaks the tie, not upload order...
	last := turnAt(t, client, event.ID, client.Now().Add(-30*time.Minute))

	client.GetJSON(boardPath(last)).AssertOK().
		AssertJSONPath("in_photos.0.rank", 1)
}

func TestTheKioskPagesThroughTheWholeLeaderboard(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	var photos [][]faces.Face
	for i := range 12 {
		embedding := make([]float64, i+1)
		embedding[i] = 1
		photos = append(photos, []faces.Face{clearFace(fingerprint(embedding...))})
	}
	tests.FakeFaces(client, photos...)
	uploadPhotos(t, client, event.ID, len(photos)-1)
	last := turn(t, client, event.ID)

	client.GetJSON(boardPath(last)+"?offset=10&limit=10").AssertOK().
		AssertJSONPath("total", 12).
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.rank", 11).
		AssertJSONPath("data.1.rank", 12)
}

func TestATurnNobodyWasRecognizedInShowsTheBoardWithoutThem(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, nil)
	uploadPhotos(t, client, event.ID, 1)

	session := turn(t, client, event.ID)

	client.GetJSON(boardPath(session)).AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONCount("in_photos", 0).
		AssertJSONPath("waiting", 0)
}

func TestOnlyATurnsPosedPhotoCounts(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	me := clearFace(fingerprint(1))
	tests.FakeFaces(client, []faces.Face{me}, []faces.Face{me})

	session := turn(t, client, event.ID)

	assertLeaderboard(t, client, event.ID, 1)
	client.GetJSON(boardPath(session)).AssertOK().
		AssertJSONPath("in_photos.0.photos", 1).
		AssertJSONPath("waiting", 0)
}

func TestTheBoardOfASessionThatDoesNotExistIsNotFound(t *testing.T) {
	client, _ := kioskAtEvent(t)

	client.GetJSON(boardPath(uuid.NewV4())).AssertNotFound()
}

func TestAnyoneCanSeeTheLeaderboard(t *testing.T) {
	kiosk, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(kiosk, []faces.Face{clearFace(fingerprint(1))})
	uploadPhotos(t, kiosk, event.ID, 1)

	// The page doesn't look at who asks, so a kiosk sees what anyone sees...
	kiosk.Get(fmt.Sprintf("/events/%d/leaderboard", event.ID)).AssertOK().
		AssertInertia("Leaderboard").
		AssertProp("guests.0.photos", 1)
}

func TestTheLeaderboardOfAnEventThatDoesNotExistIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/events/7/leaderboard").AssertNotFound()
}

func TestOnlyKiosksReadTheLeaderboardAPI(t *testing.T) {
	client := tests.New(t)

	client.GetJSON(boardPath(uuid.NewV4())).AssertUnauthorized()
}

func TestThePublicLeaderboardNeverAnswersWithAKiosksTurn(t *testing.T) {
	kiosk, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(kiosk, []faces.Face{clearFace(fingerprint(1))})
	session := turn(t, kiosk, event.ID)

	// ...and asking it for JSON gets nothing more than the page.
	response := kiosk.GetJSON(fmt.Sprintf("/events/%d/leaderboard?session=%s", event.ID, session))

	for _, leak := range []string{"in_photos", "waiting"} {
		if strings.Contains(response.Body, leak) {
			t.Fatalf("the public leaderboard answered with %q: %s", leak, response.Body)
		}
	}
}

func TestAKioskReadsOnlyTheBoardsOfItsOwnTurns(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	session := turn(t, client, event.ID)

	client.GetJSON(boardPath(session)).AssertOK()
	newSecondKiosk(t, client, event.ID).GetJSON(boardPath(session)).AssertForbidden()
}

func TestATurnsBoardStillShowsWhenTheKioskLeavesTheEvent(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	session := turn(t, client, event.ID)
	if _, err := model.Query[models.KioskAssignment]().Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(boardPath(session)).AssertOK()
}

func TestAGuestCountsOncePerPhotoTheyAreIn(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	me := clearFace(fingerprint(1))
	// One photo with the guest and one without, then two with them...
	tests.FakeFaces(client, []faces.Face{me}, nil, []faces.Face{me}, []faces.Face{me})

	uploadPhotos(t, client, event.ID, 2)
	assertLeaderboard(t, client, event.ID, 1)

	uploadPhotos(t, client, event.ID, 2)
	assertLeaderboard(t, client, event.ID, 3)
}

func TestTheKioskLearnsWhichOfItsPhotosAreStillWaiting(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk(), laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	session := turn(t, client, event.ID)
	path := boardPath(session)

	// The first photo is never recognized, so only the posed one waits...
	client.GetJSON(path).AssertOK().AssertJSONPath("waiting", 1)

	photo, err := model.Query[models.Photo]().
		WhereEq("photo_session_id", session).
		WhereEq("position", models.LeaderboardPosition).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.RecognizeFaces(client.Context(), photo.ID); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(path).AssertOK().AssertJSONPath("waiting", 0)
}

func TestAPhotoKeptOffTheLeaderboardIsNotRecognized(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	me := clearFace(fingerprint(1))
	tests.FakeFaces(client, []faces.Face{me}, []faces.Face{me})
	fields := photoUploadFields(client, event.ID)
	fields.Set("leaderboard", "false")

	client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	if got := guestCount(t, client); got != 0 {
		t.Fatalf("a photo kept off the leaderboard made %d guests", got)
	}

	uploadPhotos(t, client, event.ID, 1)
	assertLeaderboard(t, client, event.ID, 1)
}

// hugePNG is a tiny file whose header claims a 30000×30000 picture.
func hugePNG() []byte {
	return pngHeader(30000, 30000)
}

// pngHeader is a PNG with a header and no pixels: it passes for a picture
// of the given size until it is decoded.
func pngHeader(width, height uint32) []byte {
	chunk := func(kind string, data []byte) []byte {
		var out bytes.Buffer
		binary.Write(&out, binary.BigEndian, uint32(len(data)))
		out.WriteString(kind)
		out.Write(data)
		binary.Write(&out, binary.BigEndian, crc32.ChecksumIEEE(append([]byte(kind), data...)))
		return out.Bytes()
	}
	header := make([]byte, 13)
	binary.BigEndian.PutUint32(header[0:], width)
	binary.BigEndian.PutUint32(header[4:], height)
	header[8], header[9] = 8, 2 // 8-bit RGB

	var png bytes.Buffer
	png.WriteString("\x89PNG\r\n\x1a\n")
	png.Write(chunk("IHDR", header))
	png.Write(chunk("IEND", nil))
	return png.Bytes()
}

func TestAPhotoTooBigToDecodeIsSkipped(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))})
	session := newSession(t, client, event.ID)

	uploadSessionPhoto(client, session, models.LeaderboardPosition, webtest.File{Field: "photo", Name: "huge.png", Content: hugePNG()}).AssertOK()

	if got := guestCount(t, client); got != 0 {
		t.Fatalf("an oversized photo made %d guests", got)
	}
	client.GetJSON(boardPath(session)).AssertOK().
		AssertJSONPath("waiting", 0)
}

func TestAPhotoThatWillNotDecodeIsSkipped(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	session := newSession(t, client, event.ID)

	uploadSessionPhoto(client, session, models.LeaderboardPosition, webtest.File{Field: "photo", Name: "broken.png", Content: pngHeader(40, 30)}).AssertOK()

	// Trying again can't mend the file, so the turn isn't left waiting for it...
	client.GetJSON(boardPath(session)).AssertOK().
		AssertJSONPath("waiting", 0)
}

func TestOfTiedGuestsTheOneCapturedLastRanksHigher(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
	)
	first := turnAt(t, client, event.ID, client.Now().Add(-time.Hour))
	// Uploaded later, but taken earlier: a kiosk catching up after losing its connection...
	turnAt(t, client, event.ID, client.Now().Add(-3*time.Hour))

	client.GetJSON(boardPath(first)).AssertOK().
		AssertJSONPath("in_photos.0.rank", 1)
}

func TestAPoorFaceJoinsANewGuestBeforePairingWithAnother(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1, 0.3), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{clearFace(fingerprint(1)), {Embedding: fingerprint(1, 0.6), Score: 0.9, Quality: "turned"}},
	)

	uploadPhotos(t, client, event.ID, 2)

	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests, want the one the waiting face belongs to", got)
	}
	assertLeaderboard(t, client, event.ID, 2)
}

func TestOneBridgingPhotoMergesEveryDuplicate(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
		[]faces.Face{clearFace(fingerprint(0, 0, 1))},
		[]faces.Face{clearFace(fingerprint(1, 1, 1))},
	)

	uploadPhotos(t, client, event.ID, 3)
	if got := guestCount(t, client); got != 3 {
		t.Fatalf("%d guests before the bridging photo, want 3", got)
	}

	uploadPhotos(t, client, event.ID, 1)
	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests after the bridging photo, want 1", got)
	}
}

func TestOneBridgingPhotoMergesEveryDuplicateEvenWithFullGalleries(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	var photos [][]faces.Face
	for _, person := range [][]float64{{1}, {0, 1}, {0, 0, 1}} {
		for range faces.MaxEmbeddings {
			photos = append(photos, []faces.Face{clearFace(fingerprint(person...))})
		}
	}
	// Closest to the first guest, so the face joins them, the oldest...
	photos = append(photos, []faces.Face{clearFace(fingerprint(1.2, 1, 1))})
	// ...then each of the three again: one gallery still knows them all.
	photos = append(photos,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
		[]faces.Face{clearFace(fingerprint(0, 0, 1))},
	)
	tests.FakeFaces(client, photos...)

	uploadPhotos(t, client, event.ID, 3*faces.MaxEmbeddings)
	if got := guestCount(t, client); got != 3 {
		t.Fatalf("%d guests before the bridging photo, want 3", got)
	}

	uploadPhotos(t, client, event.ID, 1)
	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests after the bridging photo, want 1", got)
	}
	merged, err := model.Query[models.Guest]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	bridge := fingerprint(1.2, 1, 1)
	if last := merged.Embeddings.V[len(merged.Embeddings.V)-1]; faces.Similarity(last, bridge) < 0.999 {
		t.Fatal("the merged gallery lost the fingerprint that linked the guests, or it isn't the newest")
	}

	uploadPhotos(t, client, event.ID, 3)
	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests after another photo of each, want 1", got)
	}
	assertLeaderboard(t, client, event.ID, int64(3*faces.MaxEmbeddings+4))
	guest, err := model.Query[models.Guest]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := len(guest.Embeddings.V); got > faces.MaxEmbeddings {
		t.Fatalf("the merged guest keeps %d fingerprints, want at most %d", got, faces.MaxEmbeddings)
	}
	if len(guest.Thumbnail) == 0 {
		t.Fatal("the merged guest lost their thumbnail")
	}
}

func TestTwoWaitingFacesOfOnePhotoNeverJoinOneGuest(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{
			{Embedding: fingerprint(1, 0.3), Score: 0.9, Quality: "blurry"},
			{Embedding: fingerprint(1, 0.35), Score: 0.9, Quality: "turned"},
		},
		[]faces.Face{clearFace(fingerprint(1))},
	)

	uploadPhotos(t, client, event.ID, 2)

	assertLeaderboard(t, client, event.ID, 2)
}

func TestWaitingFacesOfOnePhotoGoToTheGuestsTheyMatchBest(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		// Two poor faces: the first is 0.70 like A and 0.60 like B, the second 0.90 like A and nothing like B...
		[]faces.Face{
			{Embedding: fingerprint(0.7, 0.6, 0, 0.387), Score: 0.9, Quality: "blurry"},
			{Embedding: fingerprint(0.9, 0, 0.436), Score: 0.9, Quality: "turned"},
		},
		[]faces.Face{clearFace(fingerprint(1)), clearFace(fingerprint(0, 1))},
	)

	uploadPhotos(t, client, event.ID, 2)

	assertLeaderboard(t, client, event.ID, 2, 2)
}
