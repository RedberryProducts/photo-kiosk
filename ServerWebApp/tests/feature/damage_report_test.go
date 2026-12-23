package feature_test

import (
	"maps"
	"net/url"
	"strings"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
)

var meetingDamage = map[string]string{
	"item_a":      "One meeting",
	"item_b":      "Weekly repeat",
	"condition":   "You added a meeting to remove one.",
	"repair":      "Cancel Monday’s meeting. Goal reached.",
	"warranty":    "Void if we meet to celebrate.",
	"bright_side": "You just gave everyone an hour of Monday back.",
}

func completeSessionWithDamage(client *laraveltest.Client, sessionID uuid.UUID, damage map[string]string) *webtest.Response {
	return client.PostJSON(photoSessionsPath+"/"+sessionID.String()+"/complete", map[string]any{
		"roast":  "You booked a meeting.\nAbout having fewer meetings.\nEvery Monday.",
		"damage": damage,
	})
}

func visitPath(t *testing.T, completed *webtest.Response) string {
	t.Helper()
	link, err := url.Parse(completed.JSON[struct {
		SessionGalleryURL string `json:"session_gallery_url"`
	}]().SessionGalleryURL)
	if err != nil {
		t.Fatal(err)
	}

	return link.Path
}

func TestTheVisitPageShowsTheDamageReportTheKioskSent(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	path := visitPath(t, completeSessionWithDamage(client, sessionID, meetingDamage).AssertOK())

	client.Get(path).AssertOK().AssertInertia("Gallery").
		AssertProp("damage.item_a", "One meeting").
		AssertProp("damage.item_b", "Weekly repeat").
		AssertProp("damage.condition", "You added a meeting to remove one.").
		AssertProp("damage.repair", "Cancel Monday’s meeting. Goal reached.").
		AssertProp("damage.warranty", "Void if we meet to celebrate.").
		AssertProp("damage.bright_side", "You just gave everyone an hour of Monday back.")
	client.GetJSON(path).AssertOK().AssertJSONPath("damage.item_a", "One meeting")
}

func TestAVisitFromAKioskThatSentNoDamageReportShowsNone(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	path := visitPath(t, completeSessionWithRoast(client, sessionID, "You booked a meeting.").AssertOK())

	client.Get(path).AssertOK().AssertInertia("Gallery").AssertProp("damage", nil)
}

func TestCompletionRejectsADamageReportWithAPartMissingOrTooLong(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	missing := maps.Clone(meetingDamage)
	delete(missing, "condition")
	missing["item_a"] = strings.Repeat("x", 201)

	completeSessionWithDamage(client, sessionID, missing).
		AssertUnprocessable().AssertInvalid("damage.condition", "damage.item_a")

	client.AssertDatabaseHas("photo_sessions", db.Values{"id": sessionID, "status": models.PhotoSessionInProgress})
}

func TestARetriedCompletionKeepsTheFirstDamageReportAndFillsAMissingOne(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	path := visitPath(t, completeSessionWithRoast(client, sessionID, "You booked a meeting.").AssertOK())

	completeSessionWithDamage(client, sessionID, meetingDamage).AssertOK()
	other := map[string]string{}
	for key := range meetingDamage {
		other[key] = "something else"
	}
	completeSessionWithDamage(client, sessionID, other).AssertOK()

	client.Get(path).AssertOK().AssertProp("damage.item_a", "One meeting")
}

func TestCompletionTakesADamageReportPartOfTwoHundredCharactersInAnyScript(t *testing.T) {
	client, assignment := newPhotoUploader(t)
	sessionID := newSession(t, client, assignment.EventID)
	uploadSessionPhotos(t, client, sessionID, 1, 2)
	damage := maps.Clone(meetingDamage)
	damage["repair"] = strings.Repeat("ბ", 200)

	path := visitPath(t, completeSessionWithDamage(client, sessionID, damage).AssertOK())

	client.Get(path).AssertOK().AssertProp("damage.repair", strings.Repeat("ბ", 200))
}
