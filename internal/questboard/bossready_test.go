package questboard

import "testing"

func TestBossReadyOf(t *testing.T) {
	for _, class := range []string{"Sorceress", "paladin"} {
		got := bossReadyOf("andariel", class, 12)
		if got == nil {
			t.Fatalf("%s: no block", class)
		}
		want := BossReady{Level: 12, Recommended: 14, RecommendedMerc: 13, Floor: 11, FloorMerc: 10, Gap: 2, GapMerc: 1}
		if *got != want {
			t.Errorf("%s: got %+v want %+v", class, *got, want)
		}
	}
	if g := bossReadyOf("andariel", "sorceress", 20); g == nil || g.Gap != 0 || g.GapMerc != 0 {
		t.Errorf("above the level: %+v", g)
	}
	for _, c := range []struct {
		boss, class string
		level       int
	}{{"mephisto", "sorceress", 12}, {"", "sorceress", 12}, {"andariel", "", 12}, {"andariel", "bard", 12}, {"andariel", "sorceress", 0}} {
		if g := bossReadyOf(c.boss, c.class, c.level); g != nil {
			t.Errorf("%+v: want nil, got %+v", c, g)
		}
	}
}
