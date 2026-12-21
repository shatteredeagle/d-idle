package bot

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/admit"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/task"
)

// admitRig is a rig for one class with the given kit, life and area; EarlyRoute 1 so every row is on.
func admitRig(t *testing.T, class d2.Class, level, area, life, potions int, tp bool) *rig {
	t.Helper()
	g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) {
		tu.Route.EarlyRoute = 1
	})
	g.w.set(func(w *world) {
		w.class, w.level, w.area, w.life, w.maxL = class, level, area, life, 176
		var keep []d2.Unit
		for _, u := range w.items {
			if u.Class != 1 && u.Class != 5 {
				keep = append(keep, u)
			}
		}
		w.items = keep
		if tp {
			w.items = append(w.items, d2.Unit{ID: 799, Type: d2.TypeItem, Class: 5, Item: &d2.Item{Where: d2.ContInventory}})
		}
		for i := 0; i < potions; i++ {
			w.items = append(w.items, d2.Unit{ID: uint32(700 + i), Type: d2.TypeItem, Class: 1, Item: &d2.Item{Where: d2.ContBelt}})
		}
	})
	g.r.poll()
	return g
}

// The function answers the same words as the old judges on the four entry rows. Two classes, kit and life cases of the Questy incidents.
func TestAdmissionEqualsOldJudges(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, tc := range []struct {
			level, area, life, potions int
			tp                         bool
		}{{12, 1, 176, 1, true}, {12, 2, 176, 0, true}, {12, 2, 90, 1, false}, {12, 2, 170, 1, false}, {12, 2, 90, 4, false}, {5, 1, 176, 0, true}, {8, 1, 176, 0, false}, {20, 2, 176, 6, true}} {
			g := admitRig(t, class, tc.level, tc.area, tc.life, tc.potions, tc.tp)
			s := g.r.latest()
			for _, a := range []int{2, 3, 4, 5, 10} {
				if a == tc.area {
					continue
				}
				if got, old := g.r.admitEnter(s, a), g.r.rowsEnterWhy(s, a); got != old {
					t.Errorf("%v %+v area %d: admit %q, old %q", class, tc, a, got, old)
				}
			}
		}
	}
}

// A refusal reaches ops status --why with its row, need and wake; the town exit asks the quest-walk row.
func TestAdmissionExplainLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := admitRig(t, class, 12, 2, 176, 0, true)
		s := g.r.latest()
		if why := g.r.areaGuardWhy(s, 4); why == "" {
			t.Fatalf("%v: no potions must close area 4", class)
		}
		ex := g.r.Explain().Admission
		if ex.Row == "" || ex.Need != "needs_potions" || ex.Wake == "" || ex.Last == "" || ex.Mode != "control" {
			t.Errorf("%v: admission line %+v", class, ex)
		}
	}
	g := admitRig(t, d2.Paladin, 8, 1, 176, 0, true)
	why, kit := g.r.admitLeave(g.r.latest())
	oldWhy, oldKit := g.r.questWalkCheck(g.r.latest())
	if why != oldWhy || kit != oldKit || why == "" {
		t.Errorf("quest walk exit: control %q %v, old %q %v", why, kit, oldWhy, oldKit)
	}
}

// Fable review part 7, section 4, difference 2: Duriel's Lair (area 73) is on the tombs road and has its own row with the
// caster life floor of 220. The old judge took the first row only, so a caster with max life 176 walked in while the
// function refused: a new-only differ. Both now ask every row; the pair agrees and both refuse. The Paladin (melee floor
// 220 on both rows) was refused by both before and after: the second build.
func TestAdmissionDurielLairAsksEveryRoadRow(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := admitRig(t, class, 30, 46, 176, 6, true)
		s := g.r.latest()
		old := g.r.earlyRouteWhy(s, 73)
		if !strings.Contains(old, "life 220 needed") {
			t.Fatalf("%v: the old judge lets max life 176 into Duriel's Lair: %q", class, old)
		}
		if got := g.r.admitEnter(s, 73); got != old {
			t.Fatalf("%v: admitEnter %q, old %q", class, got, old)
		}
		w := &task.World{}
		g.r.fillEarly(w)
		if _, blocked := w.EarlyBlocked[73]; !blocked {
			t.Fatalf("%v: the task layer says Duriel's Lair is open while the hop refuses", class)
		}
	}
}

// Difference 1: the lean entry row under the owner's try anyway. The old judge held (no exemption), the function let
// through: an old-only differ. Both exempt now. Without the try both still hold (the must-fail half). Two classes.
func TestAdmissionLeanRowIsExemptUnderTry(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, try := range []bool{false, true} {
			task.SetTry(try)
			g := admitRig(t, class, 12, 2, 90, 1, false)
			got := g.r.admitEnter(g.r.latest(), 3)
			task.SetTry(false)
			if held := got != ""; held == try {
				t.Fatalf("%v try %v: entry words %q", class, try, got)
			}
		}
	}
}

// admitNote keeps the last refusal for ops and ignores an open verdict.
func TestAdmissionNoteKeepsTheLastRefusal(t *testing.T) {
	g := admitRig(t, d2.Paladin, 12, 2, 176, 4, true)
	ref := admit.Verdict{Refused: true, Why: "new words", Row: "row", Need: "needs_potions"}
	g.r.admitNote(3, admit.Level, ref)
	g.r.admitNote(4, admit.Level, admit.Allow)
	ex := g.r.admissionExplain()
	if ex.Last != "area 3 level: new words" || ex.Row != "row" || ex.Need != "needs_potions" {
		t.Fatalf("admission line %+v", ex)
	}
}

// Card brokefarm (RK6186): admitEnter keeps the Pit road life floor for a waived hero (the waiver drops the portal only); the
// level floor and a hero with a real scroll are unchanged. The caster floor was dropped by card upfloor, so a waived caster is
// open at low life and only the Paladin keeps the life refusal (floor 180).
func TestAdmissionBrokeWaiveKeepsRoadLifeFloor(t *testing.T) {
	const pit = 10
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := brokeRig(t, class, 30, 10, nil) // clvl 30, no scroll, broke
		g.w.set(func(w *world) { w.maxL, w.life = 80, 80 })
		g.r.poll()
		lowLifeRefused := class == d2.Paladin
		if got := g.r.admitEnter(g.r.latest(), pit); lowLifeRefused && !strings.Contains(got, "life ") {
			t.Fatalf("%v first ask %q, want the life refusal", class, got)
		}
		g.clock.Sleep(31 * time.Minute)
		g.r.poll()
		if got := g.r.admitEnter(g.r.latest(), pit); lowLifeRefused && !strings.Contains(got, "life ") || !lowLifeRefused && got != "" {
			t.Errorf("%v waived: %q, want the life refusal only for the melee class", class, got)
		}
		g.w.set(func(w *world) { w.maxL, w.life = 300, 300 })
		g.r.poll()
		if got := g.r.admitEnter(g.r.latest(), pit); got != "" {
			t.Errorf("%v waived with life: %q, want open (the scroll is waived)", class, got)
		}
		g.w.set(func(w *world) { w.level = 1 })
		g.r.poll()
		if got := g.r.admitEnter(g.r.latest(), pit); !strings.Contains(got, "level ") {
			t.Errorf("%v waived at clvl 1: %q, want the level refusal", class, got)
		}
	}
}
