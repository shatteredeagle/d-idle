package combat

import (
	"d2lod-bot/internal/env"
	"testing"

	"d2lod-bot/internal/d2"
)

// Card stagedladder: a live boss run (SetStaged) no longer switches the survival ladder off. Lab att4: 'combat escape blocked',
// guard softcoreReflex, staged true, a town portal scroll in hand, life 6 to 10 percent with 6 to 13 adjacent, final none.
// Here the healing potion is on cooldown and the row's chicken line is 10: the ladder must leave (portal or chicken), not stand.
func TestStagedRunStillEscapesAtLowLife(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		h := newHarness(t)
		h.s.class = class
		h.f.e.Tune.Boss.Behaviour = 1
		h.f.e.Tune.Combat.CrowdAdjacent = 3
		h.s.stock(itHP1, 0, 3)
		for i := 0; i < 13; i++ {
			h.s.addMon(uint32(10+i), clsFallen, 104+float64(i%3), 98+float64(i%5), 30, 5, 5)
		}
		h.f.noteDrunk(PotionHealing, 1, class) // on cooldown: the drink line has nothing to say
		snap, _ := h.s.snapshot()
		snap.Player.Life = snap.Player.MaxLife * 7 / 100
		h.f.SetStaged(10)
		if a := h.f.Safety(snap); a != TownPortal && a != Chicken {
			t.Errorf("class %v: staged at 7 percent life with a scroll: %v, want a portal or the chicken", class, a)
		}
	}
}

// The row's chicken line replaces the field line for the run and only for the run, without a write to the shared knob.
func TestStagedRunReadsTheRowChickenLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		h := newHarness(t)
		h.s.class = class
		h.f.e.Tune.Boss.Behaviour = 1
		field := h.f.e.Tune.Combat.ChickenPct
		h.f.SetStaged(10)
		if !h.f.Staged() {
			t.Fatalf("class %v: not staged", class)
		}
		if h.f.e.Tune.Combat.ChickenPct != field {
			t.Errorf("class %v: the shared chicken knob was written: %d", class, h.f.e.Tune.Combat.ChickenPct)
		}
		h.f.SetStaged(0)
		if h.f.Staged() {
			t.Errorf("class %v: staged flag did not clear", class)
		}
	}
}

// With a staged run live the portal-early and crowd rules apply as in the field (no staged branch left in Decide).
func TestDecideIgnoresStagedFlag(t *testing.T) {
	for _, staged := range []bool{false, true} {
		in := crowdIn(30, 12, 1, func(i *SafetyInput) { i.Staged, i.CanRetreat = staged, true })
		want := Decide(crowdIn(30, 12, 1, func(i *SafetyInput) { i.CanRetreat = true }))
		if got := Decide(in); got != want {
			t.Errorf("staged %v: %v, want %v", staged, got, want)
		}
	}
}

// Replay of the eight logged att4 'combat escape blocked' lines (life percent, adjacent, final). Only these SafetyInput fields are
// in the line: Life (percent), Adjacent, Crowd, Staged, scroll (stands for HasPortal) and, through the guard name, Softcore and
// InFight. The rest is filled by assumption: one healing potion in the belt, ready exactly when the logged final is drink-life
// (that is the only reading under which softcoreReflex gives that final), the row's chicken line 10. The old ladder cleared
// HasPortal for a staged run, so every 'none' line stood; the same inputs with HasPortal from the scroll leave.
func TestLoggedStagedEscapeLines(t *testing.T) {
	for _, l := range []struct {
		life, adj int
		drink     bool
	}{{9, 6, false}, {8, 7, true}, {6, 11, false}, {6, 10, true}, {10, 6, false}, {9, 9, false}, {2, 8, true}, {7, 13, false}} {
		in := crowdIn(l.life, l.adj, l.adj, func(i *SafetyInput) {
			i.Softcore, i.Staged, i.HasPortal, i.HealReady, i.RejuvReady = true, true, true, l.drink, false
			i.Tune = env.DefaultCombatTuning()
			i.Tune.ChickenPct, i.Tune.ChickenHellPct = 10, 10
		})
		got := Decide(in)
		want := TownPortal
		if l.drink {
			want = DrinkLife
		}
		if got != want {
			t.Errorf("life %d adjacent %d: %v, want %v", l.life, l.adj, got, want)
		}
	}
}
