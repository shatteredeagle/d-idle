package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// fieldPauseRig: a hero in Stony Field (area 4) at the given life with an optional hostile next to him. The fake safety
// check asks for a healing potion under 55 % life; the drink brings life back to full.
func fieldPauseRig(t *testing.T, class d2.Class, area, life int, hostile bool, watch int) *rig {
	t.Helper()
	g := newRig(t, func(_ *Config, _ *Deps, tu *env.Tuning) { tu.Bot.FieldPauseWatch = watch })
	g.w.set(func(w *world) {
		w.state, w.area, w.class, w.level = d2.StateInGame, area, class, 7
		w.life, w.maxL = life, 100
		w.mons = nil
		if hostile {
			w.mons = []d2.Unit{{ID: 9, Type: d2.TypeMonster, Class: 10, Mode: d2.MonModeStand, X: 103, Y: 100}}
		}
	})
	g.fight.safety = func(s *d2.Snapshot) SafetyAction {
		if s.Player.InTown() || s.Player.Life*100 >= 55*s.Player.MaxLife {
			return SafetyNone
		}
		return SafetyDrinkLife
	}
	g.fight.onAct = func(a SafetyAction) {
		if a == SafetyDrinkLife {
			g.w.set(func(w *world) { w.life = w.maxL })
		}
	}
	g.r.poll()
	return g
}

// refusedTwice answers the same too_weak refusal twice (the second one pays the full pause of the need table) and
// returns the game time the second one spent.
func refusedTwice(g *rig) time.Duration {
	ref := holdNeed("too_weak", "not ready: clvl 7 < 8")
	g.r.handleRefused(context.Background(), ref)
	t0 := g.clock.Now()
	g.r.handleRefused(context.Background(), ref)
	return g.clock.Now().Sub(t0)
}

// The earned Paladin death (seed 2601, 2026-12-06): a refused quest step paused 15 s in Stony Field with hostiles near,
// no guard ran, the hero died with 8 healing potions in the belt. The pause now drinks and ends when a hostile is near.
func TestRefusalPauseInFieldDrinksAndEndsOnHostile(t *testing.T) {
	full := time.Duration(needTable["too_weak"].PauseSec) * time.Second
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g := fieldPauseRig(t, class, 4, 30, true, 1)
			spent := refusedTwice(g)
			if n := g.w.count("act drink-life"); n < 1 {
				t.Fatalf("no healing potion drunk during the refusal pause in the field: %s", g.w.log())
			}
			if spent <= 0 || spent >= full {
				t.Fatalf("refusal pause with a hostile near spent %v, want more than zero and less than %v", spent, full)
			}
		})
	}
}

// Under the drink line with nothing near: the pause runs its full length and the safety check still drinks.
func TestRefusalPauseInFieldDrinksWithoutHostile(t *testing.T) {
	full := time.Duration(needTable["too_weak"].PauseSec) * time.Second
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g := fieldPauseRig(t, class, 4, 30, false, 1)
			if spent := refusedTwice(g); spent != full {
				t.Fatalf("pause spent %v, want the full %v", spent, full)
			}
			if g.w.count("act drink-life") < 1 {
				t.Fatalf("no drink: %s", g.w.log())
			}
		})
	}
}

// Knob off, and any pause in town: the old plain sleep, nothing read, nothing drunk.
func TestPauseUnwatchedWhenOffOrInTown(t *testing.T) {
	full := time.Duration(needTable["too_weak"].PauseSec) * time.Second
	for _, c := range []struct {
		name        string
		area, watch int
	}{{"knob off", 4, 0}, {"town", 1, 1}} {
		for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
			t.Run(c.name+"/"+class.String(), func(t *testing.T) {
				g := fieldPauseRig(t, class, c.area, 30, c.area != 1, c.watch)
				if spent := refusedTwice(g); spent != full {
					t.Fatalf("pause spent %v, want the full %v", spent, full)
				}
				if n := g.w.count("act "); n != 0 {
					t.Fatalf("%d safety actions in an unwatched pause: %s", n, g.w.log())
				}
			})
		}
	}
}

// A pause that runs while an action runs (its guard watches already) stays a plain sleep.
func TestPauseUnwatchedWhileActing(t *testing.T) {
	g := fieldPauseRig(t, d2.Paladin, 4, 30, false, 1)
	g.r.mu.Lock()
	g.r.cancelAct = func(error) {}
	g.r.mu.Unlock()
	g.r.pause(context.Background(), 2*time.Second)
	if n := g.w.count("act "); n != 0 {
		t.Fatalf("the pause acted inside a running action: %s", g.w.log())
	}
}
