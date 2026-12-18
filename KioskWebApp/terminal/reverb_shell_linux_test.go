//go:build linux

package terminal

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

type shellEvent struct {
	name    string
	payload shellPayload
}

func TestTheReverbShellStartsOnResizeAnswersInputAndEndsOnClose(t *testing.T) {
	events := make(chan shellEvent, 256)
	shell := newReverbShell(context.Background(), func(event string, payload shellPayload) error {
		events <- shellEvent{event, payload}

		return nil
	})
	defer shell.shutdown()

	// Input before the first resize is ignored: there is no shell to type into yet.
	shell.handle(shellInput, shellPayload{Bytes: base64.StdEncoding.EncodeToString([]byte("echo too-early\n"))})

	shell.handle(shellResize, shellPayload{Cols: 100, Rows: 30})
	shell.handle(shellInput, shellPayload{Bytes: base64.StdEncoding.EncodeToString([]byte("echo answer-$((40+2))\n"))})

	var screen strings.Builder
	deadline := time.After(10 * time.Second)
	for !strings.Contains(screen.String(), "answer-42") {
		select {
		case event := <-events:
			if event.name != shellOutput {
				t.Fatalf("unexpected %s before the answer, screen: %q", event.name, screen.String())
			}
			if len(event.payload.Bytes) > 10000 {
				t.Fatalf("an output event of %d bytes is over Reverb's limit", len(event.payload.Bytes))
			}
			chunk, err := base64.StdEncoding.DecodeString(event.payload.Bytes)
			if err != nil {
				t.Fatal(err)
			}
			screen.Write(chunk)
		case <-deadline:
			t.Fatalf("the shell never answered, screen: %q", screen.String())
		}
	}
	if strings.Contains(screen.String(), "too-early") {
		t.Fatal("input sent before the shell started reached it")
	}

	shell.handle(shellClose, shellPayload{})

	deadline = time.After(10 * time.Second)
	for {
		select {
		case event := <-events:
			if event.name == shellExit {
				return
			}
		case <-deadline:
			t.Fatal("closing the terminal did not end the shell")
		}
	}
}
