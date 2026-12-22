package faces

import "sort"

// Guest is someone already seen at the event, known by their fingerprints.
type Guest struct {
	ID      int64
	Gallery [][]float32
}

// Placement says who a face in a photo is: Guest is 0 unless the verdict is Known.
type Placement struct {
	Guest      int64
	Similarity float64
	Verdict    Verdict
}

// Place decides who each face in one photo is. Two faces in a photo are
// two people, so each guest gets at most one face, and the most confident
// matches are placed first. A face left over is judged against the closest
// guest not already in the photo.
func Place(guests []Guest, found []Face) []Placement {
	type pair struct {
		face, guest int
		similarity  float64
	}

	var pairs []pair
	for f, face := range found {
		for g, guest := range guests {
			pairs = append(pairs, pair{f, g, ClosestPair([][]float32{face.Embedding}, guest.Gallery)})
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].similarity > pairs[j].similarity })

	placed := make([]Placement, len(found))
	done := make([]bool, len(found))
	taken := make([]bool, len(guests))

	for _, p := range pairs {
		if p.similarity < SameGuest {
			break
		}
		if done[p.face] || taken[p.guest] {
			continue
		}
		placed[p.face] = Placement{Guest: guests[p.guest].ID, Similarity: p.similarity, Verdict: Known}
		done[p.face], taken[p.guest] = true, true
	}

	for f, face := range found {
		if done[f] {
			continue
		}
		closest := -1.0
		for _, p := range pairs {
			if p.face == f && !taken[p.guest] {
				closest = max(closest, p.similarity)
			}
		}
		placed[f] = Placement{Similarity: closest, Verdict: Judge(face, closest)}
	}

	return placed
}
