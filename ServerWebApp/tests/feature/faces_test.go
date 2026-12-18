package feature_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"math"
	"net/url"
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

func uploadPhotos(t *testing.T, client *laraveltest.Client, count int) {
	t.Helper()
	for range count {
		client.Upload(photoUploadPath, photoUploadFields(client), webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	}
}

func leaderboard(t *testing.T, client *laraveltest.Client) []int64 {
	t.Helper()
	entries, err := actions.Leaderboard(client.Context(), 7, 0, 100)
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

func assertLeaderboard(t *testing.T, client *laraveltest.Client, want ...int64) {
	t.Helper()
	got := leaderboard(t, client)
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
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0.9, 0.3)), clearFace(fingerprint(0, 1))},
	)

	uploadPhotos(t, client, 2)

	if got := guestCount(t, client); got != 2 {
		t.Fatalf("%d guests, want 2", got)
	}
	assertLeaderboard(t, client, 2, 1)
}

func TestRecognizingAPhotoTwiceCountsItOnce(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, []faces.Face{clearFace(fingerprint(1))})
	fields := photoUploadFields(client)

	for range 2 {
		client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	}

	assertLeaderboard(t, client, 1)
}

func TestTwoFacesInOnePhotoAreTwoGuests(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1)), clearFace(fingerprint(1, 0.2))})

	uploadPhotos(t, client, 1)

	if got := guestCount(t, client); got != 2 {
		t.Fatalf("%d guests, want 2", got)
	}
	assertLeaderboard(t, client, 1, 1)
}

func TestAPoorFaceWaitsForItsGuest(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	blurry := faces.Face{Embedding: fingerprint(1, 0.3), Score: 0.9, Quality: "blurry"}
	tests.FakeFaces(client, []faces.Face{blurry}, []faces.Face{clearFace(fingerprint(1))})

	uploadPhotos(t, client, 1)
	if got := guestCount(t, client); got != 0 {
		t.Fatalf("a blurry face made %d guests", got)
	}

	uploadPhotos(t, client, 1)
	assertLeaderboard(t, client, 2)
}

func TestTwoPoorFacesThatAgreeMakeAGuest(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1, 0.3), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{{Embedding: fingerprint(1, 0.35), Score: 0.9, Quality: "turned"}},
	)

	uploadPhotos(t, client, 2)

	assertLeaderboard(t, client, 2)
}

func TestAPoorFaceJoinsTheGuestTwoOthersMake(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	// The first two don't match each other; the third matches both...
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{{Embedding: fingerprint(0, 1), Score: 0.9, Quality: "turned"}},
		[]faces.Face{{Embedding: fingerprint(1, 1), Score: 0.9, Quality: "blurry"}},
	)

	uploadPhotos(t, client, 3)

	assertLeaderboard(t, client, 3)
}

func TestTwoPoorFacesOfDifferentPeopleKeepWaiting(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{{Embedding: fingerprint(0, 1), Score: 0.9, Quality: "turned"}},
	)

	uploadPhotos(t, client, 2)

	if got := guestCount(t, client); got != 0 {
		t.Fatalf("two poor faces of different people made %d guests", got)
	}
}

func TestTwoGuestsWhoProveToBeOnePersonAreMerged(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
		[]faces.Face{clearFace(fingerprint(1, 1))},
	)

	uploadPhotos(t, client, 2)
	if got := guestCount(t, client); got != 2 {
		t.Fatalf("%d guests before the bridging photo, want 2", got)
	}

	uploadPhotos(t, client, 1)
	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests after the bridging photo, want 1", got)
	}
	assertLeaderboard(t, client, 3)
}

func TestTheKioskGetsTheTopFiveAndTheGuestsOfItsTurn(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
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
	var last url.Values
	for range photos {
		last = photoUploadFields(client)
		client.Upload(photoUploadPath, last, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	}

	client.GetJSON("/api/v1/events/7/leaderboard?photos=not-a-uuid,"+last.Get("client_photo_id")).AssertOK().
		AssertJSONCount("data", 5).
		AssertJSONPath("total", 6).
		AssertJSONPath("data.0.rank", 1).
		AssertJSONPath("data.0.photos", 6).
		AssertJSONCount("in_photos", 1).
		AssertJSONPath("in_photos.0.rank", 6).
		AssertJSONPath("in_photos.0.photos", 1)
}

func TestOfTiedGuestsTheOnePhotographedLastRanksHigher(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
	)
	uploadPhotos(t, client, 1)
	last := photoUploadFields(client)
	client.Upload(photoUploadPath, last, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()

	client.GetJSON("/api/v1/events/7/leaderboard?photos="+last.Get("client_photo_id")).AssertOK().
		AssertJSONPath("in_photos.0.rank", 1)
}

func TestTheKioskPagesThroughTheWholeLeaderboard(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	var photos [][]faces.Face
	for i := range 12 {
		embedding := make([]float64, i+1)
		embedding[i] = 1
		photos = append(photos, []faces.Face{clearFace(fingerprint(embedding...))})
	}
	tests.FakeFaces(client, photos...)
	uploadPhotos(t, client, len(photos))

	client.GetJSON("/api/v1/events/7/leaderboard?offset=10&limit=10").AssertOK().
		AssertJSONPath("total", 12).
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.rank", 11).
		AssertJSONPath("data.1.rank", 12)
}

func TestTheLeaderboardIgnoresPhotoIDsItDoesNotKnow(t *testing.T) {
	client := asKiosk(t)

	client.GetJSON("/api/v1/events/7/leaderboard?photos=not-a-uuid,"+uuid.NewV4().String()).AssertOK().
		AssertJSONCount("in_photos", 0)
}

func TestAnyoneCanSeeTheLeaderboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/events/7/leaderboard").AssertOK().AssertInertia("Leaderboard")
}

