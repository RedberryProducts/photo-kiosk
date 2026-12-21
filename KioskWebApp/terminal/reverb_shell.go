package terminal

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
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
	shellPong   = "client-shell.pong"   // kiosk to browser: the shell is still here
	shellOutput = "client-shell.output" // kiosk to browser: screen bytes
	shellExit   = "client-shell.exit"   // kiosk to browser: the shell ended
)

// Reverb refuses messages over 10,000 bytes, and base64 makes the bytes a third larger.
const outputChunk = 6000

// A closed tab cannot say goodbye, so the browser pings every few seconds and this much silence ends the shell.
const browserSilence = 20 * time.Second

// Typed input waits here while the program in the foreground is not reading; more than this is dropped.
const inputBacklog = 256

// How long the shell's last output may take to arrive after the shell itself has gone.
const lastOutputWithin = 500 * time.Millisecond

// shellPayload is the data of every shell event; each event uses the fields it needs.
type shellPayload struct {
	Bytes string `json:"d,omitempty"` // base64
	Cols  uint16 `json:"cols,omitempty"`
	Rows  uint16 `json:"rows,omitempty"`
	At    int64  `json:"at,omitempty"` // ping and pong: Laravel Cloud's Reverb drops client events with empty data
}

// reverbShell runs at most one interactive shell for the browsers on the kiosk's channel.
type reverbShell struct {
	ctx  context.Context
	emit func(event string, payload shellPayload) error

	mu       sync.Mutex
	session  *shellSession
	watchdog *time.Timer
}

// shellSession is one running shell.
type shellSession struct {
	master *os.File
	end    context.CancelFunc
	exited chan struct{}
	input  chan []byte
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

	if s.session == nil {
		if event != shellResize || !s.start(payload.Cols, payload.Rows) {
			return
		}
	}
	s.watchdog.Reset(browserSilence)

	switch event {
	case shellResize:
		if err := resize(s.session.master, payload.Cols, payload.Rows); err != nil {
			slog.WarnContext(s.ctx, "Could not resize the terminal.", "error", err)
		}
	case shellPing:
		at := payload.At
		if at == 0 {
			at = time.Now().UnixMilli()
		}
		_ = s.send(shellPong, shellPayload{At: at})
	case shellInput:
		typed, err := base64.StdEncoding.DecodeString(payload.Bytes)
		if err != nil {
			slog.WarnContext(s.ctx, "Could not decode terminal input.", "error", err)
			return
		}
		// Never wait here: a program that is not reading must not hold up the events that end the shell.
		select {
		case s.session.input <- typed:
		default:
		}
	}
}

// current reports whether session is still the one this kiosk is serving.
func (s *reverbShell) current(session *shellSession) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.session == session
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
		slog.WarnContext(s.ctx, "Could not start the terminal shell.", "error", err)
		_ = s.send(shellOutput, shellPayload{Bytes: base64.StdEncoding.EncodeToString([]byte(err.Error() + "\r\n"))})
		_ = s.send(shellExit, shellPayload{})

		return false
	}

	session := &shellSession{master: master, end: end, exited: make(chan struct{}), input: make(chan []byte, inputBacklog)}
	s.session = session
	s.watchdog = time.AfterFunc(browserSilence, s.shutdown)

	go func() {
		// Writing blocks while the program in the foreground is not reading; closing master frees it.
		for {
			select {
			case typed := <-session.input:
				if _, err := master.Write(typed); err != nil {
					slog.WarnContext(s.ctx, "Could not write terminal input.", "error", err)
					return
				}
			case <-session.exited:
				return
			}
		}
	}()

	drained := make(chan struct{})
	go func() {
		defer close(drained)

		// Reading fails once nothing holds the terminal open any more.
		buffer := make([]byte, outputChunk)
		for {
			n, err := master.Read(buffer)
			// A shell that was replaced says nothing more: its bytes would land in the new terminal.
			if n > 0 && (!s.current(session) ||
				s.send(shellOutput, shellPayload{Bytes: base64.StdEncoding.EncodeToString(buffer[:n])}) != nil) {
				return
			}
			if err != nil {
				if !errors.Is(err, io.EOF) && !errors.Is(err, os.ErrClosed) {
					slog.DebugContext(s.ctx, "The terminal output reader ended.", "error", err)
				}
				return
			}
		}
	}()

	go func() {
		if err := cmd.Wait(); err != nil && ctx.Err() == nil {
			slog.WarnContext(s.ctx, "The terminal shell failed.", "error", err)
		}
		// The last output usually follows at once. A program left in the background keeps the terminal open,
		// so the reader never finishes on its own: the session still ends with the shell.
		select {
		case <-drained:
		case <-time.After(lastOutputWithin):
		}
		close(session.exited)

		s.mu.Lock()
		defer s.mu.Unlock()
		// Still this session: the shell ended on its own, so the browser must be told and nobody else will clean up.
		if s.session == session {
			_ = s.send(shellExit, shellPayload{})
			s.stop()
		}
	}()

	return true
}

// stop hangs up the shell. The caller holds the lock.
func (s *reverbShell) stop() {
	session := s.session
	if session == nil {
		return
	}

	s.session = nil
	s.watchdog.Stop()

	go func() {
		// Hang up first, while the terminal is still open, then give the programs a moment to leave.
		session.end()
		select {
		case <-session.exited:
		case <-time.After(3 * time.Second):
		}
		if err := session.master.Close(); err != nil {
			slog.WarnContext(s.ctx, "Could not close the terminal.", "error", err)
		}
	}()
}

func (s *reverbShell) send(event string, payload shellPayload) error {
	err := s.emit(event, payload)
	if err != nil {
		slog.WarnContext(s.ctx, "Could not send a terminal event.", "event", event, "error", err)
	}
	return err
}
