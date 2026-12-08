package env

import "testing"

func TestBeltTriggerDefaultOffAndReady(t *testing.T) {
	if DefaultTownTuning().BeltTrigger != 0 {
		t.Fatal("town.beltTrigger must default to 0: main behaves as before")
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
