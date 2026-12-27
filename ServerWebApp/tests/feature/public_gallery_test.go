package feature_test

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/tests"
)

// visitAt completes a visit whose photos were captured at the given time, with a roast, and returns its number.
func visitAt(t *testing.T, client *laraveltest.Client, eventID int64, capturedAt time.Time, roast string) int {
	t.Helper()
	session := newSession(t, client, eventID)
	uploadSessionPhotos(t, client, session, 1, 2)
	done := completeSessionWithRoast(client, session, roast).AssertOK().JSON[struct {
		ReportNumber int `json:"report_number"`
	}]()
	setCapturedAt(t, client, session, capturedAt)

	return done.ReportNumber
}

func setCapturedAt(t *testing.T, client *laraveltest.Client, session uuid.UUID, at time.Time) {
	t.Helper()
	if _, err := model.Query[models.Photo]().WhereEq("photo_session_id", session).
		Update(client.Context(), db.Values{"captured_at": at.UTC()}); err != nil {
		t.Fatal(err)
	}
}

// tbilisi is a local time at the party, which is 4 hours ahead of UTC.
func tbilisi(t *testing.T, client *laraveltest.Client, hour, minute int) time.Time {
	t.Helper()
	now := client.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), hour-4, minute, 0, 0, time.UTC).Add(-24 * time.Hour)
}

func galleryOf(t *testing.T, client *laraveltest.Client) (models.Event, string) {
	t.Helper()
	event, err := model.Query[models.Event]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return event, "/gallery/" + event.Slug
}

func TestTheGalleryShowsEveryVisitNewestFirst(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 23, 10), "You said you’d come.\nWe saved you a seat.\nIt’s wearing a coat now.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 23, 48), "You booked a meeting.\nAbout fewer meetings.\nEvery Monday.")
	_, gallery := galleryOf(t, client)

	client.Get(gallery).AssertOK().
		AssertInertia("PublicGallery").
		AssertProp("total", 2).
		AssertProp("pages", 1).
		AssertProp("visits.0.number", "0002").
		AssertProp("visits.0.time", "23:48").
		AssertProp("visits.0.roast", []string{"You booked a meeting.", "About fewer meetings.", "Every Monday."}).
		AssertProp("visits.1.number", "0001").
		AssertProp("hours", []int{23}).
		AssertProp("search", nil)
}

func TestDelayedUploadKeepsItsCaptureTimeAndGalleryPosition(t *testing.T) {
	client, _ := newPhotoUploader(t)
	_, gallery := galleryOf(t, client)
	upload := func(at time.Time) {
		t.Helper()
		id := uuid.NewV4()
		client.PostJSON("/api/v1/offline-photo-sessions", map[string]any{"session_id": id, "captured_at": at}).AssertCreated()
		for _, slot := range []int{1, 2} {
			fields := sessionPhotoFields(client, id, slot)
			fields.Set("captured_at", at.Format(time.RFC3339Nano))
			client.Upload(photoUploadPath, fields, webtest.FakeImage("photo", "photo.png", 32, 32)).AssertOK()
		}
		completeSession(client, id).AssertOK()
	}

	earlier := tbilisi(t, client, 20, 15)
	upload(earlier.Add(time.Hour))
	client.Travel(10 * time.Minute)
	upload(earlier)

	client.Get(gallery).AssertOK().
		AssertProp("visits.0.number", "0001").AssertProp("visits.0.time", "21:15").
		AssertProp("visits.1.number", "0002").AssertProp("visits.1.time", "20:15")
	client.Get(gallery+"?hour=20").AssertOK().AssertProp("total", 1).AssertProp("visits.0.number", "0002")
}

func TestTheGalleryFiltersByLocalHour(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 23, 10), "A coat.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 24, 30), "A meeting.")
	_, gallery := galleryOf(t, client)

	client.Get(gallery).AssertOK().AssertProp("hours", []int{23, 0})
	client.Get(gallery+"?hour=0").AssertOK().
		AssertProp("total", 1).
		AssertProp("visits.0.time", "00:30").
		AssertProp("hours", []int{23, 0})

	// A search keeps every hour of the night; one without matches is empty.
	client.Get(gallery+"?q=coat").AssertOK().AssertProp("total", 1).AssertProp("hours", []int{23, 0})
	client.Get(gallery+"?q=coat&hour=0").AssertOK().AssertProp("total", 0).AssertProp("hours", []int{23, 0})
}

