package combat

import (
	"strings"
	"testing"
)

// tableGapNotes is why each entry of knownTableGaps (barbshouts_test.go, the generic coverage test over all seven
// classes) is still open, and which card owns the fix. Test-side data only: closing a gap is a plan table or profile
// change on its own card; then the entry leaves knownTableGaps and this map in the same commit (shrink-only).
// Reasons are S (read from the cards and docs named) or U where marked; no live run backs them.
var tableGapNotes = map[string]string{
	"paladin/Holy Shield": "task-1293 skb-paladin-dead: kept on purpose, only the endgame tables learn it (Izual quest point, past clvl 30); " +
		"owner: task-1293 decision, a clvl-30 point for it needs card (U)",
	"sorceress/Charged Bolt":   "cold default spends no point on it (the profile row is the early filler); needs card: drop the profile row or buy 1 point (U)",
	"sorceress/Chilling Armor": "armors share one state group (sk-armor-trace Q4), the table buys Frozen Armor only; needs card: drop from the buff group or buy (U)",
	"sorceress/Shiver Armor":   "same state group as Frozen Armor (sk-armor-trace Q4); needs card, same decision as Chilling Armor (U)",
}

// Every known gap carries a reason and an owner (a card id or "needs card"), and no note outlives its gap.
func TestKnownTableGapsAreExplained(t *testing.T) {
	listed := map[string]bool{}
	for class, names := range knownTableGaps {
		for _, n := range names {
			key := class + "/" + n
			listed[key] = true
			note, ok := tableGapNotes[key]
			if !ok {
				t.Errorf("known gap %s has no note in tableGapNotes", key)
				continue
			}
			if !strings.Contains(note, "task-") && !strings.Contains(note, "needs card") {
				t.Errorf("known gap %s note names neither an owner card nor \"needs card\": %q", key, note)
			}
		}
	}
	for key := range tableGapNotes {
		if !listed[key] {
			t.Errorf("tableGapNotes has %s but knownTableGaps does not: the gap is closed, drop the note", key)
		}
	}
}
