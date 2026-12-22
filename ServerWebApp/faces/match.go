package faces

import (
	"image"
	"slices"
	"time"
)

// Finder finds the faces in a photo. *Recognizer is the real one; tests use fakes.
type Finder interface {
	Find(img image.Image) ([]Face, error)
}

const (
	// Two faces with a cosine similarity above this are the same guest. On
	// aligned faces the same person scores ~0.45-0.85 and strangers below ~0.3...
	SameGuest = 0.4

	// A face this close to someone, but not close enough, might be them, so
	// it doesn't become a new guest either...
	MaybeGuest = 0.3

	// Two guests whose fingerprints match this well turn out to be one person...
	SameAfterAll = 0.45

	// How many fingerprints to keep per guest...
	MaxEmbeddings = 10

	// How long an unplaced face waits for its guest to turn up...
	PendingFor = time.Hour
)

// Verdict is what Judge decides a face is.
type Verdict string

const (
	Known    Verdict = "known"   // A guest we've seen before
	NewGuest Verdict = "new"     // A clear face nobody resembles: a new guest
	Unclear  Verdict = "unclear" // Too poor, or too close to someone, to be a new guest
)

// Judge decides what a face is, given how much it resembles the closest
// known guest (or -1 when there are no guests yet).
func Judge(face Face, similarity float64) Verdict {
	switch {
	case similarity >= SameGuest:
		return Known
	case face.Quality != "", similarity >= MaybeGuest:
		return Unclear
	default:
		return NewGuest
	}
}

// Closest returns the index of the gallery with a fingerprint most like
// embedding, and their similarity; -1 and -1 when there are no galleries.
func Closest(galleries [][][]float32, embedding []float32) (int, float64) {
	best, bestSimilarity := -1, -1.0
	for i, gallery := range galleries {
		for _, known := range gallery {
			if similarity := Similarity(known, embedding); similarity > bestSimilarity {
				best, bestSimilarity = i, similarity
			}
		}
	}

	return best, bestSimilarity
}

// ClosestPair returns the best similarity between any fingerprint of a and any of b.
func ClosestPair(a, b [][]float32) float64 {
	best := -1.0
	for _, x := range a {
		for _, y := range b {
			best = max(best, Similarity(x, y))
		}
	}

	return best
}

// Keep adds fingerprints to a gallery, keeping the first (the one the
// thumbnail shows) and the most recent ones up to MaxEmbeddings.
func Keep(gallery [][]float32, embeddings ...[]float32) [][]float32 {
	kept := append(append([][]float32{}, gallery...), embeddings...)
	if len(kept) > MaxEmbeddings {
		kept = append(kept[:1], kept[len(kept)-MaxEmbeddings+1:]...)
	}

	return kept
}

// Blend makes one gallery of the galleries of guests who proved to be one
// person. The first fingerprint of the first gallery that has one (the one
// the kept guest's thumbnail shows) stays first; the rest are taken newest first from every gallery in
// turn, so each merged guest stays recognizable, and the newest come last,
// where Keep drops them last.
func Blend(galleries ...[][]float32) [][]float32 {
	var first []float32
	rest := make([][][]float32, 0, len(galleries))
	for _, gallery := range galleries {
		if first == nil && len(gallery) > 0 {
			first, gallery = gallery[0], gallery[1:]
		}
		rest = append(rest, gallery)
	}
	if first == nil {
		return nil
	}

	var picked [][]float32
	for round := 0; len(picked) < MaxEmbeddings-1; round++ {
		took := false
		for _, gallery := range rest {
			if round < len(gallery) && len(picked) < MaxEmbeddings-1 {
				picked = append(picked, gallery[len(gallery)-1-round])
				took = true
			}
		}
		if !took {
			break
		}
	}
	slices.Reverse(picked)

	return append([][]float32{first}, picked...)
}
