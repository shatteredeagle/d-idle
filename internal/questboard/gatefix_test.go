package questboard

import "testing"

// Game-fidelity gates (V Blizzard Arreat Summit "Given by" lines, docs/research/quest-gates-vs-game-2026-12-07.md).
func TestQuestGatesMatchTheGame(t *testing.T) {
	b := mustBoard(t)
	if err := b.requiresCycle(); err != nil {
		t.Fatal(err)
	}
	has := func(list []string, id string) bool {
		for _, s := range list {
			if s == id {
				return true
			}
		}
		return false
	}
	rite, _ := b.Quest("rite_of_passage")
	if !has(rite.Requires, "siege_harrogath") || has(rite.Requires, "betrayal_harrogath") {
		t.Errorf("rite_of_passage requires %v, want siege_harrogath and not betrayal_harrogath", rite.Requires)
	}
	if bt, _ := b.Quest("betrayal_harrogath"); bt.Kind != "optional" {
		t.Errorf("betrayal kind = %q, want optional", bt.Kind)
	}
	te, _ := b.Quest(third)
	if !has(te.Requires, "guardian") || has(te.Requires, "izual") {
		t.Errorf("terrors_end requires %v, want guardian and not izual", te.Requires)
	}
	// The Ancients open after the Siege alone; Terror's End after the Guardian alone.
	in := Input{Facts: facts{0: {"siege_harrogath": done(TierSave)}}, Ready: readinessFor(t, b, "Sorceress", 60)}
	if c := chunk(view(t, b, in)["rite_of_passage"], "ancients"); c.State == Locked {
		t.Errorf("rite_of_passage after the Siege = %s %q", c.State, c.Why)
	}
	in = Input{Facts: facts{0: {"guardian": done(TierSave)}}, Ready: readinessFor(t, b, "Sorceress", 40)}
	if c := chunk(view(t, b, in)[third], "diablo"); c.State == Locked {
		t.Errorf("terrors_end after the Guardian = %s %q", c.State, c.Why)
	}
}
