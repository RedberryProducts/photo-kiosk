package feature_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"math"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/faces"
	"app/models"
	"app/services"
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

// turn takes a booth turn: a session with both photos.
func turn(t *testing.T, client *laraveltest.Client, event int64) uuid.UUID {
	t.Helper()
	session := newSession(t, client, event)
	for position := 1; position <= models.PhotoSessionSize; position++ {
		client.Upload(photoUploadPath, sessionPhotoFields(client, session, position), webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	}

	return session
}

// photoCounts is how many of the event's photos each of its guests is in, most first. It counts face rows,
// so a guest with two faces in one photo, or a photo recognized twice, counts twice and fails the test.
func photoCounts(t *testing.T, client *laraveltest.Client, event int64) []int64 {
	t.Helper()
	counts, err := db.Select[int64](client.Context(), `
		select count(*) from photo_faces
		where event_id = ? and guest_id is not null
		group by guest_id order by 1 desc`, event)
	if err != nil {
		t.Fatal(err)
	}

	return counts
}

// assertRecognized fails unless every photo of the session was recognized or skipped.
func assertRecognized(t *testing.T, client *laraveltest.Client, session uuid.UUID) {
	t.Helper()
	waiting, err := model.Query[models.Photo]().WhereEq("photo_session_id", session).WhereNull("recognized_at").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if waiting != 0 {
		t.Fatalf("%d photos of the session are still waiting to be recognized", waiting)
	}
}

func guestCount(t *testing.T, client *laraveltest.Client) int {
	t.Helper()
	count, err := model.Query[models.Guest]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func assertPhotoCounts(t *testing.T, client *laraveltest.Client, event int64, want ...int64) {
	t.Helper()
	got := photoCounts(t, client, event)
	if len(got) != len(want) {
		t.Fatalf("photo counts %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("photo counts %v, want %v", got, want)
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
	assertPhotoCounts(t, client, event.ID, 2, 1)
}

func TestRecognizingAPhotoTwiceCountsItOnce(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1))}, []faces.Face{clearFace(fingerprint(1))})
	fields := photoUploadFields(client, event.ID)

	for range 2 {
		client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 64, 48)).AssertOK()
	}

	assertPhotoCounts(t, client, event.ID, 1)
}

func TestTwoFacesInOnePhotoAreTwoGuests(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, []faces.Face{clearFace(fingerprint(1)), clearFace(fingerprint(1, 0.2))})

	uploadPhotos(t, client, event.ID, 1)

	if got := guestCount(t, client); got != 2 {
		t.Fatalf("%d guests, want 2", got)
	}
	assertPhotoCounts(t, client, event.ID, 1, 1)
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
	assertPhotoCounts(t, client, event.ID, 2)
}

func TestTwoPoorFacesThatAgreeMakeAGuest(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client,
		[]faces.Face{{Embedding: fingerprint(1, 0.3), Score: 0.9, Quality: "blurry"}},
		[]faces.Face{{Embedding: fingerprint(1, 0.35), Score: 0.9, Quality: "turned"}},
	)

	uploadPhotos(t, client, event.ID, 2)

	assertPhotoCounts(t, client, event.ID, 2)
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

	assertPhotoCounts(t, client, event.ID, 3)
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

	ids, err := db.Select[int64](client.Context(), "select id from guests order by id")
	if err != nil {
		t.Fatal(err)
	}

	uploadPhotos(t, client, event.ID, 1)
	if got := guestCount(t, client); got != 1 {
		t.Fatalf("%d guests after the bridging photo, want 1", got)
	}
	assertPhotoCounts(t, client, event.ID, 3)

	// A link to the guest who was merged away leads to the one who stayed.
	enableFaceSearch(t, client, event.ID)
	if _, err := db.Exec(client.Context(), "update events set slug = 'party' where id = ?", event.ID); err != nil {
		t.Fatal(err)
	}
	client.Get(fmt.Sprintf("/gallery/party?guest=%d&until=1", ids[1])).
		AssertRedirect(fmt.Sprintf("/gallery/party?guest=%d&until=1", ids[0]))
}

