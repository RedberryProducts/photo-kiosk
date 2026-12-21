// Package camera takes the booth's photos with a DSLR on USB through gphoto2.
package camera

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/process"
)

// ShotTimeout covers autofocus, the shutter and the USB download of a large JPEG.
const ShotTimeout = 6 * time.Second

const claimAttempts = 3

var (
	ErrNoFocus = errors.New("camera: the camera couldn't focus or is busy")
	ErrNoJPEG  = errors.New("camera: the camera didn't send a JPEG")
)

// Camera lets one shot at a time reach the camera: a second gphoto2 can't open the USB device.
type Camera struct {
	Command string
	turn    chan struct{}
}

func New(command string) *Camera {
	return &Camera{Command: command, turn: make(chan struct{}, 1)}
}

// Shoot takes one photo and returns it as a JPEG. The camera is switched to large JPEG for each shot, so a
// RAW setting left on the camera can't turn the download into a RAW file the browser can't show.
func (c *Camera) Shoot(ctx context.Context) ([]byte, error) {
	select {
	case c.turn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-c.turn }()

	for attempt := 1; ; attempt++ {
		res, err := process.Timeout(ShotTimeout).Run(ctx, c.Command,
			"--set-config-value", "imageformat=L",
			"--capture-image-and-download", "--stdout",
		)
		if err != nil {
			return nil, fmt.Errorf("camera: %w", err)
		}
		if res.Successful() {
			return jpeg(res.Output)
		}
		if !unclaimed(res) || attempt == claimAttempts {
			return nil, failure(res)
		}
		free(ctx)
	}
}

// free stops the macOS camera daemons that grab a camera as soon as it's plugged in. They restart within
// moments, so this runs right before the next try. Linux has neither, and killall just finds nothing...
func free(ctx context.Context) {
	_, _ = process.Run(ctx, "killall", "-9", "ptpcamerad", "mscamerad-xpc")
}

func unclaimed(res *process.Result) bool {
	return strings.Contains(res.ErrorOutput+res.Output, "Could not claim")
}

func failure(res *process.Result) error {
	out := res.ErrorOutput + res.Output
	if strings.Contains(out, "Device Busy") || strings.Contains(out, "I/O in progress") {
		return ErrNoFocus
	}
	if unclaimed(res) {
		return errors.New("camera: another program is holding the camera")
	}
	if strings.Contains(out, "No camera found") || strings.Contains(out, "*** Error: No camera") {
		return errors.New("camera: no camera is connected")
	}

	return fmt.Errorf("camera: gphoto2 exited with %d: %s", res.ExitCode, lastLine(out))
}

func jpeg(output string) ([]byte, error) {
	photo := []byte(output)
	if !bytes.HasPrefix(photo, []byte{0xff, 0xd8, 0xff}) {
		return nil, ErrNoJPEG
	}

	return photo, nil
}

func lastLine(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")

	return strings.TrimSpace(lines[len(lines)-1])
}
