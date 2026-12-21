package roast

import (
	"context"
	"errors"
	"fmt"

	"github.com/zendev-sh/goai/provider"
	"github.com/zendev-sh/goai/provider/google"
	"github.com/zendev-sh/goai/provider/openai"
)

type Provider string

const (
	Google Provider = "google"
	OpenAI Provider = "openai"
)

var ErrNotConfigured = errors.New("roast: AI_API_KEY is not set")

// Config picks the AI that writes roasts. An empty Model or Reasoning uses the provider's fast default.
type Config struct {
	Provider  Provider
	APIKey    string
	Model     string
	Reasoning string
}

func ParseProvider(value string) (Provider, error) {
	switch p := Provider(value); p {
	case Google, OpenAI:
		return p, nil
	default:
		return "", fmt.Errorf("unsupported AI provider %q, expected %q or %q", value, Google, OpenAI)
	}
}

func model(cfg Config) (provider.LanguageModel, map[string]any) {
	id := cfg.Model
	if id == "" {
		id = defaultModel(cfg.Provider)
	}

	if cfg.APIKey == "" {
		return unconfigured{id}, nil
	}

	reasoning := cfg.Reasoning
	if reasoning == "" {
		reasoning = defaultReasoning(cfg.Provider)
	}

	if cfg.Provider == OpenAI {
		return openai.Chat(id, openai.WithAPIKey(cfg.APIKey)), map[string]any{"reasoning_effort": reasoning}
	}

	return google.Chat(id, google.WithAPIKey(cfg.APIKey)), map[string]any{"google": geminiOptions(reasoning)}
}

func defaultModel(p Provider) string {
	if p == OpenAI {
		return "gpt-5.4-mini"
	}

	return "gemini-3.1-flash-lite"
}

// GoAI turns Gemini 3 thinking up to "high" by default; even "low" sometimes stalls past the booth's six-second budget...
func defaultReasoning(p Provider) string {
	if p == OpenAI {
		return "low"
	}

	return "minimal"
}

func geminiOptions(thinking string) map[string]any {
	categories := []string{
		"HARM_CATEGORY_HARASSMENT",
		"HARM_CATEGORY_HATE_SPEECH",
		"HARM_CATEGORY_SEXUALLY_EXPLICIT",
		"HARM_CATEGORY_DANGEROUS_CONTENT",
	}

	safety := make([]map[string]any, 0, len(categories))
	for _, category := range categories {
		safety = append(safety, map[string]any{"category": category, "threshold": "BLOCK_LOW_AND_ABOVE"})
	}

	return map[string]any{
		"thinkingConfig": map[string]any{"thinkingLevel": thinking},
		"safetySettings": safety,
	}
}

// Services are built for every console command, so a missing key must fail on use, not at startup...
type unconfigured struct{ id string }

func (u unconfigured) ModelID() string { return u.id }

func (unconfigured) DoGenerate(context.Context, provider.GenerateParams) (*provider.GenerateResult, error) {
	return nil, ErrNotConfigured
}

func (unconfigured) DoStream(context.Context, provider.GenerateParams) (*provider.StreamResult, error) {
	return nil, ErrNotConfigured
}
