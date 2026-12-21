package nav

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// Card navmerc: the hero's own merc standing beside it is not a pack for the stall yield. Merc classes differ per build
// (Sorceress and Paladin hire different hirelings); the nav only sees the class in the snapshot.
func TestPackNearIgnoresOwnMerc(t *testing.T) {
	g := openField(1000, 1000, 100, 60)
	hero := input.Point{X: 1010, Y: 1030}
	for _, build := range []struct {
		name string
		merc int
	}{{"sorceress", 271}, {"paladin", 359}} {
		t.Run(build.name, func(t *testing.T) {
			n := newSim(g, hero).navigator()
			merc := d2.Unit{ID: 2, Type: d2.TypeMonster, Class: build.merc, X: 1012, Y: 1030, Mode: d2.MonModeStand}
			foe := d2.Unit{ID: 3, Type: d2.TypeMonster, Class: 5, X: 1013, Y: 1031, Mode: d2.MonModeStand}
			dead := d2.Unit{ID: 4, Type: d2.TypeMonster, Class: build.merc, X: 1011, Y: 1030, Mode: d2.MonModeDead}
			pack := func(us ...d2.Unit) []d2.Unit {
				return n.packNear(&obs{snap: &d2.Snapshot{Monsters: us}, pos: hero})
			}
			if got := pack(merc, dead); len(got) != 0 {
				t.Fatalf("merc alone counted as a pack: %v", got)
			}
			if got := pack(merc, foe); len(got) != 1 || got[0].ID != 3 {
				t.Fatalf("merc + hostile = %v, want only the hostile", got)
			}
		})
	}
}
