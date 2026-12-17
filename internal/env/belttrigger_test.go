package env

import "testing"

func TestBeltTriggerDefaultOnAndReady(t *testing.T) {
	if DefaultTownTuning().BeltTrigger != 1 {
		t.Fatal("town.beltTrigger must default to 1: the SoloLeveling trip trigger")
	}
	for _, c := range []struct {
		level, gold int
		tome, want  bool
	}{{3, 501, true, true}, {2, 501, true, false}, {3, 500, true, false}, {3, 501, false, false}} {
		if got := BeltTriggerReady(c.level, c.gold, c.tome); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
