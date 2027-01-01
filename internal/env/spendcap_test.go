package env

import "testing"

// Owner decision 2026-12-10 (popup): the optional-quest gold cap gives up after 6 failed attempts. The code default had been 12.
func TestSpendCapFailsDefaultIsSix(t *testing.T) {
	if got := DefaultQuestsTuning().SpendCapFails; got != 6 {
		t.Fatalf("SpendCapFails default = %d, want 6", got)
	}
	for _, k := range questsKnobs() {
		if k.Key == "quests.spendCapFails" && k.Default != 6 {
			t.Fatalf("knob default = %v, want 6", k.Default)
		}
	}
}
