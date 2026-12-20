// Package power restarts the kiosk machine.
package power

import "time"

// How long the reboot command may take before it counts as failed.
const rebootWithin = 10 * time.Second
