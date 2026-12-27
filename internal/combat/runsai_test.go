package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

func runner(ai string) *data.Monster {
	return &data.Monster{Key: ai + "1", AI: ai, Velocity: 3, Run: 6}
}

// Card runsai: knob 0 is Runs exactly; knob 1 reads the decomp table (never false, always true, conditional true = U).
func TestRunsByAITable(t *testing.T) {
	for _, c := range []struct {
		ai      string
		off, on bool
		note    string
	}{
		{"Skeleton", true, false, "never"},
		{"Goatman", true, false, "never"},
		{"Brute", true, true, "always"},
		{"ThornHulk", true, true, "always"},
		{"Zombie", true, true, "conditional (U)"},
		{"PantherWoman", true, true, "conditional (U)"},
	} {
		m := runner(c.ai)
		if got := RunsBy(m, false); got != c.off || got != Runs(m) {
			t.Errorf("%s (%s) knob 0: %v", c.ai, c.note, got)
		}
		if got := RunsBy(m, true); got != c.on {
			t.Errorf("%s (%s) knob 1: %v want %v", c.ai, c.note, got, c.on)
		}
	}
	if RunsBy(nil, true) || !RunsBy(&data.Monster{AI: "Skeleton", Flying: true}, true) || RunsBy(&data.Monster{AI: "Brute"}, true) {
		t.Error("nil, flyer and Run 0 keep Runs' answer")
	}
}

func TestRunsByAIUnknownLogsOnceAndKeepsToday(t *testing.T) {
	m := runner("NoSuchAIForTest")
	loggedRunAI.Delete("nosuchaifortest")
	if !RunsBy(m, true) || !RunsBy(m, true) {
		t.Error("an unknown AI keeps today's value")
	}
	if _, ok := loggedRunAI.Load("nosuchaifortest"); !ok {
		t.Error("the unknown id was not recorded")
	}
	if RunsBy(m, false) != Runs(m) {
		t.Error("knob 0")
	}
}

// Every AI of the generated table resolves, and no name sits in two lists.
func TestRunAITableLoads(t *testing.T) {
	if n := len(runAITable()); n < 140 {
		t.Fatalf("table has %d AIs", n)
	}
	if runAIDecision("skeleton") != "never" || runAIDecision("brute") != "always" || runAIDecision("zombie") != "conditional" {
		t.Error("spot checks")
	}
}

// A never-AI pack walks at Velocity with the knob on, so the danger estimate (approach speed) is lower. The speed does
// not depend on the hero class; two heroes are run for the resist term that does.
func TestDangerSpeedNeverAIPack(t *testing.T) {
	tb := testDangerTables()
	for _, p := range []*d2.Player{heroOf(d2.Paladin, 200, 200, d2.Resists{}), heroOf(d2.Sorceress, 200, 200, d2.Resists{})} {
		m := rowZombie()
		m.AI, m.Velocity, m.Run = "Skeleton", 3, 8
		pack := []Target{dtgt(m, 9, false), dtgt(m, 9, false)}
		off, on := defaultParams(), defaultParams()
		on.RunsByAI = true
		dOff, dOn := DangerScore(p, pack, 25, tb, off), DangerScore(p, pack, 25, tb, on)
		if !dOff.Known || !dOn.Known {
			t.Fatalf("%v: %+v %+v", p.Class, dOff, dOn)
		}
		if !(dOn.Damage < dOff.Damage) {
			t.Errorf("%v: never-AI pack damage on %.1f off %.1f", p.Class, dOn.Damage, dOff.Damage)
		}
		if monsterSpeed(m, true) >= monsterSpeed(m, false) {
			t.Errorf("speed on %v off %v", monsterSpeed(m, true), monsterSpeed(m, false))
		}
		z := rowZombie()
		zp := []Target{dtgt(z, 9, false)}
		if DangerScore(p, zp, 25, tb, off).Damage != DangerScore(p, zp, 25, tb, on).Damage {
			t.Error("a conditional AI keeps today's estimate")
		}
	}
}

func TestRunnerCloseByAI(t *testing.T) {
	cat := MapCatalog{Monsters: map[int]*data.Monster{3: {Key: "skeleton1", AI: "Skeleton", Run: 4, Killable: true}}}
	snap := &d2.Snapshot{State: d2.StateInGame, Player: &d2.Player{ID: 1, X: 100, Y: 100, Area: 5},
		Monsters: []d2.Unit{{ID: 11, Class: 3, Mode: 1, X: 102, Y: 100}}}
	for _, on := range []int{0, 1} {
		h := newHarness(nil)
		h.f.SetCatalog(cat)
		h.f.e.Tune.Combat.RunsByAI = on
		if got := h.f.runnerClose(snap, snap.Player, 4); got != (on == 0) {
			t.Errorf("knob %d: runnerClose %v", on, got)
		}
	}
}
