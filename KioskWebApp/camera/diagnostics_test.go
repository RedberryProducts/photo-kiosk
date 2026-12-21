package camera

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	"go.laravel.com/process"
)

func TestCameraFailuresKeepAllCommandOutput(t *testing.T) {
	for _, message := range []string{
		"PTP Device Busy",
		"Could not claim the USB device",
		"No camera found",
		"Unexpected camera failure",
	} {
		t.Run(message, func(t *testing.T) {
			res := &process.Result{
				Command:     "custom-gphoto2 --capture-image-and-download --stdout",
				ExitCode:    7,
				Output:      "stdout diagnostics",
				ErrorOutput: message + "\nUSB diagnostic details\nfinal line",
			}
			err := failure(res)
			for _, want := range []string{res.Command, "exited with 7", res.Output, res.ErrorOutput} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q is missing %q", err, want)
				}
			}
			if message == "PTP Device Busy" && !errors.Is(err, ErrNoFocus) {
				t.Error("the failure no longer identifies a focus error")
			}
			if exited, ok := errors.AsType[*process.ExitError](err); !ok || exited.Result != res {
				t.Error("the original process result is not available")
			}
		})
	}
}

func TestCameraTimeoutKeepsDiagnosticsBeyondTheFrameworkLimit(t *testing.T) {
	stderr := "original USB error\n" + strings.Repeat("camera diagnostics\n", 200) + "final line"
	timeout := &process.TimeoutError{
		Result:  &process.Result{Command: "gphoto2 --stdout", ExitCode: -1, ErrorOutput: stderr},
		Timeout: 6 * time.Second,
	}
	err := processFailure(nil, timeout)
	if !errors.Is(err, timeout) {
		t.Fatal("the original timeout was lost")
	}
	for _, want := range []string{stderr, "timeout: 6s", "idle: false"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the timeout is missing %q", want)
		}
	}
}

func TestCameraDiagnosticsDoNotDumpBinaryPhotos(t *testing.T) {
	photo := "\xff\xd8\xff" + strings.Repeat("private photo data", 200)
	err := failure(&process.Result{
		Command: "gphoto2 --stdout", ExitCode: 1, Output: photo, ErrorOutput: "USB transfer failed",
	})
	if strings.Contains(err.Error(), photo) || strings.Contains(err.Error(), strings.Repeat("private photo data", 2)) {
		t.Fatal("the error includes the photo contents")
	}
	for _, want := range []string{"USB transfer failed", "bytes of binary data", "ff d8 ff"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error is missing %q", want)
		}
	}
}

func TestCameraStartFailureKeepsTheOriginalError(t *testing.T) {
	start := &process.StartError{Command: "gphoto2 --stdout", Dir: "/kiosk", Err: exec.ErrNotFound}
	err := processFailure(nil, start)
	if !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), start.Error()) {
		t.Fatalf("the startup failure lost its cause: %v", err)
	}
}

func TestCameraMissingJPEGKeepsTheCommandDiagnostics(t *testing.T) {
	res := &process.Result{
		Command:     "gphoto2 --stdout",
		Output:      "For debugging messages, please use the --debug option.\nERROR: Could not capture.\n",
		ErrorOutput: "USB diagnostic details",
	}
	err := failure(res)
	if !errors.Is(err, ErrNoJPEG) {
		t.Fatalf("the missing JPEG was not identified: %v", err)
	}
	for _, want := range []string{res.Command, res.Output, res.ErrorOutput} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q is missing %q", err, want)
		}
	}
}
