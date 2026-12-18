package roast

import (
	"context"
	"errors"
	"testing"

	"github.com/zendev-sh/goai"
)

func TestAModelWithoutAnAPIKeyFailsWhenUsed(t *testing.T) {
	model := NewWriter(Config{Provider: Google})

	_, err := goai.GenerateText(context.Background(), model.language, goai.WithPrompt("hi"), goai.WithMaxRetries(0))
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("got %v, want ErrNotConfigured", err)
	}
}

func TestEachProviderHasAFastDefaultModel(t *testing.T) {
	cases := map[Provider]string{
		Google: "gemini-3.1-flash-lite",
		OpenAI: "gpt-5.4-mini",
	}

	for p, want := range cases {
		if got := NewWriter(Config{Provider: p, APIKey: "key"}).Model(); got != want {
			t.Errorf("%s model = %q, want %q", p, got, want)
		}
	}
}

func TestAConfiguredModelOverridesTheDefault(t *testing.T) {
	if got := NewWriter(Config{Provider: Google, APIKey: "key", Model: "gemini-3.6-flash"}).Model(); got != "gemini-3.6-flash" {
		t.Fatalf("got %q", got)
	}
}

func TestGeminiKeepsThinkingMinimalAndSafetyStrict(t *testing.T) {
	options := NewWriter(Config{Provider: Google, APIKey: "key"}).options["google"].(map[string]any)

	if level := options["thinkingConfig"].(map[string]any)["thinkingLevel"]; level != "minimal" {
		t.Errorf("thinkingLevel = %v, want minimal", level)
	}
	for _, setting := range options["safetySettings"].([]map[string]any) {
		if setting["threshold"] != "BLOCK_LOW_AND_ABOVE" {
			t.Errorf("%v threshold = %v", setting["category"], setting["threshold"])
		}
	}
}

func TestUnknownProvidersAreRejected(t *testing.T) {
	if _, err := ParseProvider("anthropic"); err == nil {
		t.Fatal("expected an error for an unsupported provider")
	}
	if p, err := ParseProvider("openai"); err != nil || p != OpenAI {
		t.Fatalf("got %q, %v", p, err)
	}
}

func TestAConfiguredReasoningOverridesTheDefault(t *testing.T) {
	openAI := NewWriter(Config{Provider: OpenAI, APIKey: "key", Reasoning: "none"}).options
	if openAI["reasoning_effort"] != "none" {
		t.Errorf("reasoning_effort = %v, want none", openAI["reasoning_effort"])
	}

	gemini := NewWriter(Config{Provider: Google, APIKey: "key", Reasoning: "low"}).options["google"].(map[string]any)
	if level := gemini["thinkingConfig"].(map[string]any)["thinkingLevel"]; level != "low" {
		t.Errorf("thinkingLevel = %v, want low", level)
	}
}
