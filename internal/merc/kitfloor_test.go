package merc

import "testing"

// Card mercrevprio: the revive keeps the kit floor; the floor is data (merc.reviveKitPct), not a literal.
func TestReviveKitFloor(t *testing.T) {
	dead := MercState{Known: true, Owned: true, Level: 10}
	for _, class := range []string{"Sorceress", "Paladin", "Barbarian"} {
		c := ctx()
		c.PlayerClass, c.Level, c.Kit = class, 14, KitRefill(100, 30, 4, 3)
		c.Knobs = DefaultKnobs()
		floor := c.KitFloor()
		if floor != c.Kit*c.Knobs.KitReservePct/100 {
			t.Fatalf("%s: floor %d for kit %d", class, floor, c.Kit)
		}
		if got := ReviveNeed(c, 750); got != 750+floor {
			t.Errorf("%s: need %d, want %d", class, got, 750+floor)
		}
		if d, _ := ShouldRevive(dead, withGold(c, 750+floor-1), 0); d.Do {
			t.Errorf("%s: revived into the kit floor", class)
		}
		if d, _ := ShouldRevive(dead, withGold(c, 750+floor), 0); !d.Do {
			t.Errorf("%s: refused with the floor covered", class)
		}
		c.Knobs.ReviveKitPct = 0
		if got := ReviveNeed(c, 750); got != 750+c.Knobs.ReviveReserveHigh {
			t.Errorf("%s: knob 0 need %d", class, got)
		}
	}
}

func TestReviveBackoff(t *testing.T) {
	dead := MercState{Known: true, Owned: true, Level: 10}
	for _, class := range []string{"Sorceress", "Paladin"} {
		c := withGold(ctx(), 5000)
		c.PlayerClass = class
		c.BackoffLeft = 1
		if d, _ := ShouldRevive(dead, c, 0); d.Do || d.Reason != ReasonBackoff {
			t.Errorf("%s: %+v", class, d)
		}
		c.BackoffLeft = 0
		if d, _ := ShouldRevive(dead, c, 0); !d.Do {
			t.Errorf("%s: no revive after the back-off", class)
		}
	}
}

// Card revivecap: a full kit now (KitFull) and an unknown Kit both keep the FULL kit floor, for two classes.
func TestReviveKeepsFullKitFloor(t *testing.T) {
	dead := MercState{Known: true, Owned: true, Level: 10}
	for _, class := range []string{"Barbarian", "Sorceress"} {
		c := ctx()
		c.PlayerClass, c.Level, c.Kit = class, 14, KitRefill(100, 30, 4, 3)
		c.Knobs = DefaultKnobs()
		want := c.Kit * c.Knobs.KitReservePct / 100 * c.Knobs.ReviveKitPct / 100
		c.KitFull = true
		if got := c.KitFloor(); got != want {
			t.Errorf("%s: full kit floor %d, want %d", class, got, want)
		}
		if d, _ := ShouldRevive(dead, withGold(c, 750+want-1), 0); d.Do {
			t.Errorf("%s: revived into the full kit floor", class)
		}
		c.Kit, c.KitFull = 0, false
		if got := c.KitFloor(); got <= 0 {
			t.Errorf("%s: unknown kit gives floor %d", class, got)
		}
	}
}
