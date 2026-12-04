package d2dworld

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2map"
)

// openAll answers every probe past the edge as open, so only the geometry decides.
type openAll struct{ *borderStub }

func (openAll) Blocked(context.Context, float64, float64) (bool, error) { return false, nil }

// Card mapverify: "debug layout" never lists the cloister chain (V live, probe strip.py), but "debug nearby" does
// link it, with its origin offset. Without a placement `abut` finds nothing and nav says "no usable gate".
func TestPlaceLinkedGivesAGateToALevelTheLayoutLacks(t *testing.T) {
	own := Placement{Level: 26, X: 3000, Y: 1000, W: 64, H: 18}
	cases := []struct {
		name string
		near Near
		want int // 1 placed, 0 not
		side int
	}{
		{"above (Outer Cloister from the Monastery Gate)", Near{27, 0, -40}, 1, 2},
		{"below", Near{9, 0, 18}, 1, 0},
		{"left", Near{6, -80, 2}, 1, 1},
		{"right", Near{8, 64, -4}, 1, 3},
		{"far away (town listed from Cold Plains)", Near{1, -2232, 32}, 0, 0},
		{"below with a gap", Near{9, 0, 20}, 0, 0},
		{"corner only", Near{9, 64, 18}, 0, 0},
	}
	for _, c := range cases {
		got := placeLinked(own, nil, []Near{c.near})
		if len(got) != c.want {
			t.Fatalf("%s: placed %+v", c.name, got)
		}
		if c.want == 0 {
			continue
		}
		ab := abut(own, got)
		if len(ab) != 1 || ab[0].side != c.side || ab[0].p.Level != c.near.Level {
			t.Fatalf("%s: abut %+v want side %d", c.name, ab, c.side)
		}
	}
	// a level the layout does list is never replaced or doubled
	listed := []Placement{{Level: 27, X: 3000, Y: 960, W: 56, H: 40}}
	if got := placeLinked(own, listed, []Near{{27, 0, -40}}); len(got) != 1 || got[0].W != 56 {
		t.Fatalf("listed level changed: %+v", got)
	}
	if got := placeLinked(Placement{Level: 1}, nil, []Near{{27, 0, -40}}); len(got) != 0 {
		t.Fatalf("own size unknown must place nothing: %+v", got)
	}
}

// End to end through the world: level 5 is linked above level 1 but absent from the layout.
func TestLinkedLevelMissingFromLayoutGetsBorderCells(t *testing.T) {
	b := newBorderStub()
	b.near = append(b.near, Near{5, 0, -3})
	w := New(openAll{b}, Options{})
	w.Update()
	lm := w.Current()
	if cells := lm.BorderCells(5); len(cells) == 0 {
		t.Fatalf("no border cells to level 5: adjacent %+v unproven %+v note %q", lm.Adjacent, lm.Unproven, w.LastBorderNote)
	}
	// the same world without the nearby entry has none (the pre-fix behaviour)
	b2 := newBorderStub()
	w2 := New(openAll{b2}, Options{})
	w2.Update()
	if w2.Current().BorderCells(5) != nil {
		t.Fatal("level 5 is not linked")
	}
}

// A used door changes the grid without the character moving: Refetch makes the next Update read it again.
func TestRefetchReadsTheGridAgain(t *testing.T) {
	b := newBorderStub()
	w := New(b, Options{})
	w.Update()
	n := b.calls["grid"]
	w.Update()
	if b.calls["grid"] != n {
		t.Fatalf("a still character refetched: %d -> %d", n, b.calls["grid"])
	}
	w.Refetch()
	w.Update()
	if b.calls["grid"] != n+1 {
		t.Fatalf("Refetch did not read the grid again: %d", b.calls["grid"])
	}
}

