package task

import (
	"context"
	"testing"
)

// A gate that fails on antidotes must insert a chores step that actually runs (andyfix): StepChores alone only needed
// healing potions and skipped itself.
func TestGateChoresStepRunsForAntidotes(t *testing.T) {
	g := bossGates[QAndariel]
	w := World{Level: 30, Potions: 8, HasTP: true, ManaPotions: 3, Gold: 500, Antidotes: 0, InTown: true}
	if why := g.kitShort(w); why == "" {
		t.Fatalf("setup: the kit should be short on antidotes")
	}
	need, _ := g.choresStep("x").Need(w)
	if !need {
		t.Fatal("chores step skipped itself with 0 antidotes")
	}
	w.Antidotes = 2
	if need, _ := g.choresStep("x").Need(w); need {
		t.Fatal("kit complete: chores step should not run")
	}
}

// A caster short of the gate's mana potions gets a chores step that runs (farmmana); a class without mana use and a purse
// that cannot pay do not.
func TestGateChoresStepRunsForCasterMana(t *testing.T) {
	g := bossGates[QAndariel]
	for _, c := range []struct {
		name   string
		caster bool
		mana   int
		gold   int
		want   bool
	}{
		{"sorceress short", true, 2, 500, true},
		{"necromancer short", true, 0, 500, true},
		{"caster complete", true, 3, 500, false},
		{"caster broke", true, 2, 90, false},
		{"paladin short", false, 0, 500, false},
	} {
		w := World{Level: 30, Potions: 8, HasTP: true, ManaPotions: c.mana, Gold: c.gold, Antidotes: 2, InTown: true, Caster: c.caster}
		if need, _ := g.choresStep("x").Need(w); need != c.want {
			t.Errorf("%s: need = %v, want %v", c.name, need, c.want)
		}
	}
}

// The plain chores step (the one a road guard inserts) also runs for a caster short of mana, and not for a Paladin.
func TestChoresStepRunsForCasterMana(t *testing.T) {
	for _, c := range []struct {
		caster bool
		mana   int
		want   bool
	}{{true, 0, true}, {true, RouteKitMana, false}, {false, 0, false}} {
		w := World{Potions: 8, Gold: 500, ManaPotions: c.mana, Caster: c.caster, InTown: true}
		if need, _ := StepChores("x").Need(w); need != c.want {
			t.Errorf("caster=%v mana=%d: need = %v, want %v", c.caster, c.mana, need, c.want)
		}
	}
}

type antidoteActs struct {
	Actions
	got int
}

func (a *antidoteActs) Chores(ctx context.Context) error { a.got = AntidotesFor(ctx); return nil }

// Card andykit: the Andariel gate's chores step tells the shop it runs for the gate's antidotes; a gate without antidotes
// and the plain chores step do not.
func TestGateChoresStepAsksForAntidotes(t *testing.T) {
	a := &antidoteActs{}
	if err := bossGates[QAndariel].choresStep("x").Do(context.Background(), a); err != nil || a.got != bossGates[QAndariel].Antidotes {
		t.Fatalf("andariel chores asked for %d antidotes (err %v), want %d", a.got, err, bossGates[QAndariel].Antidotes)
	}
	for _, s := range []Step{bossGates[QTools].choresStep("y"), StepChores("z")} {
		a.got = -1
		if err := s.Do(context.Background(), a); err != nil || a.got != 0 {
			t.Errorf("%s asked for %d antidotes (err %v), want 0", s.ID, a.got, err)
		}
	}
}
