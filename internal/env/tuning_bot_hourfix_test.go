package env

import "testing"

// docs/hourfix.md: the first-hour defaults. Changing one needs the doc and a new hour's evidence.
func TestHourfixDefaults(t *testing.T) {
	b, l := DefaultBotTuning(), DefaultLootTuning()
	if b.ClearIdleMin != 3 {
		t.Errorf("bot.clearIdleMin = %d, want 3", b.ClearIdleMin)
	}
	if l.PoorMinSell != 20 {
		t.Errorf("loot.poorMinSell = %d, want 20", l.PoorMinSell)
	}
}

func TestPresetApp(t *testing.T) {
	for _, c := range []struct {
		mode     int
		measured bool
		app      bool
	}{{0, false, true}, {0, true, false}, {1, true, true}, {2, false, false}} {
		if got := PresetApp(c.mode, c.measured); got != c.app {
			t.Errorf("mode %d measured %v: %v", c.mode, c.measured, got)
		}
	}
}
