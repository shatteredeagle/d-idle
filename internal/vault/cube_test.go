package vault

import (
	"errors"
	"testing"
)

func cubeAt(x, y, w, h int) At { return At{Tab: CubeTab, X: x, Y: y, W: w, H: h} }

// A record put in the cube frees its tab cell and has none while inside; out of the cube it takes a cell again or, with
// no room, goes to the shelf. Replay rebuilds the same. Two heroes (tabHeroes) so a per-hero leak shows.
func TestCubeFreesTheVaultCell(t *testing.T) {
	for _, hero := range tabHeroes {
		on := true
		dir := t.TempDir()
		s := openTabs(t, dir, hero, &on)
		sword, err := s.AddAt(mk(1, "wsp", 4, 10), &At{Tab: MainTab, X: 0, Y: 0, W: 1, H: 3}, 0)
		must(t, err)
		h0 := sword.Hash
		must(t, s.Place(sword.ID, cubeAt(0, 0, 1, 3), 0))
		if o, _ := s.Occupancy(MainTab); len(o.Items) != 0 {
			t.Fatalf("%s: the main tab still holds %+v", hero, o.Items)
		}
		if o, _ := s.Occupancy(CubeTab); len(o.Items) != 1 || o.Items[0].At != cubeAt(0, 0, 1, 3) || o.Tab.Kind != KindCube {
			t.Fatalf("%s: cube %+v", hero, o)
		}
		if len(s.Unplaced()) != 0 {
			t.Fatalf("%s: a cube item is not on the shelf", hero)
		}
		for _, tb := range s.Tabs() {
			if tb.ID == CubeTab {
				t.Fatalf("%s: the cube is listed as a tab", hero)
			}
		}
		// the freed cell takes another item while the sword is in the cube
		axe, err := s.AddAt(mk(2, "wsp", 4, 10), &At{Tab: MainTab, X: 0, Y: 0, W: 1, H: 3}, 0)
		must(t, err)
		// no stacking and no overlap inside the cube, nothing sticks out of it
		g1, _ := s.Add(gem(1))
		g2, _ := s.Add(gem(1))
		must(t, s.Place(g1.ID, cubeAt(2, 3, 1, 1), 0))
		if err := s.Place(g2.ID, cubeAt(2, 3, 1, 1), 0); PlaceKind(err) != PosOverlap {
			t.Fatalf("%s: a stack in the cube: %v", hero, err)
		}
		if err := s.Place(g2.ID, cubeAt(0, 1, 1, 1), 0); PlaceKind(err) != PosOverlap {
			t.Fatalf("%s: overlap in the cube: %v", hero, err)
		}
		if err := s.Place(g2.ID, cubeAt(3, 0, 1, 1), 0); PlaceKind(err) != PosOutside {
			t.Fatalf("%s: outside the cube: %v", hero, err)
		}
		// the shelf takes only what leaves the cube
		if err := s.Place(axe.ID, At{Tab: ShelfTab}, 0); PlaceKind(err) != PosShelf {
			t.Fatalf("%s: a tab item to the shelf: %v", hero, err)
		}
		if err := s.Place(g2.ID, At{Tab: ShelfTab}, 0); PlaceKind(err) != PosShelf {
			t.Fatalf("%s: a shelf item to the shelf: %v", hero, err)
		}
		must(t, s.Place(g1.ID, At{Tab: ShelfTab}, 0))
		if r, _ := s.Get(g1.ID); r.At != nil {
			t.Fatalf("%s: taken out with no room: %+v", hero, r.At)
		}
		// the sword back to a tab cell; the position never touches the content hash
		must(t, s.Place(sword.ID, grid(MainTab, 1, 0, 1, 3), 0))
		if r, _ := s.Get(sword.ID); r.Hash != h0 || r.At == nil || r.At.Tab != MainTab {
			t.Fatalf("%s: after the cube: %+v", hero, r)
		}
		must(t, s.Place(sword.ID, cubeAt(0, 0, 1, 3), 0))
		must(t, s.Close())
		r := openTabs(t, dir, hero, &on)
		if o, _ := r.Occupancy(CubeTab); len(o.Items) != 1 || o.Items[0].ID != sword.ID {
			t.Fatalf("%s: replay cube %+v", hero, o.Items)
		}
		if len(r.PosFindings()) != 0 {
			t.Fatalf("%s: findings %+v", hero, r.PosFindings())
		}
		must(t, r.Close())
	}
}

func TestCubeIDIsReserved(t *testing.T) {
	on := true
	s := openTabs(t, t.TempDir(), "sorceress", &on)
	if err := s.SetTab(Tab{ID: CubeTab, Kind: KindPlain}, "x"); !errors.Is(err, ErrTab) {
		t.Fatalf("a tab named cube: %v", err)
	}
	if err := s.SetTab(Tab{ID: "t9", Kind: KindCube}, "x"); !errors.Is(err, ErrTab) {
		t.Fatalf("a tab of kind cube: %v", err)
	}
	if err := s.OrderTabs([]string{MainTab, "t1", "t2", "t3", CubeTab}, 0); !errors.Is(err, ErrTab) {
		t.Fatalf("the cube in the order: %v", err)
	}
}

// Twin safety (contract: a position is vault-side only): a Keep of a record in the cube runs like any other, the record
// leaves the cube when it is kept, and two records of the same bytes, one in the cube and one in a tab, keep one hash.
func TestCubeKeepAndTwins(t *testing.T) {
	for _, hero := range tabHeroes {
		on := true
		s := openTabs(t, t.TempDir(), hero, &on)
		a, err := s.AddAt(mk(5, "wsp", 4, 10), &At{Tab: MainTab, X: 0, Y: 0, W: 1, H: 3}, 0)
		must(t, err)
		b, err := s.AddAt(mk(5, "wsp", 4, 10), &At{Tab: MainTab, X: 1, Y: 0, W: 1, H: 3}, 0)
		must(t, err)
		must(t, s.Place(a.ID, cubeAt(0, 0, 1, 3), 0))
		ra, _ := s.Get(a.ID)
		rb, _ := s.Get(b.ID)
		if ra.Hash != rb.Hash || ra.Raw != rb.Raw {
			t.Fatalf("%s: twins differ: %s %s", hero, ra.Hash, rb.Hash)
		}
		must(t, s.Keep(a.ID))
		must(t, s.BeginKeep(a.ID))
		must(t, s.CompleteKeep(a.ID))
		if o, _ := s.Occupancy(CubeTab); len(o.Items) != 0 {
			t.Fatalf("%s: a kept record stays in the cube: %+v", hero, o.Items)
		}
		if r, _ := s.Get(b.ID); !r.State.Live() || r.At == nil || r.At.Tab != MainTab {
			t.Fatalf("%s: the twin moved: %+v", hero, r)
		}
	}
}
