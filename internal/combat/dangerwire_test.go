package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// dangerHarness is a harness with real monstats rows for the Fallen and the Zombie and the danger tables of the tests.
func dangerHarness(t *testing.T, class d2.Class) *harness {
	t.Helper()
	old := dangerTables
	dangerTables = testDangerTables()
	t.Cleanup(func() { dangerTables = old })
	h := newHarness(t)
	h.f.SetHardcore(true) // pins the hardcore exit rule (softcorereflex_test.go has the softcore one)
	cat := testCatalog()
	cat.Monsters[clsFallen] = rowFallen()
	cat.Monsters[clsShaman] = rowZombie()
	h.f.SetCatalog(cat)
	h.s.class = class
	return h
}

func dangerSnap(h *harness, life, max int) *d2.Snapshot {
	snap, _ := h.s.snapshot()
	snap.Player.Life, snap.Player.MaxLife = life, max
	return snap
}

// The Neo situation (docs/probes/neo-incident-2026-12-05.md): a hero at 35 percent with six melee Fallen adjacent and no
// potion ready. The count rule sees 6 hostiles (a crowd needs 8) and the 55 percent line has no potion: with a scroll the
// portal is chosen and the cast guard turns it into leaving the game; without one the decision is nothing and the hero
// stands in the pack. The danger score that once chose a step away here is retired (card dangerretire). Two classes.
func TestNeoSituationDecidesByTheCountRules(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, scroll := range []bool{false, true} {
			h := dangerHarness(t, class)
			h.s.noTP = !scroll
			for i := 0; i < 6; i++ {
				h.s.addMon(uint32(10+i), clsFallen, 101+float64(i%3), 99+float64(i%2), 30, 5, 5)
			}
			a := h.f.Safety(dangerSnap(h, 46, 132))
			want := SafetyNone
			if scroll {
				want = Chicken
			}
			if a != want {
				t.Errorf("%v scroll=%v: %v, want %v", class, scroll, a, want)
			}
		}
	}
}

// A lone Zombie at 60 percent life is fought.
func TestLoneZombieAt60PercentFights(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := dangerHarness(t, class)
		h.s.stock(itHP1, 0, 3)
		h.s.addMon(10, clsShaman, 102, 100, 30, 5, 3)
		if a := h.f.Safety(dangerSnap(h, 79, 132)); a != SafetyNone {
			t.Errorf("%v: %v, want a fight", class, a)
		}
	}
}
