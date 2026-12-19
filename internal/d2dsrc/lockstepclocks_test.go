package d2dsrc

import (
	"context"
	"testing"
	"time"
)

// Options.Now is the clock of the preset cache age: a frozen virtual clock keeps the cache however much wall time passes
// (lockstep), and advancing it past presetMaxAge refetches.
func TestPresetAgeFollowsInjectedClock(t *testing.T) {
	r := lateReplies(t)
	r["debug presets"] = "7\t580\t33.0\t12.0\t0\tChest\nok\n"
	sc, c := startScript(t, r)
	virtual := time.Unix(5000, 0)
	src := New(c, Options{Logf: quiet, Now: func() time.Time { return virtual }})
	count := func() int {
		n := 0
		sc.mu.Lock()
		defer sc.mu.Unlock()
		for _, l := range sc.seen {
			if l == "debug presets" {
				n++
			}
		}
		return n
	}
	read := func() {
		if _, err := src.Read(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	read()
	time.Sleep(20 * time.Millisecond) // wall time passes, virtual does not
	read()
	if n := count(); n != 1 {
		t.Fatalf("presets read %d times with a frozen clock, want 1", n)
	}
	virtual = virtual.Add(presetMaxAge + time.Millisecond)
	read()
	if n := count(); n != 2 {
		t.Fatalf("presets read %d times after the clock passed the age, want 2", n)
	}
	if New(c, Options{}).now == nil {
		t.Fatal("default clock missing")
	}
}
