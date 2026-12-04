package nav

import (
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
)

// Paladin seed 242, Jail Level 3 (card navbreak, review 2026-12-04 section 11): the door (235,165) is open, but barrels
// stand in a line one subtile behind it ((233,162), (233,164), (233,166), (233,168), classes 7, 11, 7, 7: barrel, exploding
// barrel) and the single free subtile between two of them is not standable, so the doorway is sealed and the step parked
// as cut_off. nav-31-to32.json.gz is the known map at the failure (D2BOT_NAV_DUMP).
func seed242(t *testing.T) (*Navigator, *d2map.LevelMap) {
	t.Helper()
	_, lm, err := LoadNavDump(filepath.Join("..", "d2dworld", "testdata", "seed242", "nav-31-to32.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	n := New(&env.Env{})
	n.doorFn = func(class int) bool { return class >= 13 && class <= 16 || class == 23 || class == 24 || class == 27 }
	return n, lm
}

func TestSeed242BarrelsSealTheDoorway(t *testing.T) {
	for _, build := range []string{"Paladin", "Sorceress"} {
		t.Run(build, func(t *testing.T) {
			n, lm := seed242(t)
			o := &obs{lm: lm, pos: input.Point{X: 268, Y: 173}, level: 31, snap: &d2.Snapshot{}}
			// the witness: with no breakable class the map offers no way
			if got := n.blockersOnTheWay(o, 32); len(got) != 0 {
				t.Fatalf("blockers without a breakable class: %+v", got)
			}
			n.breakFn = func(class int) bool { return class == 7 || class == 11 }
			got := n.blockersOnTheWay(o, 32)
			if len(got) == 0 {
				t.Fatal("no breakable object is reported on the way to the Inner Cloister stairs")
			}
			for _, b := range got {
				if b.at.X != 233 || b.at.Y < 160 || b.at.Y > 170 {
					t.Fatalf("object %+v is not one of the barrels behind the door", b)
				}
			}
			if got[0].class == 11 && len(got) > 1 {
				t.Fatalf("the exploding barrel %+v is first: %+v", got[0], got)
			}
		})
	}
}

// Once every sealing barrel has been tried the typed error names them.
func TestSeed242BlockedErrorIsTyped(t *testing.T) {
	n, lm := seed242(t)
	n.breakFn = func(class int) bool { return class == 7 || class == 11 }
	o := &obs{lm: lm, pos: input.Point{X: 268, Y: 173}, level: 31, snap: &d2.Snapshot{}}
	bl := n.blockersOnTheWay(o, 32)
	err := blockedErr(32, bl)
	if !isNoPath(err) || !isBlocked(err) {
		t.Fatalf("error %v is not typed", err)
	}
}
