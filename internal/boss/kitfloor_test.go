package boss

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Card bossstagekit: the row's healing potion floor sends the hero back through the staging portal even on the rows that
// have no percent retreat (Sorceress, Necromancer), and does nothing at or above the floor. Two builds plus a melee row.
func TestKitFloorRetreat(t *testing.T) {
	for _, c := range []struct {
		class string
		melee bool
		floor int
	}{{"paladin", true, 1}, {"sorceress", false, 2}} {
		got, err := KitFloorFor(NameAndariel, Hero{Class: c.class, Melee: c.melee})
		if err != nil || got != c.floor {
			t.Fatalf("%s: floor %d err %v, want %d", c.class, got, err, c.floor)
		}
		for _, pots := range []int{c.floor - 1, c.floor, c.floor + 3} {
			d := newDuel(200, 1, 1, c.melee)
			d.class = c.class
			e, _, _ := pickEncounter(NameAndariel, Hero{Class: c.class, Melee: c.melee})
			r := &runner{s: andariel(), w: d.fake, a: d, o: Opts{Behaviour: true}.withDefaults(), enc: &e, portal: true}
			r.st.cd = map[string]time.Time{}
			acted, err := r.stageRetreat(context.Background(), View{Life: 190, Max: 200, Potions: pots})
			if want := pots < c.floor; acted != want || err != nil || (r.trips == 1) != want {
				t.Errorf("%s potions %d: acted %v err %v trips %d, want acted %v", c.class, pots, acted, err, r.trips, want)
			}
		}
	}
}

// No trip is left: the floor does not loop, the script's own lines are the last resort.
func TestKitFloorNeedsATrip(t *testing.T) {
	d := newDuel(200, 1, 1, false)
	d.class = "sorceress"
	e, _, _ := pickEncounter(NameAndariel, Hero{Class: "sorceress"})
	r := &runner{s: andariel(), w: d.fake, a: d, o: Opts{Behaviour: true}.withDefaults(), enc: &e, portal: true, trips: e.MaxTrips}
	r.st.cd = map[string]time.Time{}
	if acted, _ := r.stageRetreat(context.Background(), View{Life: 190, Max: 200, Potions: 0}); acted {
		t.Error("retreated with no trip left")
	}
}

func TestKitFloorUnknownEncounter(t *testing.T) {
	if _, err := KitFloorFor("Nobody", Hero{Class: "sorceress"}); err == nil || !strings.Contains(err.Error(), "Nobody") {
		t.Errorf("unknown boss: err %v, want one naming it", err)
	}
	if _, err := KitFloorFor("Duriel", Hero{Class: "sorceress"}); err == nil {
		t.Error("disabled stub row returned a floor")
	}
}

func TestKitFloorValidation(t *testing.T) {
	e := Encounter{Boss: "x", Enabled: true, Stage: Stage{At: "arrival"}, PortalBeforePull: true, Retreat: "portal", RetreatPct: 40, MaxTrips: 2, ChickenPct: 10, KitMinPotions: 2}
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
	e.MaxTrips = 0
	if e.Validate() == nil {
		t.Error("floor without a trip accepted")
	}
}
