package nav

import (
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2dworld"
	"d2lod-bot/internal/env"
)

// Paladin held-out seed 103 (docs/probes/navfix-2026-12-03.md): the Outer Cloister (27, 56x40) is linked to the Barracks
// (28) at offset -50,-50, and the Barracks is 50x98, so it lies WEST of the cloister and covers its whole height. The
// offset used to be read as ABOVE, the west edge was never scanned and nav answered "no usable gate" (exits 0, adjacent 0)
// although the level was fully known. Replay of the recorded d2d replies (internal/d2dworld/testdata/seed103).
func seed103World(t *testing.T) (*Navigator, *d2dworld.World) {
	t.Helper()
	r := &replay{dir: filepath.Join("..", "d2dworld", "testdata", "seed103"), level: 27}
	w := d2dworld.New(r, d2dworld.Options{})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	n := New(&env.Env{})
	n.UseWorld(w)
	return n, w
}

func TestSeed103OuterCloisterHasAGateWestToTheBarracks(t *testing.T) {
	n, w := seed103World(t)
	lm := w.Current()
	if len(lm.BorderCells(28)) == 0 {
		t.Fatalf("no border cells to the Barracks: adjacent %+v unproven %+v note %q", lm.Adjacent, lm.Unproven, w.LastBorderNote)
	}
	for _, a := range lm.Adjacent {
		if a.LevelNo == 28 && a.Contact.W != 1 {
			t.Fatalf("the Barracks contact must run along the west edge: %+v", a)
		}
	}
	if gates := n.borderGates(lm, 28); len(gates) == 0 {
		t.Fatal("no gate from the Outer Cloister to the Barracks")
	}
	if len(lm.BorderCells(26)) == 0 {
		t.Fatal("the Monastery Gate edge (south) must stay")
	}
}
