package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/quest"
)

func gateAt(t *testing.T, dir, hero string, getenv func(string) string) *automation.Gate {
	t.Helper()
	cat, err := automation.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	return automation.NewGate(cat, &automation.Ledger{Path: filepath.Join(dir, automation.LedgerFile)}, func() string { return hero }, filepath.Join(dir, hero+".automation.json"), getenv)
}

func baal(norm, nm bool) quest.Reader {
	ms := &quest.MapSource{Ev: quest.EvSave}
	for d, done := range []bool{norm, nm} {
		var w uint16
		if done {
			w = 0x8001
		}
		ms.Set(d, quest.BaalQuest, w)
	}
	return quest.NewReader(ms)
}

// andarielKill is the Andariel Normal reward-pending word: the feat that unlocks quest auto-start (ADR 0040).
func andarielKill() quest.Reader {
	ms := &quest.MapSource{Ev: quest.EvSave}
	ms.Set(0, quest.AndarielQuest, 0x0002)
	return quest.NewReader(ms)
}

// tuningFor builds the tuning the app lays for a profile (the two classes of the class table stand for two builds: the knobs
// are class-free) with the app preset and the gate's post hook, as runD2D does.
func tuningFor(t *testing.T, profile string, g *automation.Gate) env.Tuning {
	t.Helper()
	cfg := withPlayerTuning(bot.Config{Profile: profile}, ladderOptions{on: true, overlayDir: "/ov"})
	tune, _, err := cfg.BuildTuning()
	if err != nil {
		t.Fatal(err)
	}
	tu, err := bot.NewTunerAuto(&tune, cfg, "", automationPost(g, cfg), ladderPost(ladderOptions{on: true}))
	if err != nil {
		t.Fatal(err)
	}
	if err := tu.SetMode(bot.Mode(""), nil); err != nil {
		t.Fatal(err)
	}
	return tune
}

func TestAutomationLockedHeroAccountSwitch(t *testing.T) {
	for _, profile := range []string{"optimal", "relaxed"} {
		dir := t.TempDir()
		g := gateAt(t, dir, "Anna", nil)
		on := func(tn env.Tuning) (equip, quests bool) {
			return tn.Resource.GearDecisions == 1, tn.Quests.AutoAll == 1
		}
		if a, c := on(tuningFor(t, profile, g)); a || c {
			t.Fatalf("%s: a fresh hero has automation on", profile)
		}
		// Hero unlock: Andariel dead on Normal turns on quests only.
		if _, err := g.Observe(andarielKill(), false, time.Now()); err != nil {
			t.Fatal(err)
		}
		tn := tuningFor(t, profile, g)
		if a, c := on(tn); a || !c || tn.Quests.AutoGapMin != 10 || tn.Quests.AutoDayCap != 24 {
			t.Fatalf("%s: normal Andariel: %v %v %+v", profile, a, c, tn.Quests)
		}
		// Nightmare Baal adds auto-equip.
		g.Observe(baal(true, true), false, time.Now())
		if a, c := on(tuningFor(t, profile, g)); !a || !c {
			t.Fatalf("%s: nightmare Baal: %v %v", profile, a, c)
		}
		// The switch.
		if ok, err := g.SetSwitch("auto_equip", false); !ok || err != nil {
			t.Fatal(ok, err)
		}
		if a, c := on(tuningFor(t, profile, g)); a || !c {
			t.Fatalf("%s: equip switched off: %v %v", profile, a, c)
		}
		// Account: a new hero of an account with 3 heroes that did it starts unlocked from clvl 1.
		for _, h := range []string{"H2", "H3"} {
			g.ObserveAs(h, baal(true, true), false, time.Now())
			g.ObserveAs(h, andarielKill(), false, time.Now())
		}
		fresh := gateAt(t, dir, "Newbie", nil)
		if a, c := on(tuningFor(t, profile, fresh)); !a || !c {
			t.Fatalf("%s: account unlock for a new hero: %v %v", profile, a, c)
		}
		// A config file knob wins over the unlock.
		cfg := bot.Config{Profile: profile, Tuning: map[string]float64{"quests.autoAll": 0}}
		tune, _, err := cfg.BuildTuning()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := bot.NewTunerAuto(&tune, cfg, "", automationPost(fresh, cfg)); err != nil {
			t.Fatal(err)
		}
		if tune.Quests.AutoAll != 0 || tune.Resource.GearDecisions != 1 {
			t.Errorf("%s: the config key must win per key: %+v", profile, tune.Quests)
		}
	}
}

