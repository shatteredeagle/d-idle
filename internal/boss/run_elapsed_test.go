package boss

import (
	"testing"
	"time"
)

func TestSteadyKeepsOneSource(t *testing.T) {
	wall := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	virt := time.Unix(0, 0).Add(4*time.Hour + 9*time.Minute)
	reads := []time.Time{wall, wall.Add(10 * time.Second), virt, virt.Add(20 * time.Second), wall.Add(time.Minute), wall.Add(time.Minute + 5*time.Second)}
	i := 0
	var s Steady
	now := func() time.Time { r := reads[i]; i++; return r }
	var got []time.Time
	for range reads {
		got = append(got, s.Now(now))
	}
	// 10 s, switch (0), 20 s, switch back (0), 5 s
	if d := got[len(got)-1].Sub(got[0]); d != 35*time.Second {
		t.Fatalf("elapsed %v, want 35s across two source switches", d)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Before(got[i-1]) {
			t.Fatalf("clock went back at %d", i)
		}
	}
}

func TestSteadyScaledClockSteps(t *testing.T) {
	base := time.Unix(1000, 0)
	cur := base
	var s Steady
	now := func() time.Time { return cur }
	t0 := s.Now(now)
	for i := 0; i < 20*60; i++ { // 20 virtual minutes in 1 s reads, as a scaled clock shows them
		cur = cur.Add(time.Second)
		s.Now(now)
	}
	if d := s.Now(now).Sub(t0); d != 20*time.Minute {
		t.Fatalf("elapsed %v, want 20m", d)
	}
}
