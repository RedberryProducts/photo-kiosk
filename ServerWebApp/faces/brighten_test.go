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

func TestTheTopOfADarkPhotoIsBrightenedOnItsOwn(t *testing.T) {
	// A full-width crop keeps the photo's stride, but its pixels run on to the photo's last row...
	top := filled(30).SubImage(image.Rect(0, 0, 40, 15)).(*image.RGBA)

	bright, dark := brighten(top)

	if !dark || bright.Bounds() != top.Bounds() || len(bright.Pix) != 4*40*15 {
		t.Fatalf("brightened the crop to %v with %d bytes", bright.Bounds(), len(bright.Pix))
	}
}

func TestABrightPhotoIsLeftAlone(t *testing.T) {
	img := filled(140)

	if bright, dark := brighten(img); dark || bright != img {
		t.Fatal("a bright photo was changed")
	}
}

func TestAnEmptyFingerprintStaysEmptyRatherThanNaN(t *testing.T) {
	v, norm := normalize(make([]float32, 4))
	if norm != 0 {
		t.Fatalf("norm %v, want 0", norm)
	}
	for _, x := range v {
		if x != 0 {
			t.Fatalf("normalized %v, want zeros", v)
		}
	}
	if s := Similarity(v, []float32{1, 0, 0, 0}); s != 0 {
		t.Fatalf("an empty fingerprint is %v like another, want 0", s)
	}
}
