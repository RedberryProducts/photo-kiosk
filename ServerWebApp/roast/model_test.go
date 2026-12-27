package roast

import (
	"context"
	"errors"
	"testing"
)

func TestAModelWithoutAnAPIKeyFailsWhenUsed(t *testing.T) {
	model := NewWriter(Config{Provider: Google})

	_, err := model.Write(context.Background(), Seed{})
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
	writer := NewWriter(Config{Provider: Google, APIKey: "key"})
	if writer.config.Reasoning != "minimal" {
		t.Fatal("expected minimal thinking")
	}
	settings := geminiSafety()
	if len(settings) != 4 {
		t.Fatalf("got %d safety settings", len(settings))
	}
	for _, setting := range settings {
		if setting["threshold"] != "block_low_and_above" {
			t.Errorf("unexpected safety setting %v", setting)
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
	for provider, want := range map[Provider]string{OpenAI: "none", Google: "low"} {
		writer := NewWriter(Config{Provider: provider, Reasoning: want})
		if writer.config.Reasoning != want {
			t.Errorf("%s reasoning = %s, want %s", provider, writer.config.Reasoning, want)
		}
	}
}
