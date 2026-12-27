package feature_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestKioskRegistrationOnlyShowsTheTokenOnce(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	client.Get("/admin/kiosks").AssertRedirect("/admin/login")
	member := client.Create(factories.User)
	client.NewBrowser().ActingAs(&member).Get("/admin/events").AssertStatus(http.StatusForbidden)
	panel := inertiaAdmin(t, client.ActingAs(&admin))
	response := panel.PostJSON("/admin/kiosks", map[string]any{"name": "Lobby kiosk"}).
		AssertRedirect("/admin/kiosks").AssertInertia("Admin/Kiosks")

	var token string
	response.AssertJSONPathWhere("flash.kiosk_token", func(value string) bool {
		token = value
		return strings.HasPrefix(value, "pk_")
	})
	client.AssertDatabaseHas("kiosks", db.Values{"name": "Lobby kiosk", "token_hash": models.HashKioskToken(token)})
	panel.Get("/admin/kiosks").AssertFlashMissing("kiosk_token").
		AssertPropMissing("kiosks.0.token_hash").
		AssertDontSee(token)
}

func TestEventAssignmentsGateUploadsAndRetainHistory(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"FILESYSTEM_DISK": "local"}), laraveltest.FakeDisk("local"))
	start := time.Date(2026, time.December, 18, 10, 0, 0, 0, time.UTC)
	client.TravelTo(start)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	panel := inertiaAdmin(t, client.ActingAs(&admin))
	token := "test-kiosk-token"
	kiosk := models.Kiosk{Name: "Lobby", TokenHash: models.HashKioskToken(token)}
	if err := model.Create(client.Context(), &kiosk); err != nil {
		t.Fatal(err)
	}

	uploader := client.NewBrowser().WithHeader("Accept", "application/json").
		WithHeader("Authorization", "Bearer "+token)
	uploader.PostJSON(photoUploadPath, nil).AssertStatus(http.StatusForbidden)
	client.NewBrowser().PostJSON(photoUploadPath, nil).AssertStatus(http.StatusUnauthorized).
		AssertHeader("WWW-Authenticate", "Bearer")
	client.NewBrowser().WithHeader("Authorization", "Bearer unknown").
		PostJSON(photoUploadPath, nil).AssertStatus(http.StatusUnauthorized)

	newEvent := map[string]any{
		"name": "Winter party", "starts_at": start.Add(time.Hour),
		"ends_at": start.Add(4 * 24 * time.Hour), "kiosk_ids": []int64{kiosk.ID},
	}
	var eventID int64
	panel.PostJSON("/admin/events", newEvent).AssertRedirectContains("/admin/events/").
		AssertInertia("Admin/Events/Show").
		AssertJSONPathWhere("props.event.id", func(id int64) bool { eventID = id; return id > 0 })
	eventURL := fmt.Sprintf("/admin/events/%d", eventID)

	newEvent["name"] = "Conflicting event"
	panel.PostJSON("/admin/events", newEvent).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("errors.kiosk_ids.0", "Lobby is already assigned to an event.")
	client.AssertDatabaseMissing("events", db.Values{"name": "Conflicting event"})

	uploader.GetJSON("/api/v1/kiosk/me").AssertOK().AssertJSONPath("event_id", nil)
	uploader.PostJSON(photoUploadPath, nil).AssertStatus(http.StatusForbidden)
	client.TravelTo(start.Add(time.Hour))
	uploader.GetJSON("/api/v1/kiosk/me").AssertOK().AssertJSONPath("event_id", eventID)
	uploader.PostJSON(photoUploadPath, nil).AssertStatus(http.StatusUnprocessableEntity)
	file := webtest.FakeImage("photo", "capture.png", 40, 40)
	fields := photoUploadFields(client, eventID+1)
	uploader.Upload(photoUploadPath, fields, file).AssertStatus(http.StatusForbidden)
	client.AssertDatabaseEmpty("photos")

	fields.Set("event_id", strconv.FormatInt(eventID, 10))
	uploader.Upload(photoUploadPath, fields, file).AssertOK().
		AssertJSONPath("data.kiosk_id", kiosk.ID).AssertJSONPath("data.event_id", eventID)
	photo := onlyPhoto(t, client)
	client.Disk("local").AssertExists(photo.StoragePath)

	client.TravelTo(start.Add(72 * time.Hour))
	uploader.GetJSON("/api/v1/kiosk/me").AssertOK().AssertJSONPath("event_id", nil)
	uploader.PostJSON(photoUploadPath, nil).AssertStatus(http.StatusForbidden)
	panel.Get("/admin").AssertProp("assignment_count", 0)
	panel.Get(eventURL).AssertProp("assignments.0.kiosk.name", kiosk.Name).
		AssertProp("assignments.0.expires_at", start.Add(72*time.Hour))
	panel.PutJSON(eventURL, map[string]any{
		"name": "Winter party", "starts_at": start, "ends_at": start.Add(4 * 24 * time.Hour),
	}).AssertRedirect(eventURL).AssertProp("assignments.0.expires_at", start.Add(72*time.Hour))
	uploader.PostJSON(photoUploadPath, nil).AssertStatus(http.StatusForbidden)

	panel.PostJSON(eventURL+"/assignments", map[string]any{"kiosk_ids": []int64{kiosk.ID}}).
		AssertRedirect(eventURL).AssertProp("assignments.1.kiosk.id", kiosk.ID)
	nextStart := start.Add(4 * 24 * time.Hour)
	client.TravelTo(nextStart)
	uploader.PostJSON(photoUploadPath, nil).AssertStatus(http.StatusForbidden)

	var nextEventID int64
	panel.PostJSON("/admin/events", map[string]any{
		"name": "Next event", "starts_at": nextStart, "ends_at": nextStart.Add(time.Hour),
		"kiosk_ids": []int64{kiosk.ID},
	}).AssertInertia("Admin/Events/Show").
		AssertJSONPathWhere("props.event.id", func(id int64) bool { nextEventID = id; return id > 0 })
	uploader.Upload(photoUploadPath, fields, file).AssertStatus(http.StatusForbidden)
	fields.Set("event_id", strconv.FormatInt(nextEventID, 10))
	uploader.Upload(photoUploadPath, fields, file).AssertStatus(http.StatusConflict)
	client.AssertDatabaseCount("photos", 1)
}

