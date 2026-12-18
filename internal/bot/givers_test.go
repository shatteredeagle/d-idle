package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// The four run presets (card runswitch): marker + default knob = the measured path, no marker = the app path, a flipped
// knob under a marker = the other path. Two builds.
func TestRunPresetQuestGivers(t *testing.T) {
	cases := []struct {
		run    string
		preset int
		visits bool
	}{{"g1", 0, false}, {"", 0, true}, {"g1", 1, true}, {"", 2, false}}
	for _, cl := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range cases {
			t.Run(cl.String(), func(t *testing.T) {
				t.Setenv("D2BOT_RUN", c.run)
				t.Setenv("D2BOT_QUEST_GIVERS", "")
				g := ladderRig(t, cl, 6)
				g.r.e.Tune.Bot.PresetGivers = c.preset
				camp := task.NormalAct1(task.Act1Options{})
				if got := g.r.withQuestGivers(camp) != camp; got != c.visits {
					t.Errorf("run %q preset %d: visits %v, want %v", c.run, c.preset, got, c.visits)
				}
			})
		}
	}
}

func TestRunPresetFarmReset(t *testing.T) {
	cases := []struct {
		run    string
		preset int
		resets bool
	}{{"g1", 0, false}, {"", 0, true}, {"g1", 1, true}, {"", 2, false}}
	for _, cl := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range cases {
			t.Run(cl.String(), func(t *testing.T) {
				t.Setenv("D2BOT_RUN", "")
				g := farmLoopRig(t, cl, 90)
				g.farmAdvance(6*time.Minute, 60)
				g.farmAdvance(4*time.Minute, 3)
				t.Setenv("D2BOT_RUN", c.run)
				g.r.e.Tune.Bot.PresetFarmReset = c.preset
				if got := g.r.farmResetDue(2); got != c.resets {
					t.Errorf("run %q preset %d: reset %v, want %v", c.run, c.preset, got, c.resets)
				}
			})
		}
	}
}
