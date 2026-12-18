package terminal

import (
	"context"
	"encoding/base64"
	"os"
	"sync"
	"time"
)

// The interactive terminal over Reverb: the browser and the kiosk exchange client events
// on the kiosk's own channel, so the server relays nothing and keeps no connection open.
const (
	shellInput  = "client-shell.input"  // browser to kiosk: typed bytes
	shellResize = "client-shell.resize" // browser to kiosk: columns and rows; the first one starts the shell
	shellPing   = "client-shell.ping"   // browser to kiosk: the terminal is still open
	shellClose  = "client-shell.close"  // browser to kiosk: the terminal was closed
	shellOutput = "client-shell.output" // kiosk to browser: screen bytes
	shellExit   = "client-shell.exit"   // kiosk to browser: the shell ended
)

// Reverb refuses messages over 10,000 bytes, and base64 makes the bytes a third larger.
const outputChunk = 6000

// A closed tab cannot say goodbye, so the browser pings every few seconds and this much silence ends the shell.
const browserSilence = 20 * time.Second

// shellPayload is the data of every shell event; each event uses the fields it needs.
type shellPayload struct {
	Bytes string `json:"d,omitempty"` // base64
	Cols  uint16 `json:"cols,omitempty"`
	Rows  uint16 `json:"rows,omitempty"`
}

// reverbShell runs at most one interactive shell for the browsers on the kiosk's channel.
type reverbShell struct {
	ctx  context.Context
	emit func(event string, payload shellPayload) error

	mu       sync.Mutex
	master   *os.File
	end      context.CancelFunc
	exited   chan struct{}
	watchdog *time.Timer
}

func newReverbShell(ctx context.Context, emit func(event string, payload shellPayload) error) *reverbShell {
	return &reverbShell{ctx: ctx, emit: emit}
}

// handle reacts to one event from a browser.
func (s *reverbShell) handle(event string, payload shellPayload) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if event == shellClose {
		s.stop()

		return
	}

	if s.master == nil {
		if event != shellResize || !s.start(payload.Cols, payload.Rows) {
			return
		}
	}
	s.watchdog.Reset(browserSilence)

	switch event {
	case shellResize:
		resize(s.master, payload.Cols, payload.Rows)
	case shellInput:
		if typed, err := base64.StdEncoding.DecodeString(payload.Bytes); err == nil {
			_, _ = s.master.Write(typed)
		}
	}
}

// shutdown ends the shell when the connection to Reverb is lost.
func (s *reverbShell) shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stop()
}

func (s *reverbShell) start(cols, rows uint16) bool {
	if cols == 0 || rows == 0 {
		cols, rows = 80, 24
	}

	ctx, end := context.WithCancel(s.ctx)
	master, cmd, err := startShell(ctx, cols, rows)
	if err != nil {
		end()
		_ = s.emit(shellOutput, shellPayload{Bytes: base64.StdEncoding.EncodeToString([]byte(err.Error() + "\r\n"))})
		_ = s.emit(shellExit, shellPayload{})

		return false
	}

	exited := make(chan struct{})
	s.master, s.end, s.exited = master, end, exited
	s.watchdog = time.AfterFunc(browserSilence, s.shutdown)

	go func() {
		// Reading fails once the shell exits.
		buffer := make([]byte, outputChunk)
		for {
			n, err := master.Read(buffer)
			if n > 0 && s.emit(shellOutput, shellPayload{Bytes: base64.StdEncoding.EncodeToString(buffer[:n])}) != nil {
				break
			}
			if err != nil {
				break
			}
		}
		_ = cmd.Wait()
		close(exited)
		_ = s.emit(shellExit, shellPayload{})

		s.mu.Lock()
		defer s.mu.Unlock()
		// Still this session: the shell ended on its own, so nobody else will clean up.
		if s.master == master {
			s.stop()
		}
	}()

	return true
}

// stop hangs up the shell. The caller holds the lock.
func (s *reverbShell) stop() {
	if s.master == nil {
		return
	}

	master, end, exited := s.master, s.end, s.exited
	s.master, s.end, s.exited = nil, nil, nil
	s.watchdog.Stop()

	go func() {
		// Hang up first, while the terminal is still open, then give the programs a moment to leave.
		end()
		select {
		case <-exited:
		case <-time.After(3 * time.Second):
		}
		master.Close()
	}()
}