func TestEditingDetachingAndDeletingAnEventUpdatesKioskAccess(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	now := time.Date(2026, time.December, 18, 10, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	panel := inertiaAdmin(t, client.ActingAs(&admin))
	kiosk := models.Kiosk{Name: "Reception", TokenHash: models.HashKioskToken("reception-key")}
	event := models.Event{Name: "Meetup", Slug: "meetup", StartsAt: now, EndsAt: now.Add(48 * time.Hour)}
	if err := model.Create(client.Context(), &kiosk); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}
	eventURL := fmt.Sprintf("/admin/events/%d", event.ID)
	input := map[string]any{"kiosk_ids": []int64{kiosk.ID}}
	panel.PostJSON(eventURL+"/assignments", input).AssertRedirect(eventURL)
	var assignmentID int64
	panel.Get(eventURL).AssertJSONPathWhere("props.assignments.0.id", func(id int64) bool {
		assignmentID = id
		return id > 0
	})
	newEnd := now.Add(2 * time.Hour)
	panel.PutJSON(eventURL, map[string]any{"name": "Updated meetup", "starts_at": now, "ends_at": newEnd}).
		AssertRedirect(eventURL).AssertProp("event.name", "Updated meetup").
		AssertProp("assignments.0.expires_at", newEnd)

	panel.Delete(fmt.Sprintf("%s/assignments/%d", eventURL, assignmentID)).AssertRedirect(eventURL).
		AssertProp("assignments.0.detached_at", now)
	uploader := client.NewBrowser().WithHeader("Authorization", "Bearer reception-key")
	uploader.PostJSON(photoUploadPath, nil).AssertStatus(http.StatusForbidden)
	panel.PostJSON(eventURL+"/assignments", input).AssertRedirect(eventURL)
	panel.Delete(eventURL).AssertRedirect("/admin/events")
	panel.Get(eventURL).AssertStatus(http.StatusNotFound)
	sent := broadcasts.Broadcasts()
	if len(sent) != 5 {
		t.Fatalf("expected notifications for assignment, rescheduling, detachment, reassignment and deletion, got %d", len(sent))
	}
	for _, msg := range sent {
		if msg.Name != "kiosk.assignment.changed" || len(msg.Channels) != 1 || msg.Channels[0] != broadcast.Private(models.KioskChannel(kiosk.ID)) {
			t.Errorf("unexpected assignment notification: %v", msg)
		}
	}
	client.AssertDatabaseHas("kiosk_assignments", db.Values{"id": assignmentID, "event_id": event.ID, "detached_at": now})
	uploader.PostJSON(photoUploadPath, nil).AssertStatus(http.StatusForbidden)
}

