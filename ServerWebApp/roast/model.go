package roast

import (
	"errors"
	"fmt"

	"go.laravel.com/ai"
)

type Provider string

const (
	Google Provider = "gemini"
	OpenAI Provider = "openai"
)

var ErrNotConfigured = errors.New("roast: the AI provider API key is not set")

// Config picks the AI that writes roasts. An empty Model or Reasoning uses the provider's fast default.
type Config struct {
	Provider  Provider
	APIKey    string
	Model     string
	Reasoning string
}

func ParseProvider(value string) (Provider, error) {
	switch p := Provider(value); p {
	case "google": // Existing kiosk deployments.
		return Google, nil
	case Google, OpenAI:
		return p, nil
	default:
		return "", fmt.Errorf("unsupported AI provider %q, expected %q or %q", value, Google, OpenAI)
	}
}

func defaultModel(p Provider) string {
	if p == OpenAI {
		return "gpt-5.4-mini"
	}

	return "gemini-3.1-flash-lite"
}

func defaultReasoning(p Provider) string {
	if p == OpenAI {
		return "low"
	}

	return "minimal"
}

// Gemini Interactions accepts per-category safety settings on the request.
func geminiSafety() []map[string]string {
	var settings []map[string]string
	for _, category := range []string{"harassment", "hate_speech", "sexually_explicit", "dangerous_content"} {
		settings = append(settings, map[string]string{"type": category, "threshold": "block_low_and_above"})
	}
	return settings
}

func (cfg Config) target() ai.ProviderTarget {
	if cfg.Provider == OpenAI {
		return ai.OpenAI(cfg.APIKey)
	}
	return ai.Gemini(cfg.APIKey)
}
