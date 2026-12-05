package main

import (
	"math"
	"strconv"
	"testing"
)

// Reference values: the review of 2026-12-04 lists 8 of 10 as 44 to 97 percent, 2 of 3 as 9 to 99 and 10 of 10 as at least 69;
// 7 of 8 is 47.3 to 99.7 and 8 of 8 is 63.1 to 100 (exact binomial).
func TestClopperPearson(t *testing.T) {
	for _, c := range []struct {
		k, n   int
		lo, hi float64
	}{
		{8, 10, 0.4439, 0.9748}, {2, 3, 0.0943, 0.9916}, {10, 10, 0.6915, 1}, {7, 8, 0.4735, 0.9968}, {8, 8, 0.6306, 1}, {0, 8, 0, 0.3694},
	} {
		lo, hi := ClopperPearson(c.k, c.n, 0.05)
		if math.Abs(lo-c.lo) > 0.002 || math.Abs(hi-c.hi) > 0.002 {
			t.Errorf("%d of %d: %.4f..%.4f want %.4f..%.4f", c.k, c.n, lo, hi, c.lo, c.hi)
		}
	}
	if lo, hi := ClopperPearson(0, 0, 0.05); lo != 0 || hi != 1 {
		t.Errorf("n=0: %v %v", lo, hi)
	}
}

func cellOf(level, kills, n int) ArenaCell {
	return ArenaCell{Value: strconv.Itoa(level), Kills: kills, N: n}
}

func TestDeriveGate(t *testing.T) {
	g := DeriveGate([]ArenaCell{cellOf(16, 3, 8), cellOf(17, 7, 8), cellOf(18, 6, 8), cellOf(19, 8, 8), cellOf(20, 8, 8)})
	if g.Level != 19 || g.Kills != 8 || !g.Valid {
		t.Errorf("a dip at 18 must move the gate above it: %+v", g)
	}
	g = DeriveGate([]ArenaCell{cellOf(20, 8, 8), cellOf(14, 7, 8), cellOf(16, 7, 8)})
	if g.Level != 14 || g.Lo <= 0.4 || g.Hi < 0.99 {
		t.Errorf("unsorted input, 7 of 8 from the lowest level: %+v", g)
	}
	if g = DeriveGate([]ArenaCell{cellOf(14, 2, 8), cellOf(16, 6, 8)}); g.Level != 0 {
		t.Errorf("nothing passes: %+v", g)
	}
	if g = DeriveGate([]ArenaCell{cellOf(14, 7, 8), cellOf(16, 5, 7)}); g.Valid || g.Reason == "" {
		t.Errorf("a cell short of seeds must make the gate invalid: %+v", g)
	}
}
