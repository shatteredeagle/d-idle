package scenario

import (
	"os"
	"strings"
	"testing"
)

// Owner decision 2026-12-08 (option B, docs/process/run-labels.md section 5): a declared fixed-kit write (pre.gear_tier,
// SETUP-EQUIPPED, nothing else before the start, nothing after) is Verified; any other pre write stays CHEATED. The
// fixtures are the shipped official town ledgers of 2026-12-06 (Sorceress and Paladin).
func TestRelabelOfficialLedgerFixture(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		f, err := os.Open("../../docs/probes/official-town-2026-12-06/" + strings.ToLower(class) + "-ledger.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		recs, err := ReadLedger(f)
		f.Close()
		if err != nil || len(recs) == 0 {
			t.Fatal(class, err, len(recs))
		}
		rec := recs[0]
		mk := func(tags []string, writes int) Result {
			st := cleanState()
			st.WritesAfterStart = writes
			return Result{Run: Run{ID: rec.Scenario, Class: class, Seed: rec.Seed}, Status: Green, State: st, Basis: cleanBasis(),
				Tags: tags, WornStartOK: okBool(true)}
		}
		// as recorded: level, merc, quests and waypoints were written too, so the row stays CHEATED and Unverified
		if rec.Setup != SetupCheated || labelOf(t, mk(rec.SetupTags, 0)) != RunUnverified {
			t.Errorf("%s: recorded row %s must stay Unverified", class, rec.Setup)
		}
		// the same row with the kit as ALL it wrote before the start reads Verified
		kit := []string{SetupEquipped, GearTierTagPrefix + class + "/T18"}
		if got := labelOf(t, mk(kit, 0)); got != RunVerified {
			t.Errorf("%s: kit-only %s", class, got)
		}
		// a gameplay write after the start still refuses it
		if got, why := RunLabelOf(mk(kit, 1)); got != RunUnverified || !strings.Contains(why, "writes after start") {
			t.Errorf("%s: write after start: %s %s", class, got, why)
		}
		// any other pre write (level, gold, items, skills) leaves CHEATED in the tags
		if got := labelOf(t, mk(append([]string{"CHEATED"}, kit[1]), 0)); got != RunUnverified {
			t.Errorf("%s: cheated tags %s", class, got)
		}
	}
}
