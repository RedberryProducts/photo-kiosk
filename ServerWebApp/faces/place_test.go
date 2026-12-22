package faces_test

import (
	"testing"

	"app/faces"
)

func TestPlaceGivesEachGuestAtMostOneFacePerPhoto(t *testing.T) {
	guests := []faces.Guest{{ID: 7, Gallery: [][]float32{vector(1)}}}
	found := []faces.Face{
		{Embedding: vector(0.6, 0.8)},
		{Embedding: vector(0.9, 0.436)},
	}

	placed := faces.Place(guests, found)

	if placed[1].Guest != 7 || placed[1].Verdict != faces.Known {
		t.Fatalf("the closer face should be guest 7, got %+v", placed[1])
	}
	if placed[0].Guest != 0 || placed[0].Verdict != faces.NewGuest {
		t.Fatalf("the other face should be a new guest, got %+v", placed[0])
	}
}

func TestPlaceJudgesALeftoverFaceOnlyAgainstGuestsNotInThePhoto(t *testing.T) {
	guests := []faces.Guest{
		{ID: 1, Gallery: [][]float32{vector(1)}},
		{ID: 2, Gallery: [][]float32{vector(0, 1)}},
	}
	found := []faces.Face{
		{Embedding: vector(1)},
		{Embedding: vector(0.35, 0.1)},
	}

	placed := faces.Place(guests, found)

	if placed[0].Guest != 1 {
		t.Fatalf("the first face should be guest 1, got %+v", placed[0])
	}
	if placed[1].Verdict != faces.NewGuest {
		t.Fatalf("a face only like a guest already in the photo is a new guest, got %+v", placed[1])
	}
}

func TestPlaceWithNoGuests(t *testing.T) {
	placed := faces.Place(nil, []faces.Face{{Embedding: vector(1)}, {Embedding: vector(0, 1), Quality: "blurry"}})

	if placed[0].Verdict != faces.NewGuest || placed[1].Verdict != faces.Unclear {
		t.Fatalf("got %+v", placed)
	}
}
