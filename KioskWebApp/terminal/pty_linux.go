//go:build linux

package terminal

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// startShell runs a login shell on a new pseudo-terminal and returns the side this process reads and writes.
// A pseudo-terminal is what lets full-screen programs such as vim and top draw and read keys.
func startShell(ctx context.Context, cols, rows uint16) (*os.File, *exec.Cmd, error) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}

	fd := int(master.Fd())
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		master.Close()

		return nil, nil, err
	}

	number, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		master.Close()

		return nil, nil, err
	}

	slave, err := os.OpenFile("/dev/pts/"+strconv.Itoa(number), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		master.Close()

		return nil, nil, err
	}
	defer slave.Close()

	if err := resize(master, cols, rows); err != nil {
		master.Close()
		return nil, nil, fmt.Errorf("setting the initial terminal size: %w", err)
	}

	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}

	cmd := exec.CommandContext(ctx, shell, "-l")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	// A new session with the pseudo-terminal as its controlling terminal, so Ctrl+C reaches the running program.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	// When the browser leaves, hang up like a closed terminal window would, so nothing keeps running unattended.
	// The program in the foreground is signalled too, because not every shell passes the hangup on,
	// and terminated as well, because a kiosk process started with nohup makes its children ignore hangups.
	cmd.Cancel = func() error {
		if foreground, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP); err == nil && foreground > 0 {
			_ = unix.Kill(-foreground, unix.SIGHUP)
			_ = unix.Kill(-foreground, unix.SIGTERM)
		}

		return cmd.Process.Signal(unix.SIGHUP)
	}
	cmd.WaitDelay = 2 * time.Second

	if err := cmd.Start(); err != nil {
		master.Close()

		return nil, nil, err
	}

	return master, cmd, nil
}

func resize(master *os.File, cols, rows uint16) error {
	return unix.IoctlSetWinsize(int(master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: cols, Row: rows})
}
