//go:build !linux

package terminal

import (
	"context"
	"errors"
	"os"
	"os/exec"
)

func startShell(context.Context, uint16, uint16) (*os.File, *exec.Cmd, error) {
	return nil, nil, errors.New("terminal: the interactive shell needs Linux")
}

func resize(*os.File, uint16, uint16) error { return nil }