func TestAnOpenListKeepsItsPagesWhenVisitsArrive(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a")
	_, gallery := galleryOf(t, client)
	until := client.Get(gallery).AssertOK().Prop[int64]("query.until")

	client.Travel(time.Minute)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 30), "b")

	client.Get(fmt.Sprintf("%s?until=%v", gallery, until)).AssertOK().AssertProp("total", 1)
	client.Get(gallery).AssertOK().AssertProp("total", 2)
}

func TestAVisitCompletedAMomentLaterStaysOutOfAnOpenList(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a")
	_, gallery := galleryOf(t, client)
	until := client.Get(gallery).AssertOK().Prop[int64]("query.until")

	client.Travel(300 * time.Millisecond)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 30), "b")

	client.Get(fmt.Sprintf("%s?until=%v", gallery, until)).AssertOK().AssertProp("total", 1)
}

func TestTheGalleryPagesThroughVisits(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	for i := range 13 {
		visitAt(t, client, assignment.EventID, tbilisi(t, client, 21, i), "r")
	}
	_, gallery := galleryOf(t, client)

	client.Get(gallery).AssertOK().AssertProp("pages", 2).AssertInertiaMatches(func(p *webtest.JSON) { p.Count("visits", 12) })
	client.Get(gallery+"?page=2").AssertOK().AssertInertiaMatches(func(p *webtest.JSON) { p.Count("visits", 1) }).AssertProp("visits.0.number", "0001")
}

func TestAPagePastTheEndOpensTheLastPage(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	for i := range 13 {
		visitAt(t, client, assignment.EventID, tbilisi(t, client, 21, i), "r")
	}
	_, gallery := galleryOf(t, client)
	until := client.Now().UnixMilli()

	client.Get(fmt.Sprintf("%s?hour=21&until=%d&page=3", gallery, until)).
		AssertRedirect(fmt.Sprintf("%s?hour=21&page=2&until=%d", gallery, until)).
		AssertProp("page", 2).
		AssertProp("visits.0.number", "0001")
	client.Get(fmt.Sprintf("%s?q=nothing&until=%d&page=2", gallery, until)).
		AssertRedirect(fmt.Sprintf("%s?q=nothing&until=%d", gallery, until)).
		AssertProp("page", 1).
		AssertProp("total", 0)
}

func TestFindingANumberOpensItsVisit(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a")
	event, gallery := galleryOf(t, client)

	for _, typed := range []string{"1", "0001", "#0001", " #1 "} {
		found := client.GetJSON(gallery + "/find?q=" + url.QueryEscape(typed)).AssertOK().JSON[struct {
			URL string `json:"url"`
		}]()
		if !strings.HasPrefix(found.URL, "/gallery/"+event.Slug+"/1?") {
			t.Fatalf("%q found %q", typed, found.URL)
		}
		client.Get(found.URL).AssertOK().AssertInertia("Gallery").AssertProp("report.number", "0001")
	}
}

func TestFindingAWrongNumberSaysWhy(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a")
	_, gallery := galleryOf(t, client)

	for typed, message := range map[string]string{
		"":         "Enter a Damage Report number or a few words from the roast.",
		"0":        "Check your Damage Report number.",
		"#":        "Check your Damage Report number.",
		"1234567":  "Check your Damage Report number.",
		"12345":    "No photos found. Check the number or scan your QR.",
		"#12a":     "Check your Damage Report number.",
		"9999":     "No photos found. Check the number or scan your QR.",
		"a !":      "Try a word from the roast or a Damage Report number.",
		"the your": "Try a word from the roast or a Damage Report number.",
		"zebra":    "No matching roasts. Try another word or a Damage Report number.",
	} {
		client.GetJSON(gallery+"/find?q="+url.QueryEscape(typed)).AssertUnprocessable().AssertJSONPath("message", message)
	}
}

func TestFindingWordsListsTheMatchingVisits(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "You said you’d come.\nWe saved you a seat.\nIt’s wearing a coat now.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 30), "You booked a meeting.\nAbout fewer meetings.\nEvery Monday.")
	_, gallery := galleryOf(t, client)

	found := client.GetJSON(gallery + "/find?q=COAT").AssertOK().JSON[struct {
		URL string `json:"url"`
	}]()

	client.Get(found.URL).AssertOK().
		AssertProp("total", 1).
		AssertProp("visits.0.number", "0001").
		AssertProp("search.kind", "words").
		AssertProp("search.q", "COAT")
}

