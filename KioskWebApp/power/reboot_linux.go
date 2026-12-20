//go:build linux

package power

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
)

// Reboot restarts the machine. Without root it goes through doas, whose -n makes it fail rather than ask for a password.
func Reboot(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, rebootWithin)
	defer cancel()

	cmd := exec.CommandContext(ctx, "doas", "-n", "/sbin/reboot")
	if os.Geteuid() == 0 {
		cmd = exec.CommandContext(ctx, "/sbin/reboot")
	}

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, bytes.TrimSpace(out))
	}

	return nil
}