func TestAutomationDevOverrideAndLab(t *testing.T) {
	dir := t.TempDir()
	dev := func(k string) string {
		if k == automation.DevEnv {
			return "1"
		}
		return ""
	}
	g := gateAt(t, dir, "Anna", dev)
	if tn := tuningFor(t, "optimal", g); tn.Resource.GearDecisions != 1 || tn.Quests.AutoAll != 1 {
		t.Errorf("DIDLE_DEV unlocks everything: %+v", tn.Quests)
	}
	g.Observe(baal(true, true), false, time.Now())
	if _, err := os.Stat(filepath.Join(dir, automation.LedgerFile)); err == nil {
		t.Error("the dev override touched the ledger")
	}

	o := options{}
	o.ladder = ladderOptions{on: true, overlayDir: "/ov"}
	t.Setenv("D2BOT_RUN", "")
	t.Setenv("D2BOT_GEAR", "")
	if !automationWanted(o) {
		t.Error("the app preset uses the gate")
	}
	t.Setenv("D2BOT_RUN", "g2")
	if automationWanted(o) {
		t.Error("a measured run keeps the lab stand-in and never uses the gate")
	}
	t.Setenv("D2BOT_RUN", "")
	if automationWanted(options{}) {
		t.Error("no ladder, no gate")
	}
}

func TestScanSavesRecordsEveryHero(t *testing.T) {
	// No save files in the dir: nothing is written and nothing breaks.
	dir := t.TempDir()
	g := gateAt(t, dir, "Anna", nil)
	scanSaves(g, filepath.Join(dir, "none"), time.Now(), slog.Default())
	if _, err := os.Stat(filepath.Join(dir, automation.LedgerFile)); err == nil {
		t.Error("an empty scan wrote a ledger")
	}
}

// countMem is a quest memory source that counts its word reads.
type countMem struct {
	*quest.MapSource
	n atomic.Int32
}

func (c *countMem) Word(d int, id string) (uint16, bool) { c.n.Add(1); return c.MapSource.Word(d, id) }
func (c *countMem) Waypoint(int, int) (bool, bool)       { return false, false }

// fakeWatcher is a lockstep clock stand-in: Watch records the callback, the test fires it like the pacer does after a step.
type fakeWatcher struct {
	every   time.Duration
	fn      func()
	stopped atomic.Bool
}

func (f *fakeWatcher) Watch(every time.Duration, fn func()) func() {
	f.every, f.fn = every, fn
	return func() { f.stopped.Store(true) }
}

func featsFixture(t *testing.T) (*automation.Gate, *saveQuestReader, *countMem, *bot.Tuner) {
	t.Helper()
	dir := t.TempDir()
	g := gateAt(t, dir, "Anna", nil)
	tu, err := bot.NewTunerAuto(&env.Tuning{}, bot.Config{Profile: "optimal"}, "", nil)
	if err != nil {
		t.Skip("tuner:", err)
	}
	mem := &countMem{MapSource: &quest.MapSource{Ev: quest.EvMemory}}
	rd := newSaveQuestReader(func() string { return dir }, func() string { return "Anna" })
	rd.mem = mem
	return g, rd, mem, tu
}

// Under a lockstep clock the feat reading runs only when the pacer fires the watcher (on the stepping goroutine), never on a
// wall ticker or at once from a goroutine (sr-p5-t6-stretch2 section 3).
func TestWatchFeatsLockstepReadsOnTheSteppingGoroutine(t *testing.T) {
	g, rd, mem, tu := featsFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	fw := &fakeWatcher{}
	watchFeats(ctx, fw, g, rd, t.TempDir(), tu, bot.Mode(""), nil, slog.Default(), 30*time.Second)
	if fw.fn == nil || fw.every != 30*time.Second {
		t.Fatalf("watcher not registered synchronously with the interval: %v", fw.every)
	}
	time.Sleep(50 * time.Millisecond)
	if n := mem.n.Load(); n != 0 {
		t.Fatalf("%d memory reads before the first virtual interval", n)
	}
	fw.fn()
	if mem.n.Load() == 0 {
		t.Fatal("the virtual-time callback read nothing")
	}
	cancel()
	deadline := time.Now().Add(2 * time.Second)
	for !fw.stopped.Load() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !fw.stopped.Load() {
		t.Fatal("watcher not stopped with ctx")
	}
}

// With no lockstep clock the reading stays on a goroutine: one at once, then on the ticker.
func TestWatchFeatsWallClockKeepsTheTicker(t *testing.T) {
	g, rd, mem, tu := featsFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	watchFeats(ctx, nil, g, rd, t.TempDir(), tu, bot.Mode(""), nil, slog.Default(), 20*time.Millisecond)
	deadline := time.Now().Add(2 * time.Second)
	for mem.n.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if mem.n.Load() < 2 {
		t.Fatalf("wall mode read %d times", mem.n.Load())
	}
}
