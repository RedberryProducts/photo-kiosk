//go:build linux

package terminal

import (
	"bytes"
	"context"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestShellRunsOnATerminalAndHangsUpItsPrograms(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	master, cmd, err := startShell(ctx, 100, 30)
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()

	output := make(chan []byte, 64)
	go func() {
		for {
			buffer := make([]byte, 4096)
			n, err := master.Read(buffer)
			if n > 0 {
				output <- buffer[:n]
			}
			if err != nil {
				close(output)

				return
			}
		}
	}()

	if _, err := master.Write([]byte("stty size; sleep 300\n")); err != nil {
		t.Fatal(err)
	}

	var seen []byte
	deadline := time.After(10 * time.Second)
	for !bytes.Contains(seen, []byte("30 100")) {
		select {
		case chunk, ok := <-output:
			if !ok {
				t.Fatalf("shell closed early, output: %q", seen)
			}
			seen = append(seen, chunk...)
		case <-deadline:
			t.Fatalf("terminal size never printed, output: %q", seen)
		}
	}

	// Wait for the shell to put the program in the foreground.
	program := cmd.Process.Pid
	for range 50 {
		if program, _ = unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPGRP); program != cmd.Process.Pid {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if program == cmd.Process.Pid {
		t.Fatal("the shell never started the program")
	}

	cancel()
	_ = cmd.Wait()

	for range 30 {
		if unix.Kill(program, 0) == unix.ESRCH {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("the program started in the shell kept running after the session ended")
}
