package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// startDeadRig: the first snapshot the runner ever sees is already dead in Stony Field (area 4), and an older
// record (value 1500, 5 min ago, not retrieved) is seeded in the death log, as the lab corpse row does.
func startDeadRig(t *testing.T, class d2.Class) (*rig, *recovery, *d2.Snapshot) {
	g, _, _ := repeatRig(t)
	g.r.e.Tune.Bot.CorpseValueMin = 1000
	g.w.set(func(w *world) { w.class, w.level, w.area, w.life, w.mode = class, 8, 4, 0, combat.ModeDead })
	now := g.clock.Now()
	older := DeathRecord{Time: now.Add(-5 * time.Minute), Area: 4, AreaName: "Stony Field", CorpseValue: 1500, Pos: input.Point{X: 227, Y: 55}}
	g.r.obMu.Lock()
	g.r.dlog.add(older)
	g.r.obMu.Unlock()
	g.observeAt(now)
	s, _ := g.w.snapshot()
	g.r.obMu.Lock()
	last := *g.r.dlog.last()
	g.r.obMu.Unlock()
	return g, &recovery{rec: last, area: last.Area, pos: last.Pos, at: now}, s
}

func TestStartDeadRecordDecision(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, rec, s := startDeadRig(t, class)
		ok, why := g.r.retrievalDecision(rec, s)
		t.Logf("%v: record value=%d pos=%v unknown=%v target=%v -> ok=%v why=%q", class, rec.rec.CorpseValue, rec.rec.Pos, rec.rec.Unknown, rec.target, ok, why)
		if !ok || rec.target.IsZero() || rec.pos.X != 227 || rec.pos.Y != 55 {
			t.Errorf("%v: start-dead did not defer to the older record: ok=%v why=%q target=%v pos=%v", class, ok, why, rec.target, rec.pos)
		}
	}
}

// An unknown-value record is not a death the bot suffered: it never counts toward a spiral ban by itself.
func TestStartDeadNoSpiral(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, rec, _ := startDeadRig(t, class)
		g.r.e.Tune.Bot.SpiralDeaths = 2 // the seeded record plus the unknown one would ban
		g.r.deathPolicy(g.clock.Now(), rec)
		if g.r.banned(4) {
			t.Errorf("%v: unknown-value record banned Stony Field", class)
		}
	}
}
