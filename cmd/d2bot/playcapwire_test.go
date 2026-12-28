package main

import (
	"testing"
	"time"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/playcap"
	"d2lod-bot/internal/questboard"
)

func generic() string { return questboard.ParkHintGeneric }

func TestPlayCapNeedStates(t *testing.T) {
	now := time.Unix(1e6, 0)
	c := playcap.New(60, func() time.Time { return now }, "")
	if _, ok := playCapNeed(c, generic); ok {
		t.Fatal("a fresh clock has nothing to say")
	}
	c.Tick(true)
	for i := 0; i < 100; i++ { // 50 min
		now = now.Add(30 * time.Second)
		c.Tick(true)
	}
	n, ok := playCapNeed(c, generic)
	if !ok || n.Sev != "info" || n.ID != "playcap:soon" {
		t.Fatalf("10 minutes before the cap an info row: %+v %v", n, ok)
	}
	for i := 0; i < 40; i++ {
		now = now.Add(30 * time.Second)
		c.Tick(true)
	}
	n, ok = playCapNeed(c, generic)
	if !ok || n.Sev != "warn" || n.ID != "playcap:parked" || n.Text != "Parked: waiting for you" || len(n.Actions) != 1 {
		t.Fatalf("parked: want a warn row the launcher notifies once for: %+v %v", n, ok)
	}
	c.Act("start")
	if n, ok := playCapNeed(c, generic); ok {
		t.Fatalf("a Start tap must clear the row: %+v", n)
	}
	if _, ok := playCapNeed(playcap.New(0, time.Now, ""), generic); ok {
		t.Fatal("cap off: no row")
	}
}

func TestPlayCapNilForMeasuredRun(t *testing.T) {
	t.Setenv("D2BOT_RUN", "soak1")
	if c := newPlayCap(nil, "", time.Now, nil, nil); c != nil {
		t.Fatal("a measured run must have no cap")
	}
	if capDesk(nil) != nil {
		t.Fatal("no cap, no desk")
	}
}

// The shipped steps against a real gate and ledger (ADR 0046 item 4): the base without a feat, Andariel on Normal 60, and the
// account's step for another hero once three heroes have it.
func TestPlaycapMinutesFollowsTheLedger(t *testing.T) {
	steps, err := playcap.Steps()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	g := gateAt(t, dir, "Anna", nil)
	if m := playcapMinutes(30, steps, g); m != 30 {
		t.Fatalf("no feat: %d", m)
	}
	and := automation.Feat{Kind: "boss_killed", Boss: "andariel", Difficulty: 0}
	g.Ledger.Record("Anna", and, false, time.Now())
	if m := playcapMinutes(30, steps, g); m != 60 {
		t.Fatalf("andariel: %d", m)
	}
	other := gateAt(t, dir, "Bea", nil)
	if m := playcapMinutes(30, steps, other); m != 30 {
		t.Fatalf("one hero's feat is not another's: %d", m)
	}
	g.Ledger.Record("H2", and, false, time.Now())
	g.Ledger.Record("H3", and, false, time.Now())
	if m := playcapMinutes(30, steps, other); m != 60 {
		t.Fatalf("three heroes raise it for the account: %d", m)
	}
	if m := playcapMinutes(0, steps, g); m != 0 || playcapMinutes(30, steps, nil) != 30 {
		t.Fatal("off stays off, no gate means the base")
	}
}
