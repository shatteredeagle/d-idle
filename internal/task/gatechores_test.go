package task

import "testing"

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