func TestPhotosLeftUnrecognizedAreQueuedAgain(t *testing.T) {
	if !faces.Available {
		t.Skip("this build can't recognize faces")
	}
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	uploadPhotos(t, client, event.ID, 2)
	if _, err := db.Exec(client.Context(), "update photos set recognized_at = null where id = (select min(id) from photos)"); err != nil {
		t.Fatal(err)
	}

	if ids, err := actions.TakeUnrecognizedPhotos(client.Context(), 10); err != nil || len(ids) != 0 {
		t.Fatalf("queued %v, %v; a photo may still be waiting its turn", ids, err)
	}

	client.Travel(31 * time.Minute)

	ids, err := actions.TakeUnrecognizedPhotos(client.Context(), 10)
	if err != nil || len(ids) != 1 {
		t.Fatalf("queued %v, %v, want the unrecognized photo", ids, err)
	}
	// A try the queue never received doesn't count.
	if err := actions.GiveBackRequeues(client.Context(), ids); err != nil {
		t.Fatal(err)
	}

	// A photo that never gets recognized is given up on after three tries.
	for range 3 {
		client.Travel(15 * time.Minute)
		if ids, err := actions.TakeUnrecognizedPhotos(client.Context(), 10); err != nil || len(ids) != 1 {
			t.Fatalf("queued %v, %v, want the unrecognized photo again", ids, err)
		}
	}
	client.Travel(15 * time.Minute)
	if ids, err := actions.TakeUnrecognizedPhotos(client.Context(), 10); err != nil || len(ids) != 0 {
		t.Fatalf("queued %v, %v after three tries", ids, err)
	}
}

func TestATryWithoutTheRecognizerDoesntCount(t *testing.T) {
	if !faces.Available {
		t.Skip("this build can't recognize faces")
	}
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	uploadPhotos(t, client, event.ID, 1)
	if _, err := db.Exec(client.Context(), "update photos set recognized_at = null"); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	ids, err := actions.TakeUnrecognizedPhotos(client.Context(), 10)
	if err != nil || len(ids) != 1 {
		t.Fatalf("queued %v, %v, want the unrecognized photo", ids, err)
	}

	// The models went missing.
	services.From(client.Context()).Faces = func() (faces.Finder, error) { return nil, errors.New("no models") }
	if err := actions.RecognizeFaces(client.Context(), ids[0]); err == nil {
		t.Fatal("recognized a photo without a recognizer")
	}

	tries, err := db.SelectOne[int](client.Context(), "select recognition_requeues from photos where id = ?", ids[0])
	if err != nil || tries != 0 {
		t.Fatalf("the photo has used %d, %v of its tries, want none", tries, err)
	}
}

func TestAPhotoWhoseFileIsGoneIsNotRecognizedAgain(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	tests.FakeFaces(client, nil)
	uploadPhotos(t, client, event.ID, 1)
	photo, err := model.Query[models.Photo]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update photos set recognized_at = null where id = ?", photo.ID); err != nil {
		t.Fatal(err)
	}
	if err := storage.Delete(client.Context(), photo.StoragePath); err != nil {
		t.Fatal(err)
	}

	if err := actions.RecognizeFaces(client.Context(), photo.ID); err != nil {
		t.Fatalf("recognizing a photo without its file: %v", err)
	}
	client.Travel(31 * time.Minute)
	if ids, err := actions.TakeUnrecognizedPhotos(client.Context(), 10); err != nil || len(ids) != 0 {
		t.Fatalf("queued %v, %v; the photo can never be recognized", ids, err)
	}
}

func TestBothPhotosOfATurnAreRecognized(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	me := clearFace(fingerprint(1))
	tests.FakeFaces(client, []faces.Face{me}, []faces.Face{me})

	turn(t, client, event.ID)

	assertPhotoCounts(t, client, event.ID, 2)
}

func TestAGuestCountsOncePerPhotoTheyAreIn(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	me := clearFace(fingerprint(1))
	// One photo with the guest and one without, then two with them...
	tests.FakeFaces(client, []faces.Face{me}, nil, []faces.Face{me}, []faces.Face{me})

	uploadPhotos(t, client, event.ID, 2)
	assertPhotoCounts(t, client, event.ID, 1)

	uploadPhotos(t, client, event.ID, 2)
	assertPhotoCounts(t, client, event.ID, 3)
}

// hugePNG is a real photo just over the 16 megapixels faces are looked for in. It is one colour, so it stays small.
func hugePNG() []byte {
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewGray(image.Rect(0, 0, 4000, 4001))); err != nil {
		panic(err)
	}
	return out.Bytes()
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

	uploadSessionPhoto(client, session, 2, webtest.File{Field: "photo", Name: "huge.png", Content: hugePNG()}).AssertOK()

	if got := guestCount(t, client); got != 0 {
		t.Fatalf("an oversized photo made %d guests", got)
	}
	assertRecognized(t, client, session)
}

func TestAPhotoThatWillNotDecodeIsSkipped(t *testing.T) {
	client, event := kioskAtEvent(t, laraveltest.FakeDisk())
	session := newSession(t, client, event.ID)

	uploadSessionPhoto(client, session, 2, webtest.File{Field: "photo", Name: "broken.png", Content: pngHeader(40, 30)}).AssertOK()

	// Trying again can't mend the file, so it isn't left waiting...
	assertRecognized(t, client, session)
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
	assertPhotoCounts(t, client, event.ID, 2)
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
	assertPhotoCounts(t, client, event.ID, int64(3*faces.MaxEmbeddings+4))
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

	assertPhotoCounts(t, client, event.ID, 2)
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

	assertPhotoCounts(t, client, event.ID, 2, 2)
}
