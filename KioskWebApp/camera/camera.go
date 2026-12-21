package camera

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"go.laravel.com/process"
)

const ShotTimeout = 6 * time.Second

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
			live = live.stop()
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
				live = live.stop()
			}
		}
	}
}

func (c *Camera) shoot(ctx context.Context, deadline time.Time) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx)

	var claimErr error
	for {
		left := time.Until(deadline)
		if left < minShot {
			if claimErr != nil {
				return nil, claimErr
			}

			return nil, ErrNoTime
		}
		res, err := process.Timeout(left).Run(ctx, c.Command,
			"--set-config-value", "imageformat=S2",
			"--capture-image-and-download", "--stdout",
		)
		if err != nil {
			return nil, fmt.Errorf("camera: %w", err)
		}
		if res.Successful() && isJPEG(res.Output) {
			return []byte(res.Output), nil
		}
		claimErr = failure(res)
		if !unclaimed(res.ErrorOutput + res.Output) {
			return nil, claimErr
		}
		free(ctx)
		time.Sleep(min(claimPause, time.Until(deadline)))
	}
}

type liveView struct {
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
		return nil
	}
	go func() {
		for range running.Chunks(ctx) {
		}
	}()

	return &liveView{running: running, errors: errs}
}

func (l *liveView) stop() *liveView {
	if l == nil {
		return nil
	}
	_ = l.running.Signal(os.Interrupt)
	select {
	case <-l.running.Done():
	case <-time.After(liveStop):
		_, _ = l.running.Stop(0)
	}
	_, _ = l.running.Wait()

	return nil
}

func (l *liveView) finish(ctx context.Context) {
	_, _ = l.running.Wait()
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
	_, _ = process.Run(ctx, "killall", "-9", "ptpcamerad", "mscamerad-xpc")
}

func unclaimed(out string) bool {
	return strings.Contains(out, "Could not claim")
}

func failure(res *process.Result) error {
	out := res.ErrorOutput + res.Output
	if strings.Contains(out, "Device Busy") || strings.Contains(out, "I/O in progress") {
		return ErrNoFocus
	}
	if unclaimed(out) {
		return errors.New("camera: another program is holding the camera")
	}
	if strings.Contains(out, "No camera found") || strings.Contains(out, "*** Error: No camera") {
		return errors.New("camera: no camera is connected")
	}
	if res.Successful() {
		return fmt.Errorf("%w: %s", ErrNoJPEG, lastLine(out))
	}

	return fmt.Errorf("camera: gphoto2 exited with %d: %s", res.ExitCode, lastLine(out))
}

func isJPEG(output string) bool {
	return strings.HasPrefix(output, "\xff\xd8\xff")
}

func lastLine(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	line := strings.TrimSpace(lines[len(lines)-1])
	if len(line) > 200 {
		line = line[:200]
	}

	return strings.ToValidUTF8(line, "?")
}
