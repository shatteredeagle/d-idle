package main

import (
	"testing"

	"d2lod-bot/internal/scenario"
)

// The earned Andariel rows of both classes must carry the gear score knob on the B arm, so a clean run reads Earned;
// the A arms are the default-equip controls and read Unverified (docs/process/run-labels.md).
func TestEarnedAndarielRowsLabel(t *testing.T) {
	all, err := scenario.LoadDir("../../tools/provingground/scenarios")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]scenario.Scenario{}
	for _, s := range all {
		rows[s.ID] = s
	}
	cases := []struct {
		id, class string
		want      string
	}{
		{"level.fresh-andariel-sorc-b", "Sorceress", scenario.RunEarned},
		{"level.fresh-andariel-b", "Paladin", scenario.RunEarned},
		{"level.fresh-andariel-sorc-b-dmgfix", "Sorceress", scenario.RunEarned},
		{"level.fresh-andariel-b-dmgfix", "Paladin", scenario.RunEarned},
		{"level.fresh-andariel-sorc-a", "Sorceress", scenario.RunUnverified},
		{"level.fresh-andariel-a", "Paladin", scenario.RunUnverified},
	}
	for _, c := range cases {
		s, ok := rows[c.id]
		if !ok {
			t.Fatalf("row %s missing", c.id)
		}
		run := scenario.Run{ID: c.id, Class: c.class, Seed: int64(s.Matrix.Seeds[0])}
		b := runBasis(s, run, "../..")
		// the tree state of the test checkout is not what is under test
		b.TreeClean, b.OnMain = true, true
		// a checkout without .git (the merge gate) has no register bytes; the register is tested elsewhere
		b.SeedRegistered = true
		wantScore := c.want == scenario.RunEarned
		if b.GearScore != wantScore || !b.GearDecisions {
			t.Errorf("%s: basis gear_score %v gear_decisions %v", c.id, b.GearScore, b.GearDecisions)
		}
		r := scenario.Result{Run: run, Status: scenario.Green, State: &scenario.State{Version: scenario.StateVersion, Source: "d2d"},
			Basis: b, Tags: []string{scenario.SetupEarned}}
		if got, why := scenario.RunLabelOf(r); got != c.want {
			t.Errorf("%s: label %s (%s), want %s", c.id, got, why, c.want)
		}
	}
}
