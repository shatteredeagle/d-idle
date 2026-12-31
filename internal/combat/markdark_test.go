package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// The Battle Cry and War Cry rows are profile data flagged dark: they act only with combat.darkMarks at 1 (card
// kolbotbarbmarks). Howl, the shipped crowd row, is not dark.
func TestDarkMarkRowsShippedData(t *testing.T) {
	for build, want := range map[string]string{"warcry": "War Cry", "whirlwind": "Battle Cry"} {
		pr := ProfileFor(d2.Barbarian, Build(build))
		var got *MarkRule
		for i, r := range pr.markRows() {
			if r.Name == "Howl" && r.Dark {
				t.Errorf("%s: Howl is dark", build)
			}
			if r.Name == want {
				got = &pr.markRows()[i]
			}
		}
		if got == nil || !got.Dark || !got.Self || got.Radius != 5 || got.Source == "" {
			t.Fatalf("%s: row %q = %+v", build, want, got)
		}
	}
	h := newHarness(t)
	rows := ProfileFor(d2.Barbarian, Build("warcry")).markRows()
	for knob, wantRows := range map[int]int{0: 1, 1: len(rows)} {
		h.f.e.Tune.Combat.DarkMarks = knob
		if n := len(h.f.liveMarkRows(rows)); n != wantRows {
			t.Errorf("darkMarks %d: %d live rows, want %d", knob, n, wantRows)
		}
	}
}

// The "trash" when skips bosses and elites; the same rule on a second class's self row.
func TestMarkTrashWhen(t *testing.T) {
	h := newHarness(t)
	for _, c := range []struct{ name, skill string }{{"barbarian War Cry", "War Cry"}, {"second class Cloak", "Cloak of Shadows"}} {
		rows := []MarkRule{{Name: c.skill, When: "trash", Self: true, Radius: 5, MinNear: 2, Source: "U test"}}
		known := map[string]SkillSpec{c.skill: {Name: c.skill, Key: "f6", Cost: 4}}
		cast := func(elite bool) bool {
			h.f.mark = markState{}
			p := &d2.Player{X: 100, Y: 100, Life: 100, MaxLife: 100, Mana: 50, MaxMana: 50}
			var hs []Target
			for i := 0; i < 3; i++ {
				hs = append(hs, Target{Unit: mon(uint32(10+i), 1, 103, 100+i%2), Dist: 3, LifePct: 100, Elite: elite})
			}
			got, ok := h.f.markChoose(p, rows, known, hs)
			return ok && got.at == (input.Point{X: 100, Y: 100})
		}
		if !cast(false) {
			t.Errorf("%s: no cast at a trash pack", c.name)
		}
		if cast(true) {
			t.Errorf("%s: cast at an elite pack", c.name)
		}
	}
}
