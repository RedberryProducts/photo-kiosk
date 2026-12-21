package commands

import (
	"context"
	"time"

	"go.laravel.com/console"

	"app/power"
	"app/terminal"
)

// The longest pause between reconnection attempts.
const maxBackoff = 30 * time.Second

// KioskTerminal keeps this kiosk connected to the server so its web terminal can be opened and it can be rebooted.
type KioskTerminal struct{}

func (*KioskTerminal) Name() string { return "kiosk:terminal" }
func (*KioskTerminal) Description() string {
	return "Serve the web terminal and reboot requests from the server until stopped"
}
func (*KioskTerminal) LongRunning() bool { return true }

func (*KioskTerminal) Run(ctx context.Context, c *console.Console) error {
	backoff := time.Second
	for {
		err := terminal.Listen(ctx, func(kioskID int64) {
			backoff = time.Second
			c.Successf("Connected as kiosk %d.", kioskID)
		}, func() {
			c.Warn("The server asked for a reboot.")
			// The connection stays open after a failure, so the admin can try again.
			if err := power.Reboot(ctx); err != nil {
				c.Errorf("Could not reboot: %v.", err)
			}
		})
		if ctx.Err() != nil {
			return nil
		}

		c.Warnf("%v. Trying again in %s.", err, backoff)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}
