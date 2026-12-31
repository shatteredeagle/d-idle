package boss

import (
	"context"
	"testing"
)

// feederDuel is a duel whose Stager also feeds the merc.
type feederDuel struct {
	*duel
	fed int
}

func (d *feederDuel) PortalTrip(ctx context.Context) error {
	d.antidotes = 8
	return d.duel.PortalTrip(ctx)
}

func (d *feederDuel) FeedMerc(ctx context.Context, n int) error {
	d.fed += n
	d.logf("feed-merc %d", n)
	return nil
}

// Cards stageonce and mercantidote: the arrival restock visit buys the row's carry count (plus the merc share with a living merc),
// feeds the merc and returns to the one stand point; no visit with a full kit.
// Two builds (Paladin, Sorceress).
func TestRestockVisitAndMercShare(t *testing.T) {
	for _, c := range []struct {
		name      string
		class     string
		melee     bool
		kit       int
		merc      bool
		wantVisit bool
		wantFed   int
	}{
		{"paladin short kit merc", "paladin", true, 2, true, true, 4},
		{"sorceress short kit merc", "sorceress", false, 2, true, true, 4},
		{"paladin short kit no merc", "paladin", true, 2, false, true, 0},
		{"sorceress full kit", "sorceress", false, 12, true, false, 0},
		{"paladin full hero kit merc owed", "paladin", true, 8, true, true, 4},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := &feederDuel{duel: newDuel(250, 1, 12, c.melee)}
			d.class, d.pos, d.antidotes, d.mercAlive = c.class, Pt{181, 342}, c.kit, c.merc
			d.potions = 8 // a full potion kit: this test is about antidotes (the door's potion check: yield_test.go)
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Behaviour: true})
			if err != nil {
				t.Fatalf("%v %v", err, d.log)
			}
			if got := has(res, "restock-visit"); got != c.wantVisit {
				t.Fatalf("restock-visit %v, want %v (%v)", got, c.wantVisit, res.Phases)
			}
			if d.fed != c.wantFed {
				t.Errorf("merc fed %d, want %d: %v", d.fed, c.wantFed, d.log)
			}
			if c.wantVisit && d.trips != 1 {
				t.Errorf("trips %d, want 1: %v", d.trips, d.log)
			}
		})
	}
}

func TestStockFor(t *testing.T) {
	for _, class := range []string{"paladin", "sorceress"} {
		h := Hero{Class: class, Melee: class == "paladin"}
		st, sh, ok := StockFor(NameAndariel, h, true)
		if !ok || st != 12 || sh != 4 {
			t.Errorf("%s with merc: %d %d %v", class, st, sh, ok)
		}
		if st, sh, _ := StockFor(NameAndariel, h, false); st != 8 || sh != 0 {
			t.Errorf("%s no merc: %d %d", class, st, sh)
		}
	}
	if _, _, ok := StockFor("Nobody", Hero{Class: "paladin"}, true); ok {
		t.Error("unknown boss gave a stock")
	}
}

func TestMercShareValidation(t *testing.T) {
	good := Encounter{Boss: "x", Enabled: true, Stage: Stage{At: "arrival"}, PortalBeforePull: true, Retreat: "portal", RetreatPct: 40, MaxTrips: 2, ChickenPct: 10, CarryAntidotes: 4, MercAntidotes: 4, RestockVisit: true}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := good
	bad.CarryAntidotes = 0
	if bad.Validate() == nil {
		t.Error("merc share without a carry count passed")
	}
	bad = good
	bad.MercAntidotes = 9
	if bad.Validate() == nil {
		t.Error("merc share 9 passed")
	}
}

// Card barbdoor: knob boss.barbDoor gives the Barbarian Andariel row the restock visit and a door potion line of 6; at knob 0 both
// rows play as before. Two builds (Barbarian, Sorceress): the Sorceress row has no doorKnobPotions and ignores the knob.
func TestBarbDoorKnob(t *testing.T) {
	for _, c := range []struct {
		name      string
		class     string
		melee     bool
		knob      bool
		potions   int
		wantVisit bool
	}{
		{"barbarian knob 0 short belt", "barbarian", true, false, 3, false},
		{"barbarian knob 1 short belt", "barbarian", true, true, 5, true},
		{"barbarian knob 1 belt at the line", "barbarian", true, true, 6, false},
		{"sorceress knob 1 belt of 3", "sorceress", false, true, 3, false},
		{"sorceress knob 0 belt of 3", "sorceress", false, false, 3, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := &feederDuel{duel: newDuel(250, 1, 12, c.melee)}
			d.class, d.pos, d.antidotes, d.mercAlive = c.class, Pt{181, 342}, 8, false
			d.potions = c.potions
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Behaviour: true, BarbDoor: c.knob})
			if err != nil {
				t.Fatalf("%v %v", err, d.log)
			}
			if got := has(res, "restock-visit"); got != c.wantVisit {
				t.Fatalf("restock-visit %v, want %v (%v)", got, c.wantVisit, res.Phases)
			}
		})
	}
}