func TestFindingWordsMatchesWholeWordsAndTheirStart(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "Your screen time limit? Gone by noon.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 10), "You booked a meeting.\nEvery Monday.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 20), "The boss’s cat ran the meetup.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 30), "You didn’t call.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 40), "Guess that you won.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 50), "You") // nothing left once common words go
	event, _ := galleryOf(t, client)

	for typed, numbers := range map[string][]string{
		"your meeting":           {"0002"},         // "your" is too common to count
		"meet":                   {"0003", "0002"}, // the start of a word
		"meetings":               {"0002"},         // a letter more than "meeting"
		"tim":                    nil,              // a short word only matches whole
		"boss's":                 {"0003"},
		"ting":                   nil, // never inside a word
		"didn't":                 {"0004"},
		"didnt":                  {"0004"},
		"boss":                   {"0003"},
		"meetign":                {"0002"}, // two letters swapped
		"meetng":                 {"0002"}, // a letter left out
		"meating":                {"0002"}, // a letter changed
		"screeen":                {"0001"}, // a letter added
		"mondy":                  {"0002"},
		"cta":                    nil, // a short word has no slips
		"meatign":                nil, // two slips is another word
		"what":                   nil, // a slip never lands on a common word like "that"
		"wish":                   nil, // or "with"
		"guesss":                 {"0005"},
		"meetingmeetingmeetingx": nil, // too long for slips
	} {
		list := client.Get(fmt.Sprintf("/gallery/%s?q=%s", event.Slug, url.QueryEscape(typed))).AssertOK().
			AssertProp("total", len(numbers))
		for i, number := range numbers {
			list.AssertProp(fmt.Sprintf("visits.%d.number", i), number)
		}
	}
}

func TestAGalleryClosesWhenItsEventIsOver(t *testing.T) {
	client, _ := newPhotoUploader(t)
	_, gallery := galleryOf(t, client)
	client.Get(gallery).AssertOK().AssertProp("event.ended", false).AssertProp("total", 0)

	// The event ends an hour from now.
	client.Travel(2 * time.Hour)

	client.Get(gallery).AssertOK().AssertProp("event.ended", true).AssertProp("total", 0)
}

func TestWordsThatSearchForNothingOpenTheWholeGallery(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "A coat on Monday.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 10), "Just a coat.")
	_, gallery := galleryOf(t, client)
	until := client.Now().UnixMilli()

	for _, typed := range []string{"the", "%", "🔥", " "} {
		client.Get(fmt.Sprintf("%s?q=%s&hour=22&until=%d", gallery, url.QueryEscape(typed), until)).
			AssertRedirect(fmt.Sprintf("%s?hour=22&until=%d", gallery, until)).
			AssertProp("search", nil).
			AssertProp("total", 2)
	}
}

func TestFindingWordsRanksTheClosestVisitsFirst(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "A coat on Monday.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 10), "Just a coat.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 20), "Nothing here.")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 30), "Monday again.")
	event, _ := galleryOf(t, client)
	until := client.Now().UnixMilli()
	list := fmt.Sprintf("/gallery/%s?q=%s&until=%d", event.Slug, url.QueryEscape("coat monday"), until)

	// Visit 1 has both words; then the newest with one of them.
	client.Get(list).AssertOK().
		AssertProp("total", 3).
		AssertProp("visits.0.number", "0001").
		AssertProp("visits.1.number", "0004").
		AssertProp("visits.2.number", "0002")
	client.Get(fmt.Sprintf("/gallery/%s/1?q=%s&until=%d", event.Slug, url.QueryEscape("coat monday"), until)).
		AssertOK().
		AssertProp("previousUrl", nil).
		AssertProp("nextUrl", fmt.Sprintf("/gallery/%s/4?q=coat+monday&until=%d", event.Slug, until))

	// One whole word is enough when nothing matches better.
	client.Get(fmt.Sprintf("/gallery/%s?q=%s", event.Slug, url.QueryEscape("boring coat yesterday"))).AssertOK().
		AssertProp("total", 2).
		AssertProp("visits.0.number", "0002").
		AssertProp("visits.1.number", "0001")

	// The start of a word alone falls too far behind the best match.
	client.Get(fmt.Sprintf("/gallery/%s?q=%s", event.Slug, url.QueryEscape("coat mond"))).AssertOK().
		AssertProp("total", 2).
		AssertProp("visits.0.number", "0001").
		AssertProp("visits.1.number", "0002")
}

