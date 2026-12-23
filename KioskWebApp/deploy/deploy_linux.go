//go:build linux

package deploy

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"sync/atomic"
	"syscall"
)

var running atomic.Bool

// Start runs the deploy script and returns without waiting for it: a deploy takes minutes and ends in a reboot.
// Without root it goes through doas, whose -n makes it fail rather than ask for a password.
func Start(ctx context.Context) error {
	if os.Geteuid() == 0 {
		return start(ctx, script)
	}

	return start(ctx, "doas", "-n", script)
}

func start(ctx context.Context, name string, args ...string) error {
	if !running.CompareAndSwap(false, true) {
		return errors.New("a deploy is already running")
	}

	// No context, a session of its own and the app's own log files: the script must outlive the app it replaces.
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		running.Store(false)
		return err
	}

	go func() {
		defer running.Store(false)
		if err := cmd.Wait(); err != nil {
			slog.ErrorContext(ctx, "The deploy failed.", "error", err)
			return
		}
		slog.InfoContext(ctx, "The deploy finished.")
	}()

	return nil
}
