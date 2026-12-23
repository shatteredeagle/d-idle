package scenario

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGearScoreOldBoolRecords(t *testing.T) {
	for in, want := range map[string]int{`true`: 1, `false`: 0, `0`: 0, `1`: 1, `2`: 2} {
		var b RunBasis
		if err := json.Unmarshal([]byte(`{"gear_decisions":true,"gear_score":`+in+`}`), &b); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if b.GearScoreValue() != want || b.GearScore != (want > 0) {
			t.Errorf("%s: value %d on %v, want %d", in, b.GearScoreValue(), b.GearScore, want)
		}
	}
	var b RunBasis
	if err := json.Unmarshal([]byte(`{"gear_score":3}`), &b); err == nil {
		t.Error("gear_score 3 must be refused")
	}
	if err := json.Unmarshal([]byte(`{"seed_registered":true}`), &b); err != nil || b.GearScoreValue() != 0 {
		t.Errorf("missing gear_score: %v %d", err, b.GearScoreValue())
	}
}

func TestGearScoreRoundTrip(t *testing.T) {
	for _, n := range []int{0, 1, 2} {
		out, err := json.Marshal(RunBasis{GearDecisions: true, GearScoreMode: n})
		if err != nil || !strings.Contains(string(out), `"gear_score":`+string('0'+rune(n))) {
			t.Fatalf("%d: %s %v", n, out, err)
		}
		var b RunBasis
		if err := json.Unmarshal(out, &b); err != nil || b.GearScoreValue() != n || !b.GearDecisions {
			t.Errorf("%d: round trip %+v %v", n, b, err)
		}
	}
	out, _ := json.Marshal(RunBasis{GearScore: true})
	if !strings.Contains(string(out), `"gear_score":1`) {
		t.Errorf("bool-only basis writes %s", out)
	}
}

func TestGearScoreLabelNonzero(t *testing.T) {
	for _, n := range []int{1, 2} {
		r := earnedGS()
		r.Basis.GearScore, r.Basis.GearScoreMode = false, n
		if got, why := RunLabelOf(r); got != RunEarned {
			t.Errorf("mode %d: %s (%s)", n, got, why)
		}
	}
	r := earnedGS()
	r.Basis.GearScore = false
	if got, _ := RunLabelOf(r); got != RunUnverified {
		t.Errorf("mode 0: %s", got)
	}
}

func earnedGS() Result {
	return Result{Run: Run{ID: "x", Class: "Sorceress", Seed: 1}, Status: Green, State: cleanState(), Basis: cleanBasis(),
		Tags: []string{SetupEarned}}
}
