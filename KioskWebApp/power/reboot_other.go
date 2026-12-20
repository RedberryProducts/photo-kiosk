//go:build !linux

package power

import (
	"context"
	"errors"
)

// Reboot does nothing here, so a developer's machine never restarts.
func Reboot(context.Context) error {
	return errors.New("rebooting needs Linux")
}
