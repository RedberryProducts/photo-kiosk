package feature_test

import (
	"os/exec"
	"testing"
	"time"

	"go.laravel.com/processtest"

	"app/camera"
	"app/tests"
)

const fakeJPEG = "\xff\xd8\xff\xe0 a photo \xff\xd9"

const shotCommand = "gphoto2 --set-config-value imageformat=S2 --capture-image-and-download --stdout"

func TestTheBoothGetsTheCamerasPhoto(t *testing.T) {
	client := tests.New(t)
	processes := processtest.New(client).
		Respond("gphoto2 *", processtest.Result{Output: fakeJPEG}).
		PreventStrayProcesses()

	res := client.Post("/api/camera-shots", nil).
		AssertOK().
		AssertHeaderContains("Content-Type", "image/jpeg")

	if res.Body != fakeJPEG {
		t.Fatalf("the booth got %q", res.Body)
	}
	processes.AssertRan(shotCommand)
}

func TestTheShotRetriesWhenMacOSHoldsTheCamera(t *testing.T) {
	client := tests.New(t)
	processes := processtest.New(client).
		Respond("gphoto2 *", processtest.NewSequence(
			processtest.Result{ErrorOutput: "*** Error (-53: 'Could not claim the USB device') ***", ExitCode: 1},
			processtest.Result{Output: fakeJPEG},
		)).
		Respond("killall *", processtest.Result{}).
		PreventStrayProcesses()

	client.Post("/api/camera-shots", nil).AssertOK()

	processes.AssertRanInOrder(shotCommand, "killall -9 ptpcamerad mscamerad-xpc", shotCommand)
}

func TestTheShotWaitsUntilLinuxReleasesTheCamera(t *testing.T) {
	held := processtest.Result{
		Output:   "For debugging messages, please use the --debug option.\n*** Error (-53: 'Could not claim the USB device') ***\n",
		ExitCode: 1,
	}
	client := tests.New(t)
	processes := processtest.New(client).
		Respond("gphoto2 *", processtest.NewSequence(held, held, held, held, processtest.Result{Output: fakeJPEG})).
		Respond("killall *", processtest.Result{ExitCode: 1}).
		PreventStrayProcesses()

	res := client.Post("/api/camera-shots", nil).AssertOK()

	if res.Body != fakeJPEG {
		t.Fatalf("the booth got %q", res.Body)
	}
	processes.AssertRanTimes(shotCommand, 5)
}

func TestTheBoothHearsWhenTheCameraStaysHeld(t *testing.T) {
	client := tests.New(t)
	processtest.New(client).
		Respond("gphoto2 *", processtest.Result{
			ErrorOutput: "*** Error (-53: 'Could not claim the USB device') ***",
			ExitCode:    1,
		}).
		Respond("killall *", processtest.Result{}).
		PreventStrayProcesses()

	started := time.Now()
	client.Post("/api/camera-shots", nil).AssertServiceUnavailable()

	if took := time.Since(started); took > camera.ShotTimeout {
		t.Fatalf("the booth waited %s, past the shot's %s limit", took, camera.ShotTimeout)
	}
}

func TestTheBoothHearsWhenTheCameraCantFocus(t *testing.T) {
	client := tests.New(t)
	processes := processtest.New(client).
		Respond("gphoto2 *", processtest.Result{
			ErrorOutput: "Canon EOS Full-Press failed (0x2019: PTP Device Busy)\n*** Error (-110: 'I/O in progress') ***",
			ExitCode:    1,
		}).
		PreventStrayProcesses()

	client.Post("/api/camera-shots", nil).AssertServiceUnavailable()

	processes.AssertRanTimes(shotCommand, 1)
}

func TestTheBoothHearsWhenGphoto2IsMissing(t *testing.T) {
	client := tests.New(t)
	processtest.New(client).Respond("gphoto2 *", processtest.FailedToStart(exec.ErrNotFound))

	client.Post("/api/camera-shots", nil).AssertServiceUnavailable()
}

func TestTheBoothRefusesAShotThatIsntAJPEG(t *testing.T) {
	client := tests.New(t)
	processtest.New(client).Respond("gphoto2 *", processtest.Result{Output: "II*\x00 a RAW file"})

	client.Post("/api/camera-shots", nil).AssertServiceUnavailable()
}
