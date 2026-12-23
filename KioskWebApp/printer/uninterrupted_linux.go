package printer

import (
	"fmt"
	"runtime"

	"golang.org/x/sys/unix"
)

// uninterrupted runs call with every signal held back from its thread, including the ones Go's scheduler
// sends itself. The usblp driver answers EINTR when a signal arrives while it waits for a transfer it has
// already handed to USB, so sending the data again, as os.File does, prints it twice.
func uninterrupted(call func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var all, before unix.Sigset_t
	for i := range all.Val {
		all.Val[i] = ^all.Val[i]
	}
	if err := unix.PthreadSigmask(unix.SIG_SETMASK, &all, &before); err != nil {
		return fmt.Errorf("holding back signals: %w", err)
	}
	defer unix.PthreadSigmask(unix.SIG_SETMASK, &before, nil)

	return call()
}