func TestPreviousAndNextStayInInertia(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	for i := range 2 {
		visitAt(t, client, assignment.EventID, tbilisi(t, client, 21, i), "visit")
	}
	_, gallery := galleryOf(t, client)
	first := client.Get(gallery + "/2").AssertOK().AssertInertia("Gallery")
	version := regexp.MustCompile(`"version"\s*:\s*"([^"]*)"`).FindStringSubmatch(first.Body)
	if len(version) != 2 {
		t.Fatal("missing Inertia version")
	}
	browser := client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version[1]).WithHeader("Accept", "text/html, application/xhtml+xml")
	url := first.Prop[string]("nextUrl")
	for i := range 20 {
		page := browser.Get(url).AssertOK().AssertHeader("X-Inertia", "true").AssertInertia("Gallery")
		if i%2 == 0 {
			page.AssertProp("report.number", "0001")
			url = page.Prop[string]("previousUrl")
		} else {
			page.AssertProp("report.number", "0002")
			url = page.Prop[string]("nextUrl")
		}
	}
}

func TestAVisitFollowsItsListAcrossPages(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	for i := range 13 {
		visitAt(t, client, assignment.EventID, tbilisi(t, client, 21, i), "r")
	}
	event, gallery := galleryOf(t, client)
	until := client.Get(gallery).AssertOK().Prop[int64]("query.until")

	// Visit 2 is 12th, the last of page one; visit 1 is on page two.
	client.Get(fmt.Sprintf("/gallery/%s/2?until=%v", event.Slug, until)).AssertOK().
		AssertProp("previousUrl", fmt.Sprintf("/gallery/%s/3?until=%v", event.Slug, until)).
		AssertProp("nextUrl", fmt.Sprintf("/gallery/%s/1?until=%v", event.Slug, until)).
		AssertProp("galleryUrl", fmt.Sprintf("/gallery/%s?until=%v", event.Slug, until)).
		AssertProp("fullGalleryUrl", nil)
	client.Get(fmt.Sprintf("/gallery/%s/1?until=%v", event.Slug, until)).AssertOK().
		AssertProp("nextUrl", nil).
		AssertProp("galleryUrl", fmt.Sprintf("/gallery/%s?page=2&until=%v", event.Slug, until))
}

func TestAVisitFromASearchGoesBackToTheResults(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a coat")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 10), "no match")
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 20), "another coat")
	event, _ := galleryOf(t, client)

	until := client.Now().UnixMilli()
	client.Get(fmt.Sprintf("/gallery/%s/3?q=coat&until=%d", event.Slug, until)).AssertOK().
		AssertProp("nextUrl", fmt.Sprintf("/gallery/%s/1?q=coat&until=%d", event.Slug, until)).
		AssertProp("fullGalleryUrl", fmt.Sprintf("/gallery/%s?until=%d", event.Slug, until))
}

func TestTheQRLinkShowsTheWholeGalleryAround(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a")
	link := sharedTurn(t, client, assignment.EventID)

	page := client.Get(link).AssertOK().AssertProp("previousUrl", nil)
	if galleryURL := page.Prop[string]("galleryUrl"); !strings.HasPrefix(galleryURL, "/gallery/") {
		t.Fatalf("gallery link %q", galleryURL)
	}
	if next := page.Prop[string]("nextUrl"); !strings.Contains(next, "/1?") {
		t.Fatalf("next link %q", next)
	}
}

