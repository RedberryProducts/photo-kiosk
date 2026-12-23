package feature_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/roast"
	"app/roast/roasttest"
	"app/services"
)

var seed = map[string]any{
	"theme": "WORK_BREAKDOWN",
	"scene": "putting off a deadline",
	"shape": "story",
	"avoid": []string{},
}

var meeting = roast.Packet{
	Setup:      "You booked a meeting.",
	Beat:       "About having fewer meetings.",
	Punchline:  "Every Monday.",
	ItemA:      "One meeting",
	ItemB:      "Weekly repeat",
	Condition:  "You added a meeting to remove one.",
	Repair:     "Cancel Monday’s meeting. Goal reached.",
	Warranty:   "Void if we meet to celebrate.",
	BrightSide: "You just gave everyone an hour of Monday back.",
}

func kiosk(t *testing.T, model *roasttest.Fake) *laraveltest.Client {
	client := asKiosk(t)
	services.From(client.Context()).Roasts = model.Writer()

	return client
}

func TestAKioskGetsARoastForItsSeed(t *testing.T) {
	model := &roasttest.Fake{Answer: meeting}
	client := kiosk(t, model)

	client.PostJSON("/api/v1/roasts", seed).
		AssertOK().
		AssertJSONPath("punchline", "Every Monday.").
		AssertJSONPath("bright_side", meeting.BrightSide)

	if len(model.Calls) != 1 {
		t.Fatalf("got %d model calls, want one", len(model.Calls))
	}
	call := model.Calls[0]
	if !strings.Contains(call.System, "You are Wrecking Ball,") || !strings.Contains(call.Prompt, `"theme": "WORK_BREAKDOWN"`) {
		t.Errorf("the roast should be written from system.txt and the seed, got %+v", call)
	}

	var sent roast.Seed
	if err := json.Unmarshal([]byte(call.Prompt), &sent); err != nil {
		t.Fatal(err)
	}
	if sent.Scene != "putting off a deadline" || sent.Shape != "story" {
		t.Errorf("the model should get every choice the kiosk made, got %+v", sent)
	}
}

func TestAnOlderKioskWithoutASceneOrShapeGetsARoast(t *testing.T) {
	client := kiosk(t, &roasttest.Fake{Answer: meeting})

	client.
		PostJSON("/api/v1/roasts", map[string]any{"theme": "WORK_BREAKDOWN", "cue": "deadline", "avoid": []string{}}).
		AssertOK()
}

func TestASeedMustNameAKnownTheme(t *testing.T) {
	client := kiosk(t, &roasttest.Fake{Answer: meeting})

	client.
		PostJSON("/api/v1/roasts", map[string]any{"theme": "LOOKS"}).
		AssertStatus(http.StatusUnprocessableEntity)
}

func TestASeedMustUseAKnownShape(t *testing.T) {
	client := kiosk(t, &roasttest.Fake{Answer: meeting})

	client.
		PostJSON("/api/v1/roasts", map[string]any{"theme": "WORK_BREAKDOWN", "shape": "poem"}).
		AssertStatus(http.StatusUnprocessableEntity)
}

func TestRoastRequestsAreLimitedToTenPerMinute(t *testing.T) {
	client := kiosk(t, &roasttest.Fake{Answer: meeting})
	client.FreezeSecond()

	for range 10 {
		client.PostJSON("/api/v1/roasts", seed).AssertOK()
	}
	client.PostJSON("/api/v1/roasts", seed).AssertTooManyRequests()
}

func TestAProviderOutageLetsTheKioskFallBack(t *testing.T) {
	client := kiosk(t, &roasttest.Fake{Err: errors.New("gemini is down")})

	client.PostJSON("/api/v1/roasts", seed).AssertStatus(http.StatusServiceUnavailable)
}
