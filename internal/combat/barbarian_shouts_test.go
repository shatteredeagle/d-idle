package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// Card barbarianfull: every Barbarian profile keeps its shouts up (vital, with a skill row that recasts 30 s before the
// real end, the Kolbot "under a quarter left" rule); the Paladin profile has neither, so the rows are data per class.
func TestShoutRowsAreProfileData(t *testing.T) {
	for _, build := range []Build{"barbarian", "frenzy", "warcry", "whirlwind"} {
		p, err := LookupProfile(d2.Barbarian, build)
		if err != nil {
			t.Fatalf("%s: %v", build, err)
		}
		u := p.upkeepParams()
		if !u.vital("Battle Orders") || !u.vital("Shout") {
			t.Errorf("%s: upkeep %+v, want Battle Orders and Shout vital", build, u)
		}
		for _, n := range []string{"Battle Command", "Battle Orders", "Shout"} {
			if r := skillRow(p, n); r == nil || r.MarginSec != 30 {
				t.Errorf("%s: skill row %s = %+v, want marginSec 30", build, n, r)
			}
		}
	}
	pal, err := LookupProfile(d2.Paladin, "paladin")
	if err != nil {
		t.Fatal(err)
	}
	if r := skillRow(pal, "Shout"); r != nil || len(pal.upkeepParams().Vital) != 0 {
		t.Errorf("paladin changed: row %+v vital %v", r, pal.upkeepParams().Vital)
	}
}
