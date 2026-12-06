package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// Card barbarianfull: every Barbarian profile keeps its shouts up (vital, recast when 25 percent of the real duration is
// left, the Kolbot rule); the Paladin profile keeps the fixed knob margin, so the row is data per class and not a global.
func TestShoutRowsAreProfileData(t *testing.T) {
	for _, build := range []Build{"barbarian", "frenzy", "warcry", "whirlwind"} {
		p, err := LookupProfile(d2.Barbarian, build)
		if err != nil {
			t.Fatalf("%s: %v", build, err)
		}
		u := p.upkeepParams()
		if u.RecastPct != 25 || !u.vital("Battle Orders") || !u.vital("Shout") {
			t.Errorf("%s: upkeep %+v, want recastPct 25 and Battle Orders and Shout vital", build, u)
		}
	}
	pal, err := LookupProfile(d2.Paladin, "paladin")
	if err != nil {
		t.Fatal(err)
	}
	if u := pal.upkeepParams(); u.RecastPct != 0 || len(u.Vital) != 0 {
		t.Errorf("paladin upkeep changed: %+v", u)
	}
}

// The recast margin as a percent of the real duration; 0 keeps the knob margin (second class: the same skill row).
func TestBuffLimitRecastPct(t *testing.T) {
	h := newHarness(t)
	cat := testCatalog()
	cat.Skills[40] = frozenArmorRow(true) // 120 s at level 1 (V TestBuffLimit)
	h.f.SetCatalog(cat)
	sp := SkillSpec{ID: 40, Level: 1}
	for _, c := range []struct {
		pct  int
		want time.Duration
	}{{0, 114 * time.Second}, {25, 90 * time.Second}, {50, 60 * time.Second}, {200, 12 * time.Second}} {
		if got, ok := h.f.buffLimitPct(sp, c.pct); !ok || got != c.want {
			t.Errorf("pct %d: %v %v, want %v", c.pct, got, ok, c.want)
		}
	}
}
