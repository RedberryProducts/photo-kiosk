package faces

import (
	"image"
	"image/color"
	"testing"
)

func filled(gray uint8) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for y := range 30 {
		for x := range 40 {
			img.Set(x, y, color.RGBA{gray, gray, gray, 255})
		}
	}

	return img
}

func TestADarkPhotoIsBrightened(t *testing.T) {
	bright, dark := brighten(filled(30))
	got := bright.RGBAAt(5, 5).R

	if !dark || got < 100 || got > 130 {
		t.Fatalf("a dark photo brightened to %d, want about %v", got, brightenedTo)
	}
}

func TestABrightPhotoIsLeftAlone(t *testing.T) {
	img := filled(140)

	if bright, dark := brighten(img); dark || bright != img {
		t.Fatal("a bright photo was changed")
	}
}
