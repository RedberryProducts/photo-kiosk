package feature_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/laraveltest"

	"app/roast"
)

var seed = map[string]any{
	"theme": "WORK_BREAKDOWN",
	"cue":   "deadline procrastination",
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

func kiosk(t *testing.T, reply aitest.Reply) *laraveltest.Client {
	client := asKiosk(t, laraveltest.Env(map[string]string{"AI_API_KEY": "test-key", "AI_PROVIDER": "google"}))
	aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) { return reply, nil })
	return client
}

func TestAKioskGetsARoastForItsSeed(t *testing.T) {
	client := asKiosk(t, laraveltest.Env(map[string]string{"AI_API_KEY": "test-key", "AI_PROVIDER": "google"}))
	fake := aitest.New(client).Respond(aitest.Structured(meeting)).PreventStrayPrompts()
	client.PostJSON("/api/v1/roasts", seed).
		AssertOK().
		AssertJSONPath("punchline", "Every Monday.").
		AssertJSONPath("bright_side", meeting.BrightSide)

	fake.AssertPromptedCount(1)
	call := fake.Requests()[0]
	schema, err := json.Marshal(call.Request.OutputSchema)
	if err != nil || !strings.Contains(string(schema), "Line 1 of the roast") {
		t.Fatal("the roast schema must include the field descriptions")
	}
	prompt := call.LastUserText()
	if !strings.Contains(call.Request.Instructions, "You are Wrecking Ball,") || !strings.Contains(prompt, `"theme": "WORK_BREAKDOWN"`) {
		t.Fatal("expected system instructions and a seed")
	}
	var sent roast.Seed
	if err := json.Unmarshal([]byte(prompt), &sent); err != nil {
		t.Fatal(err)
	}
	if sent.Cue != "deadline procrastination" {
		t.Errorf("the model should get the cue the kiosk picked, got %+v", sent)
	}
}

func TestAnOlderKioskThatSendsASceneAndShapeGetsARoast(t *testing.T) {
	client := kiosk(t, aitest.Structured(meeting))

	client.
		PostJSON("/api/v1/roasts", map[string]any{"theme": "WORK_BREAKDOWN", "scene": "going to the gym", "shape": "story", "avoid": []string{}}).
		AssertOK()
}

func TestASeedMustNameAKnownTheme(t *testing.T) {
	client := kiosk(t, aitest.Structured(meeting))

	client.
		PostJSON("/api/v1/roasts", map[string]any{"theme": "LOOKS"}).
		AssertStatus(http.StatusUnprocessableEntity)
}

func TestRoastRequestsAreLimitedToTenPerMinute(t *testing.T) {
	client := kiosk(t, aitest.Structured(meeting))
	client.FreezeSecond()

	for range 10 {
		client.PostJSON("/api/v1/roasts", seed).AssertOK()
	}
	client.PostJSON("/api/v1/roasts", seed).AssertTooManyRequests()
}

func TestAProviderOutageTellsTheKioskToAskAgain(t *testing.T) {
	client := kiosk(t, aitest.Fail(errors.New("gemini is down")))

	client.PostJSON("/api/v1/roasts", seed).AssertStatus(http.StatusServiceUnavailable)
}

// Exercise Laravel's provider encoders against local endpoints, including the
// Gemini filters and the structured output format used by the kiosk.
func TestRoastProviderRequests(t *testing.T) {
	packet, err := json.Marshal(meeting)
	if err != nil {
		t.Fatal(err)
	}
	for _, provider := range []string{"gemini", "openai"} {
		t.Run(provider, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Store          *bool               `json:"store"`
					Safety         []map[string]string `json:"safety_settings"`
					Generation     map[string]any      `json:"generation_config"`
					Reasoning      map[string]any      `json:"reasoning"`
					ResponseFormat map[string]any      `json:"response_format"`
					Text           map[string]any      `json:"text"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					w.WriteHeader(400)
					return
				}
				if body.Store == nil || *body.Store {
					t.Error("expected storage disabled")
				}
				w.Header().Set("Content-Type", "application/json")
				result := map[string]any{"id": "test", "status": "completed"}
				if provider == "gemini" {
					if r.URL.Path != "/v1beta/interactions" || body.Generation["thinking_level"] != "minimal" || body.ResponseFormat["schema"] == nil || len(body.Safety) != 4 {
						t.Errorf("unexpected Gemini request to %s: %+v", r.URL.Path, body)
					}
					for _, setting := range body.Safety {
						if setting["threshold"] != "block_low_and_above" {
							t.Errorf("unexpected threshold: %v", setting)
						}
					}
					result["steps"] = []any{map[string]any{"type": "model_output", "content": []any{map[string]string{"type": "text", "text": string(packet)}}}}
				} else {
					if !strings.HasSuffix(r.URL.Path, "/responses") || body.Reasoning["effort"] != "low" || body.Text["format"] == nil {
						t.Errorf("unexpected OpenAI request to %s: %+v", r.URL.Path, body)
					}
					result["output"] = []any{map[string]any{"type": "message", "content": []any{map[string]string{"type": "output_text", "text": string(packet)}}}}
				}
				if err := json.NewEncoder(w).Encode(result); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			prefix := strings.ToUpper(provider)
			client := asKiosk(t, laraveltest.Env(map[string]string{
				"AI_PROVIDER": provider, prefix + "_API_KEY": "test-key", prefix + "_URL": server.URL, "AI_REASONING": "", "AI_MODEL": "",
			}))
			client.PostJSON("/api/v1/roasts", seed).AssertOK().AssertJSONPath("punchline", meeting.Punchline)
		})
	}
}
