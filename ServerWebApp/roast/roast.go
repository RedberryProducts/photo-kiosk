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

// Shapes are the ways system.txt can build a roast.
var Shapes = []string{"story", "diagnosis"}

// The booth locks the roast about seven seconds into a session, so the model gets one short deadline...
const timeout = 4500 * time.Millisecond

//go:embed prompt/system.txt
var systemPrompt string

type Seed struct {
	Theme string   `json:"theme"`
	Scene string   `json:"scene,omitzero"`
	Shape string   `json:"shape,omitzero"`
	Avoid []string `json:"avoid"`
}

type Packet struct {
	Setup      string `json:"setup"`
	Beat       string `json:"beat"`
	Punchline  string `json:"punchline"`
	ItemA      string `json:"item_a"`
	ItemB      string `json:"item_b"`
	Condition  string `json:"condition"`
	Repair     string `json:"repair"`
	Warranty   string `json:"warranty"`
	BrightSide string `json:"bright_side"`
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
