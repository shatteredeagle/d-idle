package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

func TestFieldStallTable(t *testing.T) {
	rungs, err := loadFieldStallRungs()
	if err != nil || len(rungs) == 0 {
		t.Fatalf("table: %v %v", rungs, err)
	}
	if _, ok := fieldRungDue(rungs, 0, time.Minute); ok {
		t.Fatal("rung due before its minutes")
	}
	if r, ok := fieldRungDue(rungs, 0, time.Duration(rungs[0].AfterMin)*time.Minute); !ok || r.Name != "town" {
		t.Fatalf("rung %v %v", r, ok)
	}
	if _, ok := fieldRungDue(rungs, len(rungs), time.Hour*10); ok {
		t.Fatal("rung past the table")
	}
}

// A hero in the field that makes no progress walks home once at the rung's minutes; progress starts the window again; the
// rung never runs in town or while the bot is inactive. Two classes.
func TestFieldStallRungs(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		g.w.set(func(w *world) { w.area, w.class = 2, class })
		g.r.poll()
		step := func(d time.Duration, active bool) bool {
			g.clock.Sleep(d)
			g.r.poll()
			return g.r.fieldStall(context.Background(), g.r.latest(), active, control{})
		}
		step(0, true) // arms the window
		if step(5*time.Minute, true) || g.w.count("totown") != 0 {
			t.Fatalf("%v: acted before the rung", class)
		}
		if step(time.Minute, false) || g.w.count("totown") != 0 {
			t.Fatalf("%v: acted while inactive", class)
		}
		step(0, true)
		g.progress()
		if step(8*time.Minute, true) || g.w.count("totown") != 0 {
			t.Fatalf("%v: progress must restart the window", class)
		}
		step(5*time.Minute, true)
		if g.w.count("totown") != 1 {
			t.Fatalf("%v: no walk home at the rung: %s", class, g.w.log())
		}
		g.w.set(func(w *world) { w.area = 2 })
		step(time.Minute, true)
		if g.w.count("totown") != 1 {
			t.Fatalf("%v: a rung ran twice in one window", class)
		}
	}
}