// A neighbour offset beyond our origin on both axes may touch either edge (V lab seed 103: Barracks 28, 50x98, at -50,-50
// from the 56x40 Outer Cloister lies WEST). Both edges get a placement; the open one wins and the other leaves no unproven
// strip behind.
func TestPlaceLinkedDiagonalOffsetTriesBothEdges(t *testing.T) {
	own := Placement{Level: 27, X: 3000, Y: 960, W: 56, H: 40}
	got := placeLinked(own, nil, []Near{{28, -50, -50}})
	sides := map[int]bool{}
	for _, a := range abut(own, got) {
		sides[a.side] = true
	}
	if len(got) != 2 || !sides[1] || !sides[2] {
		t.Fatalf("want a left and an above placement, got %+v sides %v", got, sides)
	}
	// the other diagonals
	for _, c := range []struct {
		name string
		near Near
		side int
	}{
		{"right, taller than we are", Near{8, 56, -30}, 3},
		{"below, wider than we are", Near{9, -30, 40}, 0},
	} {
		got := placeLinked(own, nil, []Near{c.near})
		ab := abut(own, got)
		if len(ab) != 1 || ab[0].side != c.side {
			t.Fatalf("%s: %+v abut %+v", c.name, got, ab)
		}
	}
	if got := placeLinked(own, nil, []Near{{9, 56, 40}}); len(got) != 0 {
		t.Fatalf("corner only placed: %+v", got)
	}
}

func TestAdjacentDropsTheUnprovenStripOfTheWrongHypothesis(t *testing.T) {
	own := Placement{Level: 27, X: 3000, Y: 960, W: 56, H: 40}
	places := placeLinked(own, nil, []Near{{28, -50, -50}})
	self := d2map.Rect{X: 0, Y: 0, W: 280, H: 200}
	g := d2map.NewGrid()
	g.SetBlock(self, make([]uint16, self.W*self.H)) // all walkable
	// only the west edge is open past the border
	across := func(side, sx, sy int) bool { return side == 1 }
	adj, unproven, pending, _, _ := adjacent(own, self, places, map[int]bool{28: true}, g, across)
	if len(adj) == 0 || len(unproven) != 0 || pending != 0 {
		t.Fatalf("adj %d unproven %d pending %d", len(adj), len(unproven), pending)
	}
	for _, a := range adj {
		if a.Contact.X != 0 || a.Contact.W != 1 {
			t.Fatalf("contact not on the west edge: %+v", a)
		}
	}
}

// V lab (seed 103, Inner Cloister 32, 18x20, Cathedral 33 at -4,-34 and ABOVE): while d2d has not built the Cathedral's
// collision nothing is open across, and the guessed LEFT reading must not leave an unproven strip: the post-fix run sent the
// hero to the west wall and the step failed five times ("unwanted exit"). Only the primary (above) reading is unproven.
func TestAdjacentAlternateReadingLeavesNoUnprovenStrip(t *testing.T) {
	own := Placement{Level: 32, X: 4000, Y: 1000, W: 18, H: 20}
	places := placeLinked(own, nil, []Near{{33, -4, -34}})
	self := d2map.Rect{X: 0, Y: 0, W: 90, H: 100}
	g := d2map.NewGrid()
	g.SetBlock(self, make([]uint16, self.W*self.H))
	_, unproven, pending, _, _ := adjacent(own, self, places, map[int]bool{33: true}, g, func(int, int, int) bool { return false })
	if pending != 1 || len(unproven) == 0 {
		t.Fatalf("pending %d unproven %d", pending, len(unproven))
	}
	for _, u := range unproven {
		if u.Contact.W == 1 { // a vertical (west) strip
			t.Fatalf("unproven strip on the guessed west edge: %+v", u)
		}
	}
}

// Card navsweep (sweep seed 208): a neighbour that starts before our origin on the along-edge axis may reach past our far
// edge, so its placement covers our whole extent on that axis (the Outer Cloister 56x40 with the Barracks at 56,-21, 60x56).
func TestPlaceLinkedCoversOurWholeExtentAlongTheEdge(t *testing.T) {
	own := Placement{Level: 27, X: 3000, Y: 960, W: 56, H: 40}
	for _, c := range []struct {
		name string
		near Near
		want Placement
	}{
		{"east, starts above", Near{28, 56, -21}, Placement{Level: 28, X: 3056, Y: 939, W: 56, H: 61}},
		{"west, starts above (alternate reading)", Near{28, -50, -8}, Placement{Level: 28, X: 2950, Y: 952, W: 50, H: 48, Alt: true}},
		{"above, starts left", Near{28, -10, -20}, Placement{Level: 28, X: 2990, Y: 940, W: 66, H: 20}},
		{"east, starts below (unchanged)", Near{28, 56, 5}, Placement{Level: 28, X: 3056, Y: 965, W: 56, H: 40}},
	} {
		found := false
		for _, g := range placeLinked(own, nil, []Near{c.near}) {
			found = found || g == c.want
		}
		if !found {
			t.Fatalf("%s: no placement %+v in %+v", c.name, c.want, placeLinked(own, nil, []Near{c.near}))
		}
	}
}
