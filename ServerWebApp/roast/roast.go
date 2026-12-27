package roast

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/ai"
)

const (
	BreakUp       = "BREAK_UP"
	BrokenPromise = "BROKEN_PROMISE"
	WorkBreakdown = "WORK_BREAKDOWN"
	SomethingElse = "SOMETHING_ELSE"
)

var Themes = []string{BreakUp, BrokenPromise, WorkBreakdown, SomethingElse}

// The booth asks for the next guest's roast ahead of time, so the model can take longer than a run leaves it...
const timeout = 20 * time.Second

//go:embed prompt/system.txt
var systemPrompt string

type Seed struct {
	Theme string   `json:"theme"`
	Cue   string   `json:"cue,omitzero"`
	Avoid []string `json:"avoid"`
}

// Packet is the output system.txt describes, one field per line; the descriptions say which line goes where.
type Packet struct {
	Setup      string `json:"setup" description:"Line 1 of the roast"`
	Beat       string `json:"beat" description:"Line 2 of the roast"`
	Punchline  string `json:"punchline" description:"Line 3 of the roast"`
	ItemA      string `json:"item_a" description:"Charges: the first of two short concrete items without the label"`
	ItemB      string `json:"item_b" description:"Charges: the second of two short concrete items without the label"`
	Condition  string `json:"condition" description:"Condition: the guest's predicament with one added sting and without the label"`
	Repair     string `json:"repair" description:"Repair: one small funny action they could take and without the label"`
	Warranty   string `json:"warranty" description:"Warranty: a playful exception rooted in the same behaviour and without the label"`
	BrightSide string `json:"bright_side" description:"Good part: a specific warm truth that leaves the guest feeling liked and without the label"`
}

type Writer struct{ config Config }

func NewWriter(cfg Config) *Writer {
	if cfg.Model == "" {
		cfg.Model = defaultModel(cfg.Provider)
	}
	if cfg.Reasoning == "" {
		cfg.Reasoning = defaultReasoning(cfg.Provider)
	}
	return &Writer{config: cfg}
}

func (w *Writer) Model() string { return w.config.Model }

func (w *Writer) Write(ctx context.Context, seed Seed) (Packet, error) {
	cfg := w.config
	if cfg.APIKey == "" {
		return Packet{}, ErrNotConfigured
	}
	prompt, err := seedJSON(seed)
	if err != nil {
		return Packet{}, err
	}
	request := ai.Structured[Packet](prompt).
		Instructions(systemPrompt).
		Provider(cfg.target()).
		Model(ai.ModelID(cfg.Model)).
		Reasoning(ai.ReasoningEffort(cfg.Reasoning)).
		Timeout(timeout)
	if cfg.Provider == OpenAI {
		request = request.Option("store", false)
	} else {
		request = request.Option("gemini", map[string]any{"store": false, "safety_settings": geminiSafety()})
	}
	result, err := request.Run(ctx)
	if err != nil {
		return Packet{}, fmt.Errorf("roast: generating: %w", err)
	}
	return result.Output, nil
}

// seedJSON is the whole user message: system.txt tells the model to read the seed from the supplied JSON.
func seedJSON(seed Seed) (string, error) {
	if seed.Avoid == nil {
		seed.Avoid = []string{}
	}

	encoded, err := json.MarshalIndent(seed, "", "  ")
	if err != nil {
		return "", fmt.Errorf("roast: encoding seed: %w", err)
	}

	return string(encoded), nil
}
