package camera

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"go.laravel.com/process"
)

const ShotTimeout = 14 * time.Second

const (
	claimPause = 250 * time.Millisecond
	LiveRetry  = 500 * time.Millisecond
	liveStop   = 2 * time.Second
	LiveIdle   = 5 * time.Second
	minShot    = time.Second
)

var (
	ErrNoFocus = errors.New("camera: the camera couldn't focus or is busy")
	ErrNoJPEG  = errors.New("camera: the camera didn't send a JPEG")
	ErrNoTime  = errors.New("camera: no time left to take the shot")
)

type Camera struct {
	Command string

	start   sync.Once
	shots   chan shot
	changed chan struct{}

	mu       sync.Mutex
	watchers map[chan []byte]struct{}
}

type shot struct {
	ctx      context.Context
	deadline time.Time
	reply    chan shotResult
}

type shotResult struct {
	photo []byte
	err   error
}

func New(command string) *Camera {
	return &Camera{
		Command:  command,
		shots:    make(chan shot),
		changed:  make(chan struct{}, 1),
		watchers: map[chan []byte]struct{}{},
	}
}

func (c *Camera) Shoot(ctx context.Context) ([]byte, error) {
	c.run(ctx)
	deadline := time.Now().Add(ShotTimeout)
	req := shot{ctx: ctx, deadline: deadline, reply: make(chan shotResult, 1)}
	select {
	case c.shots <- req:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(time.Until(deadline)):
		return nil, ErrNoTime
	}

	res := <-req.reply

	return res.photo, res.err
}

func (c *Camera) Watch(ctx context.Context) (frames <-chan []byte, leave func()) {
	c.run(ctx)
	feed := make(chan []byte, 1)
	c.mu.Lock()
	c.watchers[feed] = struct{}{}
	c.mu.Unlock()
	c.notify()

	return feed, func() {
		c.mu.Lock()
		delete(c.watchers, feed)
		c.mu.Unlock()
		c.notify()
	}
}

func (c *Camera) run(ctx context.Context) {
	c.start.Do(func() { go c.loop(context.WithoutCancel(ctx)) })
}

func (c *Camera) loop(ctx context.Context) {
	var live *liveView
	var retry <-chan time.Time

	for {
		if live == nil && retry == nil && c.watched() {
			live = c.startLive(ctx)
			if live == nil {
				retry = time.After(LiveRetry)
			}
		}
		var ended <-chan struct{}
		if live != nil {
			ended = live.running.Done()
		}

		select {
		case req := <-c.shots:
			live = live.stop(ctx)
			photo, err := c.shoot(req.ctx, req.deadline)
			req.reply <- shotResult{photo, err}
		case <-ended:
			live.finish(ctx)
			live = nil
			retry = time.After(LiveRetry)
		case <-retry:
			retry = nil
		case <-c.changed:
			if !c.watched() {
				live = live.stop(ctx)
			}
		}
	}
}

func (c *Camera) shoot(ctx context.Context, deadline time.Time) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx)

	// gphoto2 creates a temporary file in its working directory even with --stdout.
	dir, err := os.MkdirTemp("", "kiosk-shot-")
	if err != nil {
		return nil, fmt.Errorf("camera: create capture directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			slog.WarnContext(ctx, "Could not remove the capture directory.", "error", err)
		}
	}()

	var claimErr error
	for attempt := 1; ; attempt++ {
		left := time.Until(deadline)
		if left < minShot {
			if claimErr != nil {
				return nil, claimErr
			}

			return nil, ErrNoTime
		}
		res, err := process.Dir(dir).Timeout(left).Run(ctx, c.Command,
			"--set-config-value", "imageformat=S2",
			"--capture-image-and-download", "--stdout",
		)
		if err != nil {
			return nil, processFailure(res, err)
		}
		if res.Successful() && isJPEG(res.Output) {
			return []byte(res.Output), nil
		}
		claimErr = failure(res)
		if !unclaimed(res.ErrorOutput + res.Output) {
			return nil, claimErr
		}
		slog.WarnContext(ctx, "Retrying the camera shot.", "attempt", attempt, "error", failure(res))
		free(ctx)
		time.Sleep(min(claimPause, time.Until(deadline)))
	}
}

type liveView struct {
	command string
	running *process.Running
	errors  *bytes.Buffer
}

func (c *Camera) startLive(ctx context.Context) *liveView {
	errs := &bytes.Buffer{}
	running, err := process.Stdout(NewFrameSplitter(c.publish)).
		Stderr(errs).
		Quietly().
		Timeout(0).
		IdleTimeout(LiveIdle).
		Start(ctx, c.Command, "--capture-movie", "--stdout")
	if err != nil {
		slog.WarnContext(ctx, "Could not start the camera preview.", "error", processFailure(nil, err))
		return nil
	}
	go func() {
		for range running.Chunks(ctx) {
		}
	}()

	return &liveView{command: c.Command + " --capture-movie --stdout", running: running, errors: errs}
}

