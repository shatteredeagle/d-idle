package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// The regular chore plan carries one staging cast exactly when it buys antidotes (the boss stage kit applies).
func TestFullChoresStageCasts(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name string
			lvl  int
			want int
		}{{"far below the Andariel kit", 3, 0}, {"kit level", 40, 1}} {
			rg := newRig(t)
			rg.r.obMu.Lock()
			rg.r.ob.lastSnap = &d2.Snapshot{State: d2.StateInGame, Player: &d2.Player{Area: 1, Level: tc.lvl, Class: class, Difficulty: d2.Normal, Life: 100, MaxLife: 100}}
			rg.r.obMu.Unlock()
			p := rg.r.fullChores("loop")
			if (p.Antidotes > 0) != (tc.want > 0) {
				t.Fatalf("%v %s: Antidotes %d, want >0 %v", class, tc.name, p.Antidotes, tc.want > 0)
			}
			if p.StageCasts != tc.want {
				t.Errorf("%v %s: StageCasts %d, want %d", class, tc.name, p.StageCasts, tc.want)
			}
		}
	}
	if p := (ChorePlan{Potions: true}); func() int { p.stageKit(); return p.StageCasts }() != 0 {
		t.Error("a plan without antidotes got a staging cast")
	}
}
