//go:build cgo

package faces_test

import (
	"image"
	_ "image/jpeg"
	"os"
	"testing"

	"golang.org/x/image/draw"

	"app/faces"
)

func load(t *testing.T, path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		t.Skip("sample missing:", err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestSamePersonMatchesAndStrangersDoNot(t *testing.T) {
	samples := os.Getenv("FACES_SAMPLES")
	if samples == "" {
		t.Skip("set FACES_SAMPLES to a folder with lena.jpg and messi5.jpg")
	}
	r, err := faces.New(os.Getenv("ONNXRUNTIME_LIB"), "../storage/app/private/models")
	if err != nil {
		t.Fatal(err)
	}

	lena := load(t, samples+"/lena.jpg")
	// Same person in a different frame: zoomed and shifted crop...
	b := lena.Bounds()
	zoom := image.NewRGBA(image.Rect(0, 0, 400, 400))
	draw.BiLinear.Scale(zoom, zoom.Bounds(), lena, image.Rect(b.Dx()/8, b.Dy()/10, b.Dx()*7/8, b.Dy()*9/10), draw.Src, nil)

	a, err := r.Find(lena)
	if err != nil || len(a) == 0 {
		t.Fatalf("lena: %d faces, %v", len(a), err)
	}
	z, err := r.Find(zoom)
	if err != nil || len(z) == 0 {
		t.Fatalf("zoom: %d faces, %v", len(z), err)
	}
	messi, err := r.Find(load(t, samples+"/messi5.jpg"))
	if err != nil {
		t.Fatal(err)
	}

	same := faces.Similarity(a[0].Embedding, z[0].Embedding)
	t.Logf("faces: lena=%d zoom=%d messi=%d; same-person similarity=%.3f", len(a), len(z), len(messi), same)
	if same < faces.SameGuest {
		t.Fatalf("same-person similarity %.3f, want at least %.2f", same, faces.SameGuest)
	}
	if len(messi) == 0 {
		t.Fatal("no stranger faces found")
	}
	for _, m := range messi {
		stranger := faces.Similarity(a[0].Embedding, m.Embedding)
		t.Logf("lena vs messi face: %.3f", stranger)
		if stranger >= faces.SameGuest {
			t.Fatalf("stranger similarity %.3f, want below %.2f", stranger, faces.SameGuest)
		}
	}
}
