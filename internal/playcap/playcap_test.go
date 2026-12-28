package playcap

import (
	"path/filepath"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

// run ticks every 30 s for d.
func (c *clock) run(cp *Cap, d time.Duration) {
	for e := time.Duration(0); e < d; e += 30 * time.Second {
		c.t = c.t.Add(30 * time.Second)
		cp.Tick(true)
	}
}

func TestShippedValue(t *testing.T) {
	m, err := Minutes()
	if err != nil || m != 30 {
		t.Fatalf("Minutes() = %d, %v; want 30 (owner 2026-12-27, supersedes ADR 0036 item 6)", m, err)
	}
}

func TestParksOnceAndActReleases(t *testing.T) {
	ck := &clock{t: time.Unix(1e6, 0)}
	cp := New(60, ck.now, "")
	n := 0
	cp.SetOnPark(func() { n++ })
	cp.Tick(true)
	ck.run(cp, 59*time.Minute)
	if cp.Parked() || n != 0 {
		t.Fatal("parked before the cap")
	}
	ck.run(cp, 2*time.Minute)
	ck.run(cp, 30*time.Minute)
	if !cp.Parked() || n != 1 {
		t.Fatalf("parked=%v notified=%d; want parked, once", cp.Parked(), n)
	}
	if v := cp.View(); !v.Parked || v.ParkedSince == nil || v.RemainingSec != 0 {
		t.Fatalf("view %+v", v)
	}
	cp.Act("start")
	if cp.Parked() || cp.View().RemainingSec != 3600 {
		t.Fatalf("a player action must release and restart the clock: %+v", cp.View())
	}
	ck.run(cp, 61*time.Minute)
	if !cp.Parked() || n != 2 {
		t.Fatalf("second park: parked=%v n=%d", cp.Parked(), n)
	}
}

func TestActResetsRunningClockAndPauseDoesNotCount(t *testing.T) {
	ck := &clock{t: time.Unix(1e6, 0)}
	cp := New(60, ck.now, "")
	cp.Tick(true)
	ck.run(cp, 50*time.Minute)
	cp.Act("equip")
	ck.run(cp, 50*time.Minute)
	if cp.Parked() {
		t.Fatal("the clock did not restart on the action")
	}
	for i := 0; i < 240; i++ { // 2 h under the player's own pause
		ck.t = ck.t.Add(30 * time.Second)
		cp.Tick(false)
	}
	if cp.Parked() {
		t.Fatal("paused time counted")
	}
}

func TestAutoStartIsNotAnAction(t *testing.T) {
	// An auto-started quest never calls Act: the clock runs through it.
	ck := &clock{t: time.Unix(1e6, 0)}
	cp := New(60, ck.now, "")
	cp.Tick(true)
	ck.run(cp, 61*time.Minute)
	if !cp.Parked() {
		t.Fatal("without an Act the cap must park")
	}
}

func TestOffAndLabNeverPark(t *testing.T) {
	ck := &clock{t: time.Unix(1e6, 0)}
	cp := New(0, ck.now, "")
	cp.Tick(true)
	ck.run(cp, 10*time.Hour)
	if cp.Parked() || cp.View().Enabled {
		t.Fatal("minutes 0 is off")
	}
	var nilCap *Cap // a lab run wires no cap at all
	if nilCap.Tick(true) || nilCap.Parked() || nilCap.Enabled() {
		t.Fatal("nil cap parks")
	}
	nilCap.Act("x")
}

func TestStepIsBounded(t *testing.T) {
	ck := &clock{t: time.Unix(1e6, 0)}
	cp := New(60, ck.now, "")
	cp.Tick(true)
	ck.t = ck.t.Add(48 * time.Hour) // a suspended laptop
	cp.Tick(true)
	if cp.Parked() {
		t.Fatal("a gap is not play time")
	}
}

func TestPersistsAcrossRestart(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "playcap.json")
	ck := &clock{t: time.Unix(1e6, 0)}
	cp := New(60, ck.now, p)
	cp.Tick(true)
	ck.run(cp, 40*time.Minute)
	cp.Act("x") // writes at once
	ck.run(cp, 20*time.Minute)
	ck.t = ck.t.Add(31 * time.Second)
	cp.Tick(true) // writes (saveEvery)
	re := New(60, func() time.Time { return ck.t.Add(10 * time.Hour) }, p)
	if rem := re.View().RemainingSec; rem < 2300 || rem > 2400 {
		t.Fatalf("remaining after restart = %d s; closed time must not count", rem)
	}
	ck.run(cp, 45*time.Minute)
	if !cp.Parked() {
		t.Fatal("not parked")
	}
	n := 0
	re2 := New(60, ck.now, p)
	re2.SetOnPark(func() { n++ })
	re2.Tick(true)
	if !re2.Parked() || n != 0 {
		t.Fatalf("a restart must keep the park without announcing it again: parked=%v n=%d", re2.Parked(), n)
	}
}