func TestOnlyKiosksReadTheLeaderboardAPI(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/events/7/leaderboard").AssertUnauthorized()
}

func TestAGuestCountsOncePerPhotoTheyAreIn(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	me := clearFace(fingerprint(1))
	// A turn where the guest stepped out of the second photo, then a turn they are in both photos of...
	tests.FakeFaces(client, []faces.Face{me}, nil, []faces.Face{me}, []faces.Face{me})

	uploadPhotos(t, client, 2)
	assertLeaderboard(t, client, 1)

	uploadPhotos(t, client, 2)
	assertLeaderboard(t, client, 3)
}

func TestTheKioskLearnsWhichOfItsPhotosAreStillWaiting(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk(), laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	fields := photoUploadFields(client)
	client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	path := "/api/v1/events/7/leaderboard?photos=" + fields.Get("client_photo_id")

	client.GetJSON(path).AssertOK().AssertJSONPath("waiting", 1)

	photo, err := model.Query[models.Photo]().WhereEq("client_photo_id", fields.Get("client_photo_id")).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.RecognizeFaces(client.Context(), photo.ID); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(path).AssertOK().AssertJSONPath("waiting", 0)
}

func TestAPhotoKeptOffTheLeaderboardIsNotRecognized(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	me := clearFace(fingerprint(1))
	tests.FakeFaces(client, []faces.Face{me}, []faces.Face{me})
	fields := photoUploadFields(client)
	fields.Set("leaderboard", "false")

	client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	if got := guestCount(t, client); got != 0 {
		t.Fatalf("a photo kept off the leaderboard made %d guests", got)
	}

	uploadPhotos(t, client, 1)
	assertLeaderboard(t, client, 1)
}

// hugePNG is a tiny file whose header claims a 30000×30000 picture.
func hugePNG() []byte {
	chunk := func(kind string, data []byte) []byte {
		var out bytes.Buffer
		binary.Write(&out, binary.BigEndian, uint32(len(data)))
		out.WriteString(kind)
		out.Write(data)
		binary.Write(&out, binary.BigEndian, crc32.ChecksumIEEE(append([]byte(kind), data...)))
		return out.Bytes()
	}
	header := make([]byte, 13)
	binary.BigEndian.PutUint32(header[0:], 30000)
	binary.BigEndian.PutUint32(header[4:], 30000)
	header[8], header[9] = 8, 2 // 8-bit RGB

	var png bytes.Buffer
	png.WriteString("\x89PNG\r\n\x1a\n")
	png.Write(chunk("IHDR", header))
	png.Write(chunk("IEND", nil))
	return png.Bytes()
}

func TestAPhotoTooBigToDecodeIsSkipped(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))})
	fields := photoUploadFields(client)

	client.Upload(photoUploadPath, fields, webtest.File{Field: "photo", Name: "huge.png", Content: hugePNG()}).AssertOK()

	if got := guestCount(t, client); got != 0 {
		t.Fatalf("an oversized photo made %d guests", got)
	}
	client.GetJSON("/api/v1/events/7/leaderboard?photos="+fields.Get("client_photo_id")).AssertOK().
		AssertJSONPath("waiting", 0)
}

func TestOfTiedGuestsTheOneCapturedLastRanksHigher(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
	)
	first := photoUploadFields(client)
	client.Upload(photoUploadPath, first, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	// Uploaded later, but taken earlier: a kiosk catching up after losing its connection...
	late := photoUploadFields(client)
	late.Set("captured_at", client.Now().UTC().Add(-3*time.Hour).Format(time.RFC3339))
	client.Upload(photoUploadPath, late, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()

	client.GetJSON("/api/v1/events/7/leaderboard?photos="+first.Get("client_photo_id")).AssertOK().
		AssertJSONPath("in_photos.0.rank", 1)
}

func TestAPoorFaceJoinsANewGuestBeforePairingWithAnother(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1, 0.3), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{clearFace(fingerprint(1)), {Embedding: fingerprint(1, 0.6), Score: 0.9, Quality: "turned"}},
	)

	uploadPhotos(t, client, 2)

	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests, want the one the waiting face belongs to", got)
	}
	assertLeaderboard(t, client, 2)
}

func TestOneBridgingPhotoMergesEveryDuplicate(t *testing.T) {
	client := asKiosk(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{clearFace(fingerprint(1))},
		[]faces.Face{clearFace(fingerprint(0, 1))},
		[]faces.Face{clearFace(fingerprint(0, 0, 1))},
		[]faces.Face{clearFace(fingerprint(1, 1, 1))},
	)

	uploadPhotos(t, client, 3)
	if got := guestCount(t, client); got != 3 {
		t.Fatalf("%d guests before the bridging photo, want 3", got)
	}

	uploadPhotos(t, client, 1)
	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests after the bridging photo, want 1", got)
	}
}
