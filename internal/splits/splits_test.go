package splits

import (
	"testing"

	"d2lod-bot/internal/task"
)

func TestDefaultTableMatchesTaskQuests(t *testing.T) {
	tb, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"den": task.QDen, "cain": task.QCain, "blood_raven": task.QBurial, "countess": task.QTower, "smith": task.QTools, "andariel": task.QAndariel}
	for id, q := range want {
		i := tb.ByID(id)
		if i < 0 || tb.Defs[i].Quest != q {
			t.Errorf("split %s: want quest %s, got %+v", id, q, tb.Defs)
		}
	}
	if !tb.Defs[tb.ByID("countess")].Optional {
		t.Error("countess must be optional")
	}
}

func TestParseRejects(t *testing.T) {
	for _, s := range []string{
		`{"schema":"x","acts":[]}`,
		`{"schema":"didle.splits/1","acts":[{"act":1,"splits":[{"id":"a","title":"A","quest":"q"},{"id":"b","title":"B","quest":"q"}]}]}`,
		`{"schema":"didle.splits/1","acts":[{"act":1,"splits":[{"id":"a","title":"A"}]}]}`,
		`{"schema":"didle.splits/1","acts":[],"extra":1}`,
	} {
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}

// Two different tables (two builds' routes) behave the same: the tracker has no quest knowledge of its own.
func TestTrackerDeltasOncePre(t *testing.T) {
	for _, js := range []string{
		`{"schema":"didle.splits/1","acts":[{"act":1,"splits":[{"id":"a","title":"A","quest":"qa"},{"id":"b","title":"B","quest":"qb"}]}]}`,
		`{"schema":"didle.splits/1","acts":[{"act":1,"splits":[{"id":"a","title":"A","quest":"qa"}]},{"act":2,"splits":[{"id":"b","title":"B","quest":"qb"}]}]}`,
	} {
		tb, err := Parse([]byte(js))
		if err != nil {
			t.Fatal(err)
		}
		k := NewTracker(tb)
		for i := 0; i < 10; i++ {
			k.Tick()
		}
		got := k.Poll(0, map[string]bool{"qa": true}, Counters{Clvl: 5, Kills: 100, Deaths: 1}, true)
		if len(got) != 1 || !got[0].Pre || got[0].DMin != 0 {
			t.Fatalf("pre split: %+v", got)
		}
		for i := 0; i < 20; i++ {
			k.Tick()
		}
		got = k.Poll(0, map[string]bool{"qa": true, "qb": true}, Counters{Clvl: 8, Kills: 160, Deaths: 3}, false)
		if len(got) != 1 || got[0].ID != "b" || got[0].Min != 30 || got[0].DMin != 30 || got[0].DKills != 160 || got[0].DDeaths != 3 {
			t.Fatalf("second split: %+v", got)
		}
		if again := k.Poll(0, map[string]bool{"qa": true, "qb": true}, Counters{}, false); len(again) != 0 {
			t.Fatalf("fired twice: %+v", again)
		}
		if nm := k.Poll(1, map[string]bool{"qa": true}, Counters{}, false); len(nm) != 1 {
			t.Fatalf("other difficulty must fire again: %+v", nm)
		}
	}
}
