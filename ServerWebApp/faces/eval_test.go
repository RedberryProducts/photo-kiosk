//go:build cgo

package faces_test

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/faces"
)

// TestEvalFolder prints the quality measurements and similarities for every
// JPEG in $FACES_EVAL, to tune the limits in faces.go. Small files (thumbnails)
// are put on a grey background first, since tight crops are hard to detect.
func TestEvalFolder(t *testing.T) {
	dir := os.Getenv("FACES_EVAL")
	if dir == "" {
		t.Skip("set FACES_EVAL to a folder of JPEG faces")
	}
	r, err := faces.New(os.Getenv("ONNXRUNTIME_LIB"), "../storage/app/private/models")
	if err != nil {
		t.Fatal(err)
	}

	paths, _ := filepath.Glob(filepath.Join(dir, "*.jpg"))
	var names []string
	var embs [][]float32
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() <= 200 {
			canvas := image.NewRGBA(image.Rect(0, 0, 3*img.Bounds().Dx(), 3*img.Bounds().Dy()))
			draw.Draw(canvas, canvas.Bounds(), &image.Uniform{color.Gray{120}}, image.Point{}, draw.Src)
			draw.Draw(canvas, img.Bounds().Add(image.Pt(img.Bounds().Dx(), img.Bounds().Dy())), img, img.Bounds().Min, draw.Src)
			img = canvas
		}
		found, err := r.Find(img)
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(filepath.Base(path), ".jpg")
		if len(found) == 0 {
			fmt.Printf("%-10s no face\n", name)
			continue
		}
		f0 := found[0]
		fmt.Printf("%-10s score=%.2f sharp=%5.0f misfit=%4.1f outside=%.2f strength=%5.1f quality=%q\n",
			name, f0.Score, f0.Sharpness, f0.Misfit, f0.Outside, f0.Strength, f0.Quality)
		names = append(names, name)
		embs = append(embs, f0.Embedding)
	}

	fmt.Printf("%-10s", "")
	for _, n := range names {
		fmt.Printf("%9s", n)
	}
	fmt.Println()
	for a := range names {
		fmt.Printf("%-10s", names[a])
		for b := range names {
			fmt.Printf("%9.2f", faces.Similarity(embs[a], embs[b]))
		}
		fmt.Println()
	}
}
