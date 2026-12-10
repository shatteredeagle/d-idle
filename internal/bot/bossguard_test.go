package bot

import (
	"testing"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/d2"
)

// pickAreas lists every area the plan offers a hero of class at levels 1..30 with ex excluded.
func pickAreas(t *testing.T, p *Plan, class string, ex map[int]bool, melee bool) map[int][]int {
	t.Helper()
	out := map[int][]int{}
	for lvl := 1; lvl <= 30; lvl++ {
		o := PickOptions{Margin: 0, Slack: 1, Exclude: ex, FullKit: true, Melee: melee, Class: class, Merc: true}
		if st, ok := p.Pick("normal", lvl, o); ok {
			out[st.Area] = append(out[st.Area], lvl)
		}
	}
	return out
}

// Which plan file is active must not decide whether the hero walks into Andariel's level: the Paladin runs level plan v3
// (no area 37 slice), the Sorceress the progression fallback (area 37 enters at 14). Without the guard they differ; with
// it neither is ever sent there while the boss's act gate is unmet (owner decision 2026-12-04, card bosslog).
func TestBossGuardTreatsBothPlansTheSame(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	enc, err := boss.Encounters()
	if err != nil {
		t.Fatal(err)
	}
	area := enc["Andariel"].Stage.Area
	if area == 0 {
		t.Fatal("encounters.json has no Andariel stage area")
	}
	heroes := []struct {
		class string
		melee bool
	}{{"paladin", true}, {"sorceress", false}}
	// before: the plan choice decides (documents the accident)
	pal, sor := pickAreas(t, p, "paladin", nil, true)[area], pickAreas(t, p, "sorceress", nil, false)[area]
	if len(pal) != 0 || len(sor) == 0 {
		t.Fatalf("the accident is gone without the guard (paladin %v, sorceress %v): update this test", pal, sor)
	}
	guard := bossGuardAreas(p.Steps["normal"], func(b string) int { return enc[b].Stage.Area }, func(string) bool { return true })
	if len(guard) != 1 || guard[0] != area {
		t.Fatalf("guard areas %v, want [%d]", guard, area)
	}
	ex := map[int]bool{guard[0]: true}
	for _, h := range heroes {
		if lv := pickAreas(t, p, h.class, ex, h.melee)[area]; len(lv) != 0 {
			t.Errorf("%s is sent to area %d at levels %v with the guard on", h.class, area, lv)
		}
	}
	// the guard lifts when the gate is met or the boss is dead
	if got := bossGuardAreas(p.Steps["normal"], func(b string) int { return enc[b].Stage.Area }, func(string) bool { return false }); len(got) != 0 {
		t.Errorf("gate met: %v", got)
	}
}

func TestBossGuardNoAreaLiteral(t *testing.T) {
	// a row naming a boss that has no encounter area adds nothing (and never panics)
	steps := []Step{{Area: 37, BossGuard: "Nobody"}, {Area: 5}}
	if got := bossGuardAreas(steps, func(string) int { return 0 }, func(string) bool { return true }); len(got) != 0 {
		t.Errorf("%v", got)
	}
}

// The wiring: with the board on, an unmet act gate of Andariel's quest and her alive, the exclusion every picker starts from
// holds her level, for a Paladin and for a Sorceress; a met gate gives it back. The area is read from encounters.json.
func TestBossGuardRunnerExcludesWhileGateUnmet(t *testing.T) {
	enc, err := boss.Encounters()
	if err != nil {
		t.Fatal(err)
	}
	area := enc["Andariel"].Stage.Area
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			g.r.d.Plan, err = LoadPlan("")
			if err != nil {
				t.Fatal(err)
			}
			g.run()
			defer g.finish()
			g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
			rt := g.r.qbRT()
			set := func(k string) {
				rt.mu.Lock()
				rt.gateSeen = map[string]string{"sisters_to_the_slaughter": k}
				rt.mu.Unlock()
			}
			set("gate_torso")
			ex := map[int]bool{}
			if w := g.r.bossGuardExclude(ex, g.r.latest()); !ex[area] || w == "" {
				t.Fatalf("gate unmet: area %d not excluded: %v %q", area, ex, w)
			}
			set("")
			ex = map[int]bool{}
			if g.r.bossGuardExclude(ex, g.r.latest()); ex[area] {
				t.Fatalf("gate met: the level is open again, got %v", ex)
			}
		})
	}
}
