package survival

import (
	"testing"
	"time"

	envpkg "d2lod-bot/internal/env"
	"d2lod-bot/internal/merc"
)

// Card sleconrevive: the SoloLeveling rule is the default: a dead merc is revived at every town visit when the purse
// covers the quote plus the small reserve. Production revive policy is merc.ShouldRevive (the survival Revive
// value model is a shadow log only); the knob defaults in envpkg.DefaultMercTuning carry the rule.

// previousMerc restores the values before the card (docs/knobs.md of 2026-12-17).
func previousMerc() merc.Knobs {
	t := envpkg.DefaultMercTuning()
	t.ReviveMaxPerHour, t.StopDeathsPerHour, t.StopGoldMult = 2, 3, 5
	return merc.KnobsFrom(t)
}

func reviveCtx(class string, k merc.Knobs, gold, revives, deaths int) merc.Ctx {
	k.ReviveKitPct = 0 // these tests pin the cap and the stop bar; the kit floor (card revivecap) has its own tests in internal/merc
	return merc.Ctx{Gold: gold, Level: 14, PlayerClass: class, Knobs: k, RevivesLastHour: revives, DeathsLastHour: deaths}
}

func TestSLReviveEveryVisitWhenAffordable(t *testing.T) {
	dead := merc.MercState{Known: true, Owned: true, Level: 10}
	price := merc.ReviveCost(10)
	for _, class := range []string{"Sorceress", "Paladin"} {
		k := merc.DefaultKnobs()
		for visit := 0; visit < 10; visit++ { // ten deaths and revives in one hour: no cap, no stop state
			c := reviveCtx(class, k, price+k.ReviveReserveHigh, visit, visit)
			if d, _ := merc.ShouldRevive(dead, c, 0); !d.Do {
				t.Fatalf("%s visit %d: not revived (%s)", class, visit, d.Reason)
			}
		}
		if d, _ := merc.ShouldRevive(dead, reviveCtx(class, k, price-1, 0, 0), 0); d.Do {
			t.Errorf("%s: revived without the gold", class)
		}
		// With a dialog quote the quote decides, not the formula.
		if d, _ := merc.ShouldRevive(dead, reviveCtx(class, k, 5000+k.ReviveReserveHigh, 7, 9), 5000); !d.Do {
			t.Errorf("%s: dialog quote affordable but refused (%s)", class, d.Reason)
		}
		if d, _ := merc.ShouldRevive(dead, reviveCtx(class, k, 5000, 0, 0), 5000); d.Do {
			t.Errorf("%s: quote plus reserve not covered but revived", class)
		}
	}
}

func TestPreviousReviveKnobsRestoreTheOldRule(t *testing.T) {
	dead := merc.MercState{Known: true, Owned: true, Level: 10}
	price := merc.ReviveCost(10)
	for _, class := range []string{"Sorceress", "Paladin"} {
		k := previousMerc()
		if d, _ := merc.ShouldRevive(dead, reviveCtx(class, k, price*10, 2, 0), 0); d.Do || d.Reason != merc.ReasonCap {
			t.Errorf("%s: cap 2/h not enforced: %+v", class, d)
		}
		if d, _ := merc.ShouldRevive(dead, reviveCtx(class, k, price*2, 0, 4), 0); d.Do || d.Reason != merc.ReasonStopped {
			t.Errorf("%s: stop state not enforced: %+v", class, d)
		}
		if d, _ := merc.ShouldRevive(dead, reviveCtx(class, k, price*5+k.ReviveReserveHigh, 0, 4), 0); !d.Do {
			t.Errorf("%s: stop bar 5x met but refused", class)
		}
	}
}

// Card mercrevprio: the revive keeps the kit floor, and a merc that keeps dying right after a revive backs off.
func TestReviveKeepsKitFloorAndBacksOff(t *testing.T) {
	dead := merc.MercState{Known: true, Owned: true, Level: 10}
	price := merc.ReviveCost(10)
	for _, class := range []string{"Sorceress", "Paladin"} {
		k := merc.DefaultKnobs()
		c := reviveCtx(class, k, price+k.ReviveReserveHigh, 0, 0)
		c.Kit = 500 // portal scroll plus potions
		c.Knobs.ReviveKitPct = k.ReviveKitPct
		floor := c.KitFloor()
		if floor != 500*k.KitReservePct/100*k.ReviveKitPct/100 || floor <= k.ReviveReserveHigh {
			t.Fatalf("%s: floor %d", class, floor)
		}
		if d, _ := merc.ShouldRevive(dead, c, 0); d.Do {
			t.Errorf("%s: revived into the kit floor", class)
		}
		c.Gold = price + floor
		if d, _ := merc.ShouldRevive(dead, c, 0); !d.Do {
			t.Errorf("%s: refused with the floor covered", class)
		}
		c.BackoffLeft = time.Minute
		if d, _ := merc.ShouldRevive(dead, c, 0); d.Do || d.Reason != merc.ReasonBackoff {
			t.Errorf("%s: back-off not honoured: %+v", class, d)
		}
	}
}
