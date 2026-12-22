package faces

import (
	"image"
	"testing"
)

func TestAPortraitFramesTheFaceWithRoomAroundIt(t *testing.T) {
	got := portrait(image.Rect(0, 0, 1000, 800), image.Rect(400, 300, 500, 420))

	if want := image.Rect(342, 240, 558, 456); got != want {
		t.Fatalf("portrait = %v, want %v", got, want)
	}
}

func TestAPortraitStaysInsideThePhoto(t *testing.T) {
	bounds := image.Rect(0, 0, 640, 480)

	for _, box := range []image.Rectangle{image.Rect(0, 0, 100, 120), image.Rect(560, 380, 640, 480), image.Rect(0, 0, 600, 470)} {
		if got := portrait(bounds, box); !got.In(bounds) || got.Dx() != got.Dy() {
			t.Errorf("portrait of %v = %v, want a square inside %v", box, got, bounds)
		}
	}
}
