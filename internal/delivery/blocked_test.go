package delivery

import (
	"encoding/json"
	"strings"
	"testing"

	capdata "d2lod-bot/data/capabilities"
)

// Card blockedtier: the seeded blocks (two classes), and nothing merely unproven is blocked.
func TestBlockedSeeds(t *testing.T) {
	tb := load(t)
	got := tb.Blocked()
	for _, n := range []string{"Lightning", "Chain Lightning", "Charge"} {
		if !got[n] {
			t.Errorf("%s: want blocked", n)
		}
	}
	for n := range got {
		e := tb.All()[n]
		if e.Delivery.Driver != "none" && !strings.Contains(e.BlockedReason, "broken") {
			t.Errorf("%s: blocked with a driver and no broken evidence: %q", n, e.BlockedReason)
		}
	}
	if got["Zeal"] || got["Ice Bolt"] {
		t.Error("a proven or merely unproven skill is blocked")
	}
}

// A promotion row unblocks: the block is removed in the same change, so no blocked skill carries a proven row.
func TestBlockedHasNoProvenRow(t *testing.T) {
	var p Proven
	if err := json.Unmarshal(capdata.Proven, &p); err != nil {
		t.Fatal(err)
	}
	blocked := load(t).Blocked()
	for _, r := range p.Rows {
		if blocked[r.Skill] {
			t.Errorf("%s is blocked and proven (%s on %s): drop the block", r.Skill, r.Scenario, r.Backend)
		}
	}
}

func TestBlockedNeedsReason(t *testing.T) {
	for _, tc := range []struct{ row, want string }{
		{`"blocked": true,`, "blocked and blocked_reason"},
		{`"blocked_reason": "x",`, "blocked and blocked_reason"},
		{`"blocked": true, "blocked_reason": "broken on d2d",`, ""},
	} {
		js := `{"schema": "` + Schema + `", "skills": {"X": {"class": "sorceress", ` + tc.row + ` "delivery": {"purpose": "passive", "driver": "passive"}}}}`
		_, err := Load([]byte(js))
		if (err == nil) != (tc.want == "") || err != nil && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err %v, want %q", tc.row, err, tc.want)
		}
	}
}
