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

	ended := shell.session.exited
	shell.handle(shellClose, shellPayload{})

	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("closing the terminal did not end the shell")
	}
}

func collectShell(ctx context.Context) (*reverbShell, chan shellEvent) {
	events := make(chan shellEvent, 4096)

	return newReverbShell(ctx, func(event string, payload shellPayload) error {
		events <- shellEvent{event, payload}

		return nil
	}), events
}

func TestAPasteNobodyReadsDoesNotHoldUpClosingTheTerminal(t *testing.T) {
	shell, _ := collectShell(context.Background())
	defer shell.shutdown()

	shell.handle(shellResize, shellPayload{Cols: 100, Rows: 30})
	// The shell is not reading while sleep runs, so the terminal's own buffer fills up.
	shell.handle(shellInput, shellPayload{Bytes: base64.StdEncoding.EncodeToString([]byte("sleep 60\n"))})
	time.Sleep(500 * time.Millisecond)

	paste := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 4000)))
	handled := make(chan struct{})
	go func() {
		for range 2 * inputBacklog {
			shell.handle(shellInput, shellPayload{Bytes: paste})
		}
		close(handled)
	}()
	select {
	case <-handled:
	case <-time.After(5 * time.Second):
		t.Fatal("handling input waited for a program that is not reading")
	}

	ended := shell.session.exited
	shell.handle(shellClose, shellPayload{})
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("closing the terminal did not end the shell")
	}
}

func TestAReplacedShellDoesNotEndTheNewTerminal(t *testing.T) {
	shell, events := collectShell(context.Background())
	defer shell.shutdown()

	shell.handle(shellResize, shellPayload{Cols: 100, Rows: 30})
	first := shell.session.exited
	shell.handle(shellClose, shellPayload{})
	shell.handle(shellResize, shellPayload{Cols: 100, Rows: 30})

	<-first
	// Let anything the first shell still wanted to say arrive.
	time.Sleep(300 * time.Millisecond)
	for {
		select {
		case event := <-events:
			if event.name == shellExit {
				t.Fatal("the shell that was closed told the new terminal it had ended")
			}

			continue
		default:
		}

		break
	}

	shell.handle(shellInput, shellPayload{Bytes: base64.StdEncoding.EncodeToString([]byte("exit\n"))})
	deadline := time.After(10 * time.Second)
	for {
		select {
		case event := <-events:
			if event.name == shellExit {
				return
			}
		case <-deadline:
			t.Fatal("a shell that ended on its own did not say so")
		}
	}
}

func TestTheShellAnswersPings(t *testing.T) {
	shell, events := collectShell(context.Background())
	defer shell.shutdown()

	// No shell, no answer: the browser must see that nothing is running.
	shell.handle(shellPing, shellPayload{})
	shell.handle(shellResize, shellPayload{Cols: 100, Rows: 30})
	shell.handle(shellPing, shellPayload{At: 1234})

	deadline := time.After(5 * time.Second)
	for {
		select {
		case event := <-events:
			if event.name == shellPong {
				// Laravel Cloud's Reverb drops client events with empty data, so a pong must carry something.
				if event.payload.At != 1234 {
					t.Errorf("the pong carried at=%d, want the ping's 1234", event.payload.At)
				}

				return
			}
		case <-deadline:
			t.Fatal("the shell did not answer a ping")
		}
	}
}

func TestAPongIsNeverEmpty(t *testing.T) {
	shell, events := collectShell(context.Background())
	defer shell.shutdown()

	shell.handle(shellResize, shellPayload{Cols: 100, Rows: 30})
	// An older browser pings with empty data; the answer still has to get through.
	shell.handle(shellPing, shellPayload{})

	deadline := time.After(5 * time.Second)
	for {
		select {
		case event := <-events:
			if event.name == shellPong {
				if event.payload.At == 0 {
					t.Error("the pong was empty")
				}

				return
			}
		case <-deadline:
			t.Fatal("the shell did not answer a ping")
		}
	}
}

func TestTheSessionEndsWithTheShellEvenIfABackgroundProgramKeepsTheTerminal(t *testing.T) {
	shell, events := collectShell(context.Background())
	defer shell.shutdown()

	shell.handle(shellResize, shellPayload{Cols: 100, Rows: 30})
	shell.handle(shellInput, shellPayload{Bytes: base64.StdEncoding.EncodeToString([]byte("sleep 30 &\nexit\n"))})

	deadline := time.After(10 * time.Second)
	for {
		select {
		case event := <-events:
			if event.name == shellExit {
				return
			}
		case <-deadline:
			t.Fatal("the shell exited, but the session waited for the program it left behind")
		}
	}
}