// ADR 0046 item 4: the shipped step table climbs from the base to the 8 h ceiling, with the owner's numbers.
func TestShippedSteps(t *testing.T) {
	steps, err := Steps()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"andariel_normal": 60, "duriel_normal": 90, "mephisto_normal": 120, "diablo_normal": 150, "baal_normal": 180, "baal_nightmare": 360, "baal_hell": 480}
	if len(steps) != len(want) {
		t.Fatalf("%d steps, want %d", len(steps), len(want))
	}
	for _, s := range steps {
		if want[s.ID] != s.Minutes {
			t.Errorf("step %s = %d, want %d", s.ID, s.Minutes, want[s.ID])
		}
	}
}

func TestMinutesForTakesTheHighestHeldStep(t *testing.T) {
	steps := []Step{
		{ID: "a", Feat: Feat{"boss_killed", "andariel", 0}, Minutes: 60},
		{ID: "b", Feat: Feat{"boss_killed", "baal", 0}, Minutes: 180},
		{ID: "c", Feat: Feat{"boss_killed", "baal", 2}, Minutes: 480},
	}
	held := map[string]bool{}
	has := func(f Feat) bool { return held[f.Key()] }
	if m := MinutesFor(30, steps, has); m != 30 {
		t.Errorf("no feat: %d", m)
	}
	held["boss_killed:andariel:0"] = true
	if m := MinutesFor(30, steps, has); m != 60 {
		t.Errorf("andariel: %d", m)
	}
	held["boss_killed:baal:2"] = true // a higher step wins even when the middle one is missing
	if m := MinutesFor(30, steps, has); m != 480 {
		t.Errorf("hell: %d", m)
	}
	if m := MinutesFor(0, steps, has); m != 0 {
		t.Errorf("the cap off stays off: %d", m)
	}
}

// A feat earned in play raises the limit within the clock's own 30 s read; a parked hero stays parked until the player acts.
func TestMinutesFnRaisesTheLimit(t *testing.T) {
	ck := &clock{t: time.Unix(1e6, 0)}
	cp := New(30, ck.now, "")
	m := 30
	cp.SetMinutesFn(func() int { return m })
	ck.run(cp, 20*time.Minute)
	m = 60
	ck.run(cp, 30*time.Minute) // 50 min of play: past 30, under 60
	if cp.Parked() {
		t.Fatal("the raised cap must hold the hero at 50 min")
	}
	if v := cp.View(); v.Minutes != 60 {
		t.Errorf("view %+v", v)
	}
	ck.run(cp, 15*time.Minute)
	if !cp.Parked() {
		t.Fatal("parks at the raised cap")
	}
	m = 90
	ck.run(cp, time.Minute)
	if !cp.Parked() {
		t.Fatal("a raise does not release a parked hero")
	}
	cp.Act("tap")
	if cp.Parked() {
		t.Fatal("the player's action releases")
	}
}
