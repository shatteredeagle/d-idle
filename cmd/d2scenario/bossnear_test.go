package main

import "testing"

func TestBossSetWaitsForTheBossToBeNear(t *testing.T) {
	b, s := newSet(10, 0)
	x := 40.0
	b.hero = func() (float64, float64, bool) { return x, 11.9, true }
	if b.after([]string{andyWake}, s.do) || len(s.sent) != 0 {
		t.Fatalf("a far boss must not trigger: %v", s.sent)
	}
	x = 12.0
	if !b.after([]string{andyWake}, s.do) {
		t.Fatal("a near boss must trigger")
	}
}
