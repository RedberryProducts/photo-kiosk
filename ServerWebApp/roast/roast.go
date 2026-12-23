package roast

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/zendev-sh/goai"
	"github.com/zendev-sh/goai/provider"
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
	Setup      string `json:"setup" jsonschema:"description=Line 1 of the roast"`
	Beat       string `json:"beat" jsonschema:"description=Line 2 of the roast"`
	Punchline  string `json:"punchline" jsonschema:"description=Line 3 of the roast"`
	ItemA      string `json:"item_a" jsonschema:"description=Charges: the first of two short concrete items without the label"`
	ItemB      string `json:"item_b" jsonschema:"description=Charges: the second of two short concrete items without the label"`
	Condition  string `json:"condition" jsonschema:"description=Condition: the guest's predicament with one added sting and without the label"`
	Repair     string `json:"repair" jsonschema:"description=Repair: one small funny action they could take and without the label"`
	Warranty   string `json:"warranty" jsonschema:"description=Warranty: a playful exception rooted in the same behaviour and without the label"`
	BrightSide string `json:"bright_side" jsonschema:"description=Good part: a specific warm truth that leaves the guest feeling liked and without the label"`
}

type Writer struct {
	language provider.LanguageModel
	options  map[string]any
}

func NewWriter(cfg Config) *Writer {
	language, options := model(cfg)

	return &Writer{language: language, options: options}
}

func WriterFor(language provider.LanguageModel) *Writer {
	return &Writer{language: language}
}

func (w *Writer) Model() string {
	return w.language.ModelID()
}

func (w *Writer) Write(ctx context.Context, seed Seed) (Packet, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	prompt, err := seedJSON(seed)
	if err != nil {
		return Packet{}, err
	}

	written, err := goai.GenerateObject[Packet](ctx, w.language, w.generateOptions(prompt)...)
	if err != nil {
		return Packet{}, fmt.Errorf("roast: generating: %w", err)
	}

	return written.Object, nil
}

func (w *Writer) generateOptions(prompt string) []goai.Option {
	opts := []goai.Option{
		goai.WithSystem(systemPrompt),
		goai.WithPrompt(prompt),
		goai.WithSchemaName("roast"),
		goai.WithMaxRetries(0),
	}
	if w.options != nil {
		opts = append(opts, goai.WithProviderOptions(w.options))
	}

	return opts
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
