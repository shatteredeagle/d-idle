package leveler

import (
	"slices"
	"testing"

	"d2lod-bot/internal/combat"
)

// brokenLightning are the two Sorceress skills that are broken on the lab d2d (re-hit and a different cast than
// game.exe: docs/capabilities.md, docs/d2d-deviations.md R01); the capability table blocks them.
var brokenLightning = []string{"Lightning", "Chain Lightning"}

// TASK-1294 AC1/AC2: every Sorceress profile keeps both skills in avoid and no band lists them (a band that lists a
// blocked skill is a trap the day the block is lifted without a proof).
func TestSorceressProfilesNeverBandBrokenLightning(t *testing.T) {
	n := 0
	for _, p := range combat.Profiles() {
		if p.Class != "sorceress" {
			continue
		}
		n++
		for _, sk := range brokenLightning {
			if !slices.Contains(p.Avoid, sk) {
				t.Errorf("sorceress/%s: %s missing from avoid", p.Build, sk)
			}
			for i, b := range p.Bands {
				if slices.Contains(b.Attack, sk) || b.Requires == sk {
					t.Errorf("sorceress/%s band %d lists %s", p.Build, i, sk)
				}
			}
			if !combat.Blocked(sk) || combat.Playable(sk) {
				t.Errorf("%s: blocked %v playable %v", sk, combat.Blocked(sk), combat.Playable(sk))
			}
		}
	}
	if n < 2 {
		t.Fatalf("only %d sorceress profiles found; the guard is not looking", n)
	}
}

// TASK-1294 AC1: the plan tables a Sorceress follows by default (cold normal30, fire) spend no point on either skill.
// The Lightning-line fallback tables bought them until TASK-1348 (they spend Fire Bolt and Ice Bolt in those rows now).
func TestSorceressPlanTablesSkipBrokenLightning(t *testing.T) {
	spends := func(name string) (bool, bool) {
		lb, err := LoadBuild(name, "")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, r := range lb.Rows {
			for _, s := range r.Skills {
				if slices.Contains(brokenLightning, s.Skill) && s.Points > 0 {
					return true, lb.Class == "sorceress"
				}
			}
		}
		return false, lb.Class == "sorceress"
	}
	for _, name := range []string{"sorceress_normal30", "sorceress_fire_normal30"} {
		if sp, _ := spends(name); sp {
			t.Errorf("%s spends points on Lightning or Chain Lightning", name)
		}
	}
	// every Sorceress table in the catalog, the Lightning-line ones included, spends nothing on either skill
	sorc := 0
	for name := range buildFiles {
		sp, isSorc := spends(name)
		if !isSorc {
			continue
		}
		sorc++
		if sp {
			t.Errorf("%s spends points on Lightning or Chain Lightning", name)
		}
	}
	if sorc < 4 {
		t.Fatalf("only %d sorceress tables found; the guard is not looking", sorc)
	}
}
