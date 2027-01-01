package boss

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// keepPercentRetreat runs the test with the percent retreat back on for the rows that switched it off (card andretreat), so a
// test of the retreat mechanics keeps using the class row it was written for. The rows are restored at the end.
func keepPercentRetreat(t *testing.T) {
	t.Helper()
	if _, err := Encounters(); err != nil {
		t.Fatal(err)
	}
	saved := append([]Encounter(nil), encAll...)
	for i := range encAll {
		encAll[i].NoPercentRetreat = false
	}
	t.Cleanup(func() { copy(encAll, saved) })
}

// The staged rows of the owner decision 2026-12-28 have no percent retreat; the Paladin and Amazon rows keep theirs.
func TestAndarielRowsPercentRetreat(t *testing.T) {
	for _, c := range []struct {
		class string
		melee bool
		off   bool
	}{{"sorceress", false, true}, {"necromancer", false, true}, {"barbarian", true, true}, {"assassin", true, true}, {"paladin", true, false}, {"amazon", false, false}} {
		e, ok, err := pickEncounter(NameAndariel, Hero{Class: c.class, Melee: c.melee})
		if !ok || err != nil {
			t.Fatalf("%s: no row (%v)", c.class, err)
		}
		if e.NoPercentRetreat != c.off || e.percentRetreat() == c.off {
			t.Errorf("%s: noPercentRetreat %v, want %v", c.class, e.NoPercentRetreat, c.off)
		}
		if !e.RefusePull || e.PullMinTP != 2 { // card bossportals2: every staged row holds two scrolls at the door
			t.Errorf("%s: refusePull %v pullMinTP %d, want true 2", c.class, e.RefusePull, e.PullMinTP)
		}
	}
}

// No percent retreat: neither the fighter's yield line nor the runner's line fires at any life, with and without a crowd, and
// the no-potion line does not either. Two builds.
func TestNoPercentRetreatRows(t *testing.T) {
	for _, c := range []struct {
		class string
		melee bool
	}{{"sorceress", false}, {"barbarian", true}, {"necromancer", false}} {
		d := newDuel(200, 1, 1, c.melee)
		d.class = c.class
		e, _, _ := pickEncounter(NameAndariel, Hero{Class: c.class, Melee: c.melee})
		r := &runner{s: andariel(), w: d.fake, a: d, o: Opts{Behaviour: true}.withDefaults(), enc: &e, portal: true}
		r.st.cd = map[string]time.Time{}
		for _, life := range []int{80, 44, 20, 12} {
			if r.yieldLine(life, func(int) int { return 9 }) {
				t.Errorf("%s life %d: yield fired", c.class, life)
			}
			acted, err := r.stageRetreat(context.Background(), View{Life: life * 2, Max: 200, Potions: 9})
			if acted || err != nil || r.trips != 0 {
				t.Errorf("%s life %d: stageRetreat acted %v (%v) trips %d", c.class, life, acted, err, r.trips)
			}
		}
	}
}

// The door gate: without healing potions or a town portal the hero does not pull, ends with ErrTooWeak (the gate class), and no
// restock visit or portal is tried; with both it goes on. Two builds (Sorceress, Barbarian) and a Necromancer.
func TestDoorGateRefusesWithoutPotionsOrTP(t *testing.T) {
	for _, class := range []string{"sorceress", "barbarian", "necromancer"} {
		for _, c := range []struct {
			pots   int
			hasTP  bool
			refuse bool
		}{{0, true, true}, {3, false, true}, {0, false, true}, {4, true, false}} {
			d := newDuel(250, 1, 12, class == "barbarian")
			d.class, d.pos, d.antidotes, d.potions, d.hasTP = class, Pt{181, 342}, 8, c.pots, c.hasTP
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, d.fake, d, Opts{Behaviour: true}) // the retreat knob is off: the gate stands on its own
			if c.refuse {
				if !errors.Is(err, ErrTooWeak) || !strings.Contains(err.Error(), "door gate") {
					t.Errorf("%s %+v: err %v, want the door gate", class, c, err)
				}
				if has(res, "restock-visit") || has(res, "stage") || has(res, "attack") || d.trips != 0 {
					t.Errorf("%s %+v: acted past the gate: %v trips %d", class, c, res.Phases, d.trips)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s %+v: %v %v", class, c, err, d.log)
			}
		}
	}
}