func TestAWildPageOrSearchStillShowsTheGallery(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a coat")
	_, gallery := galleryOf(t, client)

	client.Get(gallery+"?page=1000000000000000000").AssertOK().AssertProp("page", 1).AssertProp("total", 1)
	until := client.Now().UnixMilli()
	// An hour or guest the gallery no longer lists opens the whole gallery, at its own address.
	client.Get(fmt.Sprintf("%s?hour=3&until=%d&page=2", gallery, until)).
		AssertRedirect(fmt.Sprintf("%s?until=%d", gallery, until)).
		AssertProp("query.hour", nil).
		AssertProp("total", 1)
	client.Get(fmt.Sprintf("%s?guest=999999&until=%d", gallery, until)).
		AssertRedirect(fmt.Sprintf("%s?until=%d", gallery, until)).
		AssertProp("search", nil)
	client.Get(fmt.Sprintf("%s?hour=22&until=%d", gallery, until)).AssertOK().AssertProp("query.hour", 22)

	for _, until := range []string{"9000000000000000000", "99999999999999"} {
		client.Get(gallery+"?until="+until).AssertOK().
			AssertProp("total", 1).
			AssertInertiaMatches(func(p *webtest.JSON) {
				p.Where("query.until", func(u float64) bool { return int64(u) <= client.Now().UnixMilli() })
			})
		client.Get(gallery + "/1?until=" + until).AssertOK()
	}
	client.Get(gallery+"?q="+url.QueryEscape(strings.Repeat("coat ", 500))).AssertOK().
		AssertProp("total", 1).
		AssertInertiaMatches(func(p *webtest.JSON) {
			p.Where("query.q", func(q string) bool { return len(q) == 99 })
		})
}

func TestFindingWordsKeepsTheShot(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "a coat")
	_, gallery := galleryOf(t, client)

	found := client.GetJSON(gallery + "/find?q=coat&view=coverup").AssertOK().JSON[struct {
		URL string `json:"url"`
	}]()
	if !strings.Contains(found.URL, "view=coverup") {
		t.Fatalf("found %q", found.URL)
	}
}

func TestAnUnknownVisitNumberIsNotFound(t *testing.T) {
	client, _ := newPhotoUploader(t)
	_, gallery := galleryOf(t, client)

	for _, number := range []string{"42", "3000000000", "99999999999999999999999"} {
		client.Get(gallery+"/"+number).AssertNotFound().
			AssertInertia("GalleryExpired").
			AssertProp("galleryUrl", gallery)
	}
}

func TestTheGalleryStillAnswersJSON(t *testing.T) {
	client, _ := newPhotoUploader(t)
	_, gallery := galleryOf(t, client)

	client.GetJSON(gallery).AssertOK().AssertJSONPath("name", "Test event")
}

func TestWordSearchesAreRateLimited(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "You booked a meeting.")
	_, gallery := galleryOf(t, client)
	client.FreezeSecond()

	for i := range 300 {
		path := gallery + "?q=meeting"
		if i%2 == 1 {
			path = gallery + "/1?q=meeting"
		}
		client.Get(path).AssertOK()
	}
	client.Get(gallery + "?q=meeting").AssertTooManyRequests()
	client.Get(gallery + "/1?q=meeting").AssertTooManyRequests()
	token, err := db.SelectOne[string](client.Context(), "select share_token from photo_sessions limit 1")
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/s/" + token + "?q=meeting").AssertTooManyRequests()

	// Browsing without a search isn't limited.
	client.Get(gallery).AssertOK()
	client.Get(gallery + "/1").AssertOK()
	client.Get("/s/" + token).AssertOK()
}

func TestASearchLooksForEightWordsAtMost(t *testing.T) {
	words := actions.SearchWords("coat coat seat meeting monday memory number honesty nicer called booked")
	if want := []string{"coat", "seat", "meeting", "monday", "memory", "number", "honesty", "nicer"}; !slices.Equal(words, want) {
		t.Fatalf("searched %v, want %v", words, want)
	}
}

func TestAVisitCompletedWithoutItsSearchedRoastIsFoundOnceFilled(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	tests.FakeFaces(client)
	visitAt(t, client, assignment.EventID, tbilisi(t, client, 22, 0), "You booked a meeting.")
	_, gallery := galleryOf(t, client)
	// An older server, still running during a deploy, completed it.
	if _, err := db.Exec(client.Context(), "update photo_sessions set searched_roast = null"); err != nil {
		t.Fatal(err)
	}
	client.Get(gallery+"?q=meeting").AssertOK().AssertProp("total", 0)

	if err := actions.FillSearchedRoasts(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Get(gallery+"?q=meeting").AssertOK().AssertProp("total", 1)
}
