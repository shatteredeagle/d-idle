package nav

import (
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2dworld"
	"d2lod-bot/internal/env"
)

// Exploratory sweep seeds 207, 208 and 219 (offset 56,-35) (card navsweep, docs/probes/nav-sweep-2026-12-03.md): the Outer Cloister (27, 56x40) with
// the Barracks 28 at offsets (-50,-8) (207, west, 50x70) and (56,-21) (208, east, 60x56, covers rows 0..35). The gap to the
// Barracks is the 3 rows around row 28 on the edge. The second offset was read as an equal-height neighbour above-right, so
// the east strip stopped at row 19 and nav answered "no usable gate" (Replay of recorded d2d replies, FIXTURE capture on a
// throwaway slot: `debug goto 27`, `debug blocked` probes on the four edges).
func seedCloister(t *testing.T, seed string) (*Navigator, *d2dworld.World) {
	t.Helper()
	r := &replay{dir: filepath.Join("..", "d2dworld", "testdata", seed), level: 27}
	w := d2dworld.New(r, d2dworld.Options{})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	n := New(&env.Env{})
	n.UseWorld(w)
	return n, w
}

func TestSweepSeedsBarracksGate(t *testing.T) {
	for _, tc := range []struct {
		seed  string
		wantX int // the gap is on the west edge (0) or the east edge (279)
	}{{"seed207", 0}, {"seed208", 279}, {"seed219", 279}, {"seed224", 0}} {
		t.Run(tc.seed, func(t *testing.T) {
			n, w := seedCloister(t, tc.seed)
			lm := w.Current()
			cells := lm.BorderCells(28)
			if len(cells) == 0 {
				t.Fatalf("no border cells to the Barracks: adjacent %+v note %q", lm.Adjacent, w.LastBorderNote)
			}
			for _, c := range cells {
				if c.X != tc.wantX || c.Y < 138 || c.Y > 144 {
					t.Fatalf("border cell %+v is not the gap on x=%d, rows 139..141", c, tc.wantX)
				}
			}
			if len(n.borderGates(lm, 28)) == 0 {
				t.Fatal("no gate from the Outer Cloister to the Barracks")
			}
		})
	}
}

// Live sweep seed 207 (docs/probes/nav-sweep-2026-12-03.md): the failure map of "no exit to that level" shows the Outer Cloister's
// west gap (contact x=0, rows 140..141, proven by d2d's probes across the edge) with the two edge columns read as wall in the
// grid we held. The gate must still be offered: the walkable cells just inside it are the way to it.
func TestClosedEdgeOfAProvenContactStillOffersAGate(t *testing.T) {
	d, lm, err := LoadNavDump(filepath.Join("..", "d2dworld", "testdata", "seed207", "nav-27-to28-edge-closed.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	if len(lm.BorderCells(28)) != 0 {
		t.Fatalf("the dump should show a closed edge: %v (err %q)", lm.BorderCells(28), d.Err)
	}
	n, _ := seedCloister(t, "seed207") // a navigator on the same level's world; the map under test is the dump
	gates := n.borderGates(lm, 28)
	if len(gates) == 0 {
		t.Fatal("no gate although the contact is proven")
	}
	if g := gates[0]; g.at.X > 5 || g.at.Y < 138 || g.at.Y > 143 {
		t.Fatalf("gate %+v is not just inside the west gap", g)
	}
}