func TestEventAssignmentsRequireTimeToUpload(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, time.December, 18, 10, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	panel := inertiaAdmin(t, client.ActingAs(&admin))
	kiosk := models.Kiosk{Name: "Lobby", TokenHash: models.HashKioskToken("lobby-key")}
	if err := model.Create(client.Context(), &kiosk); err != nil {
		t.Fatal(err)
	}

	startsAt := now.Add(72 * time.Hour)
	endsAt := startsAt.Add(4 * time.Hour)
	kioskIDs := []int64{kiosk.ID}
	panel.PostJSON("/admin/events", map[string]any{
		"name": "Winter party", "starts_at": startsAt, "ends_at": endsAt, "kiosk_ids": kioskIDs,
	}).AssertUnprocessable().AssertInvalid("kiosk_ids")
	client.AssertDatabaseEmpty("events")
	client.AssertDatabaseEmpty("kiosk_assignments")

	event := models.Event{Name: "Winter party", Slug: "winter-party", StartsAt: startsAt, EndsAt: endsAt}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}
	eventURL := fmt.Sprintf("/admin/events/%d", event.ID)
	input := map[string]any{"kiosk_ids": kioskIDs}
	panel.PostJSON(eventURL+"/assignments", input).AssertUnprocessable().AssertInvalid("kiosk_ids")
	client.AssertDatabaseEmpty("kiosk_assignments")

	client.TravelTo(now.Add(time.Minute))
	expiresAt := startsAt.Add(time.Minute)
	panel.PostJSON(eventURL+"/assignments", input).AssertRedirect(eventURL).
		AssertProp("assignments.0.expires_at", expiresAt)

	panel.PutJSON(eventURL, map[string]any{
		"name": "Rescheduled party", "starts_at": expiresAt, "ends_at": endsAt,
	}).AssertUnprocessable().AssertInvalid("starts_at")
	panel.Get(eventURL).AssertProp("event.name", event.Name).
		AssertProp("event.starts_at", startsAt).AssertProp("assignments.0.expires_at", expiresAt)

	newStart := startsAt.Add(30 * time.Second)
	panel.PutJSON(eventURL, map[string]any{
		"name": "Rescheduled party", "starts_at": newStart, "ends_at": endsAt,
	}).AssertRedirect(eventURL).AssertProp("event.starts_at", newStart).
		AssertProp("assignments.0.expires_at", expiresAt)
}

func inertiaAdmin(t *testing.T, browser *laraveltest.Client) *laraveltest.Client {
	t.Helper()
	response := browser.Get("/admin").AssertInertia("Admin/Dashboard")
	version := regexp.MustCompile(`"version"\s*:\s*"([^"]*)"`).FindStringSubmatch(response.Body)
	if len(version) != 2 {
		t.Fatal("could not read the dashboard's Inertia asset version")
	}
	return browser.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version[1])
}

func TestEventGetsSlugFromName(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)

	event := storeEvent(t, client, panel, "Company Party")

	if event.Slug != "company-party" {
		t.Errorf("expected slug company-party, got %q", event.Slug)
	}
}

func TestEventSlugIsUniqueAndStable(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)
	first := storeEvent(t, client, panel, "Company Party")
	second := storeEvent(t, client, panel, "Company Party")
	if second.Slug != "company-party-2" {
		t.Errorf("expected slug company-party-2, got %q", second.Slug)
	}

	eventURL := fmt.Sprintf("/admin/events/%d", first.ID)
	panel.PutJSON(eventURL, map[string]any{
		"name": "Renamed party", "starts_at": first.StartsAt, "ends_at": first.EndsAt,
	}).AssertRedirect(eventURL).AssertProp("event.name", "Renamed party")
	client.AssertDatabaseHas("events", db.Values{"id": first.ID, "slug": "company-party"})
}

func TestEventWithNonLatinNameGetsFallbackSlug(t *testing.T) {
	client := tests.New(t)
	panel := adminPanel(t, client)

	event := storeEvent(t, client, panel, "წვეულება")

	if !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(event.Slug) {
		t.Errorf("expected an ASCII slug, got %q", event.Slug)
	}
}

func adminPanel(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	return inertiaAdmin(t, client.ActingAs(&admin))
}

func storeEvent(t *testing.T, client *laraveltest.Client, panel *laraveltest.Client, name string) models.Event {
	t.Helper()
	now := client.Now().UTC().Truncate(time.Second)
	var id int64
	panel.PostJSON("/admin/events", map[string]any{
		"name": name, "starts_at": now.Add(time.Hour), "ends_at": now.Add(2 * time.Hour),
	}).AssertInertia("Admin/Events/Show").
		AssertJSONPathWhere("props.event.id", func(value int64) bool { id = value; return id > 0 })
	event, err := model.Find[models.Event](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return event
}
