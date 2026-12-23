package printer

import (
	"errors"
	"runtime"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// poll(2), like a write to usblp, answers EINTR when a signal arrives while it waits.
func waitUnderSignals(t *testing.T, run func(func() error) error) error {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	thread, stop, stopped := unix.Gettid(), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			case <-time.After(time.Millisecond):
				_ = unix.Tgkill(unix.Getpid(), thread, unix.SIGURG)
			}
		}
	}()
	defer func() { close(stop); <-stopped }()

	return run(func() error {
		_, err := unix.Poll(nil, 200)
		return err
	})
}

func TestSignalsDoNotInterruptAWrite(t *testing.T) {
	if err := waitUnderSignals(t, func(call func() error) error { return call() }); !errors.Is(err, unix.EINTR) {
		t.Fatalf("an unprotected wait ended with %v, want EINTR", err)
	}
	if err := waitUnderSignals(t, uninterrupted); err != nil {
		t.Fatalf("a protected wait ended with %v", err)
	}
}
