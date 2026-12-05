package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

func tgt(id uint32, dist float64, kill bool) Target {
	return Target{Unit: d2.Unit{ID: id}, Dist: dist, KillFast: kill, LifePct: 100}
}

func commitOf(t *testing.T, c d2.Class) (*CommitParams, bool) {
	t.Helper()
	pr := ProfileFor(c, "")
	if pr == nil || pr.Commit == nil {
		t.Fatalf("%v: profile has no commit block", c)
	}
	return pr.Commit, pr.MeleeClass()
}

// E4: two monsters at about the same distance swap first place as they shuffle; the committed target keeps it.
// Class free (the data row decides): the Paladin and the Sorceress profile both carry a stick bonus.
func TestCommitKeepsTheCurrentTarget(t *testing.T) {
	for _, c := range []d2.Class{d2.Paladin, d2.Sorceress} {
		cm, melee := commitOf(t, c)
		now := time.Unix(1000, 0)
		// target 1 has just been chosen; target 2 shuffles 0.5 subtiles closer than it
		ts := []Target{tgt(1, 10.5, false), tgt(2, 10, false)}
		old := RankFor(ts, 100, 0, melee)
		if old[0].Unit.ID != 2 {
			t.Fatalf("%v: setup: the old rule should prefer the nearer unit, got %d", c, old[0].Unit.ID)
		}
		got := RankWith(ts, 100, 0, RankOpts{Melee: melee, Commit: cm, Current: 1, Held: 200 * time.Millisecond, Now: now})
		if got[0].Unit.ID != 1 {
			t.Errorf("%v: the committed target lost first place to a shuffle: %d", c, got[0].Unit.ID)
		}
		// something already on us (adjacent) is not held back by the minimum commit time, only by the profile's rule
		ts = []Target{tgt(1, 10, false), tgt(2, 1.5, false)}
		got = RankWith(ts, 100, 0, RankOpts{Melee: melee, Commit: cm, Current: 1, Held: 100 * time.Millisecond, Now: now})
		if got[0].Unit.ID != 2 && cm.AdjacentDist > 0 {
			t.Errorf("%v: an adjacent monster must outrank a far committed target, got %d", c, got[0].Unit.ID)
		}
		// no commit block: today's ranking
		got = RankWith([]Target{tgt(1, 10.5, false), tgt(2, 10, false)}, 100, 0, RankOpts{Melee: melee, Current: 1, Now: now})
		if got[0].Unit.ID != 2 {
			t.Errorf("%v: nil commit must equal RankFor", c)
		}
	}
}

// E3: a kill-first shaman 5 to 8 subtiles away behind its pack outranked the Fallen hitting the hero. The melee rows
// rank the adjacent monster first; the Sorceress row keeps the kill-first bonus (a caster shoots over the pack).
func TestCommitAdjacentBeatsFarKillFirstForMelee(t *testing.T) {
	ts := []Target{tgt(1, 2, false), tgt(2, 5.5, true)}
	pal, _ := commitOf(t, d2.Paladin)
	if old := RankFor(ts, 100, 0, true); old[0].Unit.ID != 2 {
		t.Fatalf("setup: the old melee rule should pick the shaman, got %d", old[0].Unit.ID)
	}
	got := RankWith(ts, 100, 0, RankOpts{Melee: true, Commit: pal, Now: time.Unix(1, 0)})
	if got[0].Unit.ID != 1 {
		t.Errorf("Paladin: the adjacent Fallen must come first, got %d", got[0].Unit.ID)
	}
	sor, _ := commitOf(t, d2.Sorceress)
	got = RankWith(ts, 100, 0, RankOpts{Melee: false, Commit: sor, Now: time.Unix(1, 0)})
	if got[0].Unit.ID != 2 {
		t.Errorf("Sorceress: the kill-first shaman keeps its bonus, got %d", got[0].Unit.ID)
	}
}

// A demoted target ranks last (requeue) and comes back when the demotion ends; after maxRequeues the caller ignores it.
func TestDemoteRequeuesThenFallsBackToIgnore(t *testing.T) {
	for _, c := range []d2.Class{d2.Paladin, d2.Sorceress} {
		cm, melee := commitOf(t, c)
		h, _ := newHandGame(t)
		f := h.f
		clock := f.now()
		tg := tgt(7, 3, true)
		for i := 0; i < maxRequeues; i++ {
			if !f.demote(cm, tg, "test") {
				t.Fatalf("%v: requeue %d refused", c, i)
			}
			ts := []Target{tg, tgt(8, 9, false)}
			got := RankWith(ts, 100, 0, RankOpts{Melee: melee, Commit: cm, Demoted: f.commit.demoted, Now: clock})
			if got[0].Unit.ID != 8 {
				t.Errorf("%v: the demoted unit must rank last, got %d first", c, got[0].Unit.ID)
			}
			f.e.Clock.Sleep(time.Duration(cm.DemoteSec+1) * time.Second)
			clock = f.now()
			got = RankWith(ts, 100, 0, RankOpts{Melee: melee, Commit: cm, Demoted: f.commit.demoted, Now: clock})
			if got[0].Unit.ID != 7 {
				t.Errorf("%v: the demotion must end, got %d first", c, got[0].Unit.ID)
			}
		}
		if f.demote(cm, tg, "test") {
			t.Errorf("%v: after %d requeues the old ignore applies", c, maxRequeues)
		}
		if f.demote(nil, tg, "test") {
			t.Errorf("%v: no commit block, no requeue", c)
		}
	}
}

// Card engagetune: a ranged caster only chases the kill-first monster (a shaman) while it is within reach of its spells.
// Measured on the arena pack (docs/probes/engagement-tune-2026-12-04.md): without the reach the Sorceress started the
// fight on a shaman 26 subtiles behind the pack, with it the 10th kill came as early as before the commit block.
func TestSorceressKillFirstHasAReach(t *testing.T) {
	cm, melee := commitOf(t, d2.Sorceress)
	if cm.KillFirstReach <= 0 {
		t.Fatalf("the Sorceress profile has no killFirstReach: %+v", cm)
	}
	now := time.Unix(1000, 0)
	far := float64(cm.KillFirstReach) + 6
	ts := []Target{tgt(1, far, true), tgt(2, 9, false)}
	got := RankWith(ts, 100, 0, RankOpts{Melee: melee, Commit: cm, Now: now})
	if got[0].Unit.ID != 2 {
		t.Errorf("a shaman %.0f subtiles away outranked the nearer pack (first %d)", far, got[0].Unit.ID)
	}
	ts = []Target{tgt(1, float64(cm.KillFirstReach)-3, true), tgt(2, 9, false)}
	got = RankWith(ts, 100, 0, RankOpts{Melee: melee, Commit: cm, Now: now})
	if got[0].Unit.ID != 1 {
		t.Errorf("a shaman within reach lost the kill-first bonus (first %d)", got[0].Unit.ID)
	}
}

// The Paladin rows are unchanged by the tuning: melee kill-first reach stays short.
func TestPaladinKillFirstReachUnchanged(t *testing.T) {
	cm, _ := commitOf(t, d2.Paladin)
	if cm.KillFirstReach != 4 || cm.StickBonus != 800 || cm.MinCommitMs != 1500 {
		t.Errorf("Paladin commit block moved: %+v", cm)
	}
}
