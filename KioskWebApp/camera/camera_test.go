package camera_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/processtest"

	"app/camera"
	"app/tests"
)

const (
	frameA = "\xff\xd8\xff\xdb frame A \xff\xd9"
	frameB = "\xff\xd8\xff\xdb frame B \xff\xd9"
	photo  = "\xff\xd8\xff\xe1 the photo \xff\xd9"

	movieCommand = "gphoto2 --capture-movie --stdout"
	shotCommand  = "gphoto2 --set-config-value imageformat=S2 --capture-image-and-download --stdout"
)

func TestTheLiveViewIsCutIntoFrames(t *testing.T) {
	client := tests.New(t)
	processtest.New(client).
		Respond(movieCommand, processtest.Result{Output: frameA + frameB, ErrorOutput: "Capturing preview frames as movie to 'stdout'.\n"}).
		PreventStrayProcesses()

	frames, leave := camera.New("gphoto2").Watch(client.Context())
	defer leave()

	seen := map[string]bool{}
	for len(seen) < 2 {
		seen[string(next(t, frames))] = true
	}
	if !seen[frameA] || !seen[frameB] {
		t.Fatalf("the watcher got %v", seen)
	}
}

func TestAShotPausesTheLiveViewAndResumesIt(t *testing.T) {
	client := tests.New(t)
	processes := processtest.New(client).
		Respond(movieCommand, processtest.Result{Output: frameA}).
		Respond(shotCommand, processtest.Result{Output: photo}).
		PreventStrayProcesses()
	cam := camera.New("gphoto2")

	frames, leave := cam.Watch(client.Context())
	defer leave()
	next(t, frames)

	got, err := cam.Shoot(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != photo {
		t.Fatalf("the shot was %q", got)
	}
	next(t, frames)

	processes.AssertRanInOrder(movieCommand, shotCommand, movieCommand)
}

func TestTheLiveViewStopsWithoutWatchers(t *testing.T) {
	client := tests.New(t)
	processes := processtest.New(client).
		Respond(movieCommand, processtest.Result{Output: frameA}).
		Respond(shotCommand, processtest.Result{Output: photo}).
		PreventStrayProcesses()
	cam := camera.New("gphoto2")

	frames, leave := cam.Watch(client.Context())
	next(t, frames)
	leave()
	if _, err := cam.Shoot(client.Context()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * camera.LiveRetry)

	ran := processes.Ran()
	if last := ran[len(ran)-1].String(); last != shotCommand {
		t.Fatalf("the live view started again after the shot: %s", last)
	}
}

func TestRetriesShareTheShotsTimeLimit(t *testing.T) {
	client := tests.New(t)
	processes := processtest.New(client).
		Respond(shotCommand, processtest.NewSequence(
			processtest.Result{ErrorOutput: "*** Error (-53: 'Could not claim the USB device') ***", ExitCode: 1},
			processtest.Result{Output: photo},
		)).
		Respond("killall *", processtest.Result{}).
		PreventStrayProcesses()

	if _, err := camera.New("gphoto2").Shoot(client.Context()); err != nil {
		t.Fatal(err)
	}

	var limits []time.Duration
	for _, cmd := range processes.Ran() {
		if cmd.String() == shotCommand {
			limits = append(limits, cmd.Timeout)
		}
	}
	if len(limits) != 2 || limits[0] > camera.ShotTimeout || limits[1] >= limits[0] {
		t.Fatalf("the attempts got time limits %v, not one shared %v", limits, camera.ShotTimeout)
	}
}

func TestAShotWithoutAPhotoSaysWhatGphoto2Said(t *testing.T) {
	client := tests.New(t)
	processtest.New(client).
		Respond(shotCommand, processtest.Result{Output: "For debugging messages, please use the --debug option.\nERROR: Could not capture.\n"}).
		PreventStrayProcesses()

	_, err := camera.New("gphoto2").Shoot(client.Context())

	if !errors.Is(err, camera.ErrNoJPEG) || !strings.Contains(err.Error(), "ERROR: Could not capture.") {
		t.Fatalf("the shot failed with %v", err)
	}
}

func TestFramesSplitAcrossWrites(t *testing.T) {
	stream := []byte("noise" + frameA + frameB)
	var frames [][]byte
	splitter := camera.NewFrameSplitter(func(frame []byte) { frames = append(frames, frame) })

	for _, b := range stream {
		if _, err := splitter.Write([]byte{b}); err != nil {
			t.Fatal(err)
		}
	}

	if len(frames) != 2 || !bytes.Equal(frames[0], []byte(frameA)) || !bytes.Equal(frames[1], []byte(frameB)) {
		t.Fatalf("got %q", frames)
	}
}

func next(t *testing.T, frames <-chan []byte) []byte {
	t.Helper()
	select {
	case frame := <-frames:
		return frame
	case <-time.After(3 * time.Second):
		t.Fatal("no live view frame arrived")
		return nil
	}
}
