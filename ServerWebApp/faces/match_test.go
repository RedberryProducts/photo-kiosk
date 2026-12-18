package faces_test

import (
	"math"
	"testing"

	"app/faces"
)

// vector builds a unit fingerprint from its first few components, so the
// similarity of two of them is just the dot product of what is given.
func vector(components ...float64) []float32 {
	v := make([]float32, 512)
	var sum float64
	for i, c := range components {
		v[i] = float32(c)
		sum += c * c
	}
	if sum < 1 {
		v[len(components)] = float32(math.Sqrt(1 - sum))
	}

	return v
}

func TestJudge(t *testing.T) {
	clear := faces.Face{}
	poor := faces.Face{Quality: "blurry"}

	cases := []struct {
		name       string
		face       faces.Face
		similarity float64
		want       faces.Verdict
	}{
		{"a clear face like a guest is them", clear, 0.6, faces.Known},
		{"a poor face like a guest is still them", poor, 0.6, faces.Known},
		{"the threshold itself counts as a match", clear, faces.SameGuest, faces.Known},
		{"a clear face like nobody is a new guest", clear, 0.1, faces.NewGuest},
		{"the first clear face is a new guest", clear, -1, faces.NewGuest},
		{"a poor face like nobody is unclear", poor, 0.1, faces.Unclear},
		{"the first poor face is unclear", poor, -1, faces.Unclear},
		{"a clear face that might be someone is unclear", clear, 0.35, faces.Unclear},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := faces.Judge(c.face, c.similarity); got != c.want {
				t.Fatalf("Judge(%q, %.2f) = %s, want %s", c.face.Quality, c.similarity, got, c.want)
			}
		})
	}
}

func TestClosestPicksTheGuestWithTheBestFingerprint(t *testing.T) {
	galleries := [][][]float32{
		{vector(0, 1)},
		{vector(0.5, 0, 0.866), vector(0.9, 0, 0.436)},
	}

	best, similarity := faces.Closest(galleries, vector(1))
	if best != 1 || math.Abs(similarity-0.9) > 1e-6 {
		t.Fatalf("got guest %d at %.3f, want guest 1 at 0.9", best, similarity)
	}
}

func TestClosestWithNoGuests(t *testing.T) {
	if best, similarity := faces.Closest(nil, vector(1)); best != -1 || similarity != -1 {
		t.Fatalf("got %d, %.2f; want -1, -1", best, similarity)
	}
}

func TestClosestPairComparesEveryFingerprint(t *testing.T) {
	a := [][]float32{vector(0, 1), vector(1)}
	b := [][]float32{vector(0, 0, 1), vector(0.7, 0, 0.714)}

	if got := faces.ClosestPair(a, b); math.Abs(got-0.7) > 1e-6 {
		t.Fatalf("got %.3f, want 0.7", got)
	}
}

func TestKeepHoldsTheFirstAndTheMostRecentFingerprints(t *testing.T) {
	var gallery [][]float32
	for i := range 15 {
		gallery = faces.Keep(gallery, vector(float64(i)/100))
	}

	if len(gallery) != faces.MaxEmbeddings {
		t.Fatalf("kept %d fingerprints, want %d", len(gallery), faces.MaxEmbeddings)
	}
	if gallery[0][0] != 0 {
		t.Fatalf("the first fingerprint was dropped")
	}
	if got := gallery[len(gallery)-1][0]; math.Abs(float64(got)-0.14) > 1e-6 {
		t.Fatalf("the newest fingerprint is %.2f, want 0.14", got)
	}
	if got := gallery[1][0]; math.Abs(float64(got)-0.06) > 1e-6 {
		t.Fatalf("the oldest kept after the first is %.2f, want 0.06", got)
	}
}

func TestKeepDoesNotChangeTheGalleryItWasGiven(t *testing.T) {
	gallery := [][]float32{vector(1)}
	faces.Keep(gallery, vector(0, 1))

	if len(gallery) != 1 {
		t.Fatalf("the gallery passed in grew to %d", len(gallery))
	}
}
