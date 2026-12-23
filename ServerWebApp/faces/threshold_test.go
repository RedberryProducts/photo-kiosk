//go:build cgo

package faces_test

import (
	"fmt"
	"image"
	_ "image/jpeg"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"golang.org/x/image/draw"

	"app/faces"
)

type photo struct {
	person, path string
}

// crowd picks regulars (people with several photos) and passers-by (one photo each).
func crowd(t *testing.T, root string, regulars, perRegular, passersBy int) []photo {
	dirs, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	var out []photo
	for _, d := range dirs {
		files, _ := filepath.Glob(filepath.Join(root, d.Name(), "*.jpg"))
		sort.Strings(files)
		switch {
		case regulars > 0 && len(files) >= perRegular:
			for _, f := range files[:perRegular] {
				out = append(out, photo{person: d.Name(), path: f})
			}
			regulars--
		case passersBy > 0 && len(files) == 1:
			out = append(out, photo{person: d.Name(), path: files[0]})
			passersBy--
		}
	}

	return out
}

// central picks the face nearest the middle; LFW photos are centered on
// their subject, and sometimes catch other people in the background.
func central(found []faces.Face, bounds image.Rectangle) (faces.Face, bool) {
	center := image.Pt(bounds.Dx()/2, bounds.Dy()/2)
	for _, f := range found {
		if center.In(f.Box) {
			return f, true
		}
	}

	return faces.Face{}, false
}

func loadRGBA(t *testing.T, path string) *image.RGBA {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)

	return rgba
}

// TestThresholdSafety compares clean photos of the same person (genuine
// pairs) and of different people (impostor pairs), to show how much room
// the SameGuest and SameAfterAll thresholds leave on each side. It is a
// measurement to read with -v, not a check: it fails only when it can't run.
func TestThresholdSafety(t *testing.T) {
	root := os.Getenv("FACES_LFW")
	if root == "" {
		t.Skip("set FACES_LFW to the extracted LFW folder")
	}
	r, err := faces.New(os.Getenv("ONNXRUNTIME_LIB"), "../storage/app/private/models")
	if err != nil {
		t.Fatal(err)
	}

	byPerson := map[string][][]float32{}
	for _, p := range crowd(t, root, 60, 5, 0) {
		img := loadRGBA(t, p.path)
		found, err := r.Find(img)
		if err != nil {
			t.Fatal(err)
		}
		if f, ok := central(found, img.Bounds()); ok {
			byPerson[p.person] = append(byPerson[p.person], f.Embedding)
		}
	}

	var genuine, impostor []float64
	var people []string
	for p := range byPerson {
		people = append(people, p)
	}
	for i, a := range people {
		for x := range byPerson[a] {
			for y := x + 1; y < len(byPerson[a]); y++ {
				genuine = append(genuine, faces.Similarity(byPerson[a][x], byPerson[a][y]))
			}
		}
		for _, b := range people[i+1:] {
			for _, ea := range byPerson[a] {
				for _, eb := range byPerson[b] {
					impostor = append(impostor, faces.Similarity(ea, eb))
				}
			}
		}
	}
	sort.Float64s(genuine)
	sort.Float64s(impostor)

	pct := func(v []float64, p float64) float64 { return v[int(p*float64(len(v)-1))] }
	below := func(v []float64, x float64) int { return sort.SearchFloat64s(v, x) }

	fmt.Printf("\ngenuine pairs:  %d  min=%.2f  1%%=%.2f  5%%=%.2f  median=%.2f\n",
		len(genuine), genuine[0], pct(genuine, 0.01), pct(genuine, 0.05), pct(genuine, 0.5))
	fmt.Printf("impostor pairs: %d  median=%.2f  99.9%%=%.2f  max=%.2f\n",
		len(impostor), pct(impostor, 0.5), pct(impostor, 0.999), impostor[len(impostor)-1])
	for _, th := range []float64{faces.MaybeGuest, faces.SameGuest, faces.SameAfterAll} {
		fmt.Printf("threshold %.2f: same person below it %d/%d, strangers above it %d/%d\n",
			th, below(genuine, th), len(genuine), len(impostor)-below(impostor, th), len(impostor))
	}
}
