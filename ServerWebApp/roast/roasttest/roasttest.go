package roasttest

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/zendev-sh/goai/provider"

	"app/roast"
)

type Call struct {
	System string
	Prompt string
}

// Fake answers every call with Answer encoded as JSON and records each call.
type Fake struct {
	Answer any
	Err    error
	Calls  []Call
}

func (f *Fake) Writer() *roast.Writer {
	return roast.WriterFor(f)
}

func (*Fake) ModelID() string { return "fake" }

func (f *Fake) DoGenerate(_ context.Context, params provider.GenerateParams) (*provider.GenerateResult, error) {
	call := Call{System: params.System}
	for _, msg := range params.Messages {
		for _, part := range msg.Content {
			call.Prompt += part.Text
		}
	}
	f.Calls = append(f.Calls, call)

	if f.Err != nil {
		return nil, f.Err
	}
	if f.Answer == nil {
		return nil, errors.New("roasttest: no answer to give")
	}

	text, err := json.Marshal(f.Answer)
	if err != nil {
		return nil, err
	}

	return &provider.GenerateResult{Text: string(text), FinishReason: provider.FinishStop}, nil
}

func (*Fake) DoStream(context.Context, provider.GenerateParams) (*provider.StreamResult, error) {
	return nil, errors.New("roasttest: streaming is not faked")
}
