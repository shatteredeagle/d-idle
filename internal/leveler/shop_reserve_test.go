package leveler

import (
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
)

func TestReserveBudget(t *testing.T) {
	cases := []struct {
		d            d2.Difficulty
		gold, budget int
		want         int
	}{
		{d2.Normal, 10500, 9000, 500},
		{d2.Normal, 9999, 9000, 0},
		{d2.Normal, 50000, 700, 700},
		{d2.Nightmare, 25000, 99999, 5000},
		{d2.Hell, 30000, 99999, 0},
		{d2.Hell, 45000, 99999, 15000},
	}
	for _, c := range cases {
		got, err := ReserveBudget(c.budget, c.gold, c.d)
		if err != nil || got != c.want {
			t.Errorf("%v gold %d budget %d: %d, %v (want %d)", c.d, c.gold, c.budget, got, err, c.want)
		}
	}
	if _, err := ReserveBudget(100, 99999, d2.Difficulty(7)); !errors.Is(err, ErrNoGearReserve) {
		t.Fatalf("unknown difficulty: %v", err)
	}
}

// A tier-better item is bought when the gold above the reserve covers it, and left alone when it does not, for the
// default Sorceress and for a dual-wield Barbarian.
func TestPlanBuysTierBetterOverReserve(t *testing.T) {
	const sorc, barb = "sorceress_normal30", "barbarian_melee_normal30"
	staffWorn := cand(1, "worn", 5, true, d2.BodyRHand)
	staffBetter := cand(2, "tier up", 30, true, d2.BodyRHand)
	staffBetter.Price = 3000
	axe := codeCand(10, "hax", 10, d2.BodyRHand, d2.BodyLHand)
	shield := codeCand(11, "buc", 8, d2.BodyLHand)
	axe2 := codeCand(12, "hax", 9, d2.BodyRHand, d2.BodyLHand)
	axe2.Price = 3000
	for _, tc := range []struct {
		build string
		eq    map[int]Cand
		stock Cand
	}{
		{sorc, map[int]Cand{d2.BodyRHand: staffWorn}, staffBetter},
		{barb, map[int]Cand{d2.BodyRHand: axe, d2.BodyLHand: shield}, axe2},
	} {
		if tc.build == barb {
			if err := gear.Available(); err != nil {
				t.Logf("barbarian case skipped: %v", err)
				continue
			}
		}
		for _, c := range []struct {
			gold, want int
		}{{13500, 1}, {12999, 0}} {
			b, err := ReserveBudget(1<<30, c.gold, d2.Normal)
			if err != nil {
				t.Fatal(err)
			}
			got := PlanBuysFor(tc.build, 18, tc.eq, nil, []Cand{tc.stock}, b)
			if len(got) != c.want {
				t.Errorf("%s gold %d: bought %v, want %d", tc.build, c.gold, got, c.want)
			}
		}
	}
}