func (l *liveView) stop(ctx context.Context) *liveView {
	if l == nil {
		return nil
	}
	if err := l.running.Signal(os.Interrupt); err != nil && !errors.Is(err, os.ErrProcessDone) {
		slog.WarnContext(ctx, "Could not interrupt the camera preview.", "error", err)
	}
	select {
	case <-l.running.Done():
	case <-time.After(liveStop):
		if _, err := l.running.Stop(0); err != nil {
			slog.WarnContext(ctx, "Could not stop the camera preview.", "error", processFailure(nil, err), "stderr", l.errors.String())
		}
	}
	if _, err := l.running.Wait(); err != nil {
		slog.WarnContext(ctx, "Could not wait for the camera preview.", "error", processFailure(nil, err), "stderr", l.errors.String())
	}

	return nil
}

func (l *liveView) finish(ctx context.Context) {
	res, err := l.running.Wait()
	details := process.Result{Command: l.command, ExitCode: -1}
	if res != nil {
		details = *res
	}
	details.ErrorOutput = l.errors.String()
	if err != nil || details.Failed() || details.ErrorOutput != "" {
		slog.WarnContext(ctx, "The camera preview ended.", "error", processFailure(&details, err))
	}
	if unclaimed(l.errors.String()) {
		free(ctx)
	}
}

func (c *Camera) watched() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.watchers) > 0
}

func (c *Camera) notify() {
	select {
	case c.changed <- struct{}{}:
	default:
	}
}

func (c *Camera) publish(frame []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for feed := range c.watchers {
		select {
		case <-feed:
		default:
		}
		feed <- frame
	}
}

func free(ctx context.Context) {
	res, err := process.Run(ctx, "killall", "-9", "ptpcamerad", "mscamerad-xpc")
	if err != nil || res.Failed() {
		slog.WarnContext(ctx, "Could not release the camera.", "error", processFailure(res, err))
	}
}

func unclaimed(out string) bool {
	return strings.Contains(out, "Could not claim")
}

func failure(res *process.Result) error {
	out := res.ErrorOutput + res.Output
	if strings.Contains(out, "Device Busy") || strings.Contains(out, "I/O in progress") {
		return errors.Join(ErrNoFocus, processFailure(res, nil))
	}
	if unclaimed(out) {
		return fmt.Errorf("camera: another program is holding the camera: %w", processFailure(res, nil))
	}
	if strings.Contains(out, "No camera found") || strings.Contains(out, "*** Error: No camera") {
		return fmt.Errorf("camera: no camera is connected: %w", processFailure(res, nil))
	}
	if res.Successful() {
		return errors.Join(ErrNoJPEG, processFailure(res, nil))
	}

	return processFailure(res, nil)
}

func isJPEG(output string) bool {
	return strings.HasPrefix(output, "\xff\xd8\xff")
}

// Process errors keep their original type while including all captured diagnostics.
type commandFailure struct {
	result *process.Result
	cause  error
}

func processFailure(res *process.Result, err error) error {
	if res == nil {
		if timeout, ok := errors.AsType[*process.TimeoutError](err); ok {
			res = timeout.Result
		}
		if exited, ok := errors.AsType[*process.ExitError](err); ok {
			res = exited.Result
		}
	}
	if res == nil {
		return fmt.Errorf("camera: %w", err)
	}
	if err == nil && res.Failed() {
		err = &process.ExitError{Result: res}
	}
	return &commandFailure{result: res, cause: err}
}

func (e *commandFailure) Error() string {
	res := e.result
	stdout := res.Output
	if !utf8.ValidString(stdout) || strings.ContainsRune(stdout, 0) {
		stdout = fmt.Sprintf("<%d bytes of binary data; prefix: % x>", len(stdout), []byte(stdout[:min(len(stdout), 16)]))
	}
	message := fmt.Sprintf("camera: command %q exited with %d; stderr: %s; stdout: %s", res.Command, res.ExitCode, res.ErrorOutput, stdout)
	if timeout, ok := errors.AsType[*process.TimeoutError](e.cause); ok {
		return fmt.Sprintf("%s; timeout: %s; idle: %t", message, timeout.Timeout, timeout.Idle)
	}
	if _, ok := errors.AsType[*process.ExitError](e.cause); e.cause != nil && !ok {
		return fmt.Sprintf("%s; error: %v", message, e.cause)
	}
	return message
}

func (e *commandFailure) Unwrap() error {
	return e.cause
}
