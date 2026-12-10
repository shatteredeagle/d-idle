package boss

import (
	"context"
	"strconv"
	"testing"
)

// Card andystage: the short hold at the stage point before the pull. Two builds (Paladin, Sorceress). The last "clear" before the
// boss is looked for is the hold (radius of the row); it is absent with the knob off, with no row hold, and without the portal.
func TestPullHoldBeforeThePull(t *testing.T) {
	for _, h := range []struct {
		name  string
		class string
		melee bool
		hold  bool
		want  bool
	}{
		{"paladin on", "paladin", true, true, true},
		{"sorceress on", "sorceress", false, true, true},
		{"paladin knob off", "paladin", true, false, false},
		{"sorceress knob off", "sorceress", false, false, false},
	} {
		t.Run(h.name, func(t *testing.T) {
			d := newDuel(250, 20, 12, h.melee)
			d.class, d.pos = h.class, Pt{181, 342}
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Behaviour: true, Rings: true, PullHold: h.hold})
			if err != nil {
				t.Fatalf("%v %v", err, d.log)
			}
			if got := has(res, "pull-hold"); got != h.want {
				t.Fatalf("pull-hold %v, want %v (%v)", got, h.want, res.Phases)
			}
			if h.want {
				e, ok, err := pickEncounter(NameAndariel, Hero{Class: h.class, Melee: h.melee})
				if err != nil || !ok {
					t.Fatalf("row: %v %v", ok, err)
				}
				found := false
				for _, l := range d.log {
					if l == "clear "+strconv.Itoa(e.PullHoldRadius) {
						found = true
					}
				}
				if !found {
					t.Errorf("no clear at the hold radius %d: %v", e.PullHoldRadius, d.log)
				}
			}
		})
	}
}

func TestPullHoldValidation(t *testing.T) {
	good := Encounter{Boss: "x", Enabled: true, Stage: Stage{At: "arrival"}, PortalBeforePull: true, Retreat: "portal", RetreatPct: 40, MaxTrips: 2, ChickenPct: 10, PullHoldMs: 3000, PullHoldRadius: 30}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mod := range map[string]func(e *Encounter){
		"hold without radius": func(e *Encounter) { e.PullHoldRadius = 0 },
		"negative hold":       func(e *Encounter) { e.PullHoldMs = -1 },
	} {
		e := good
		mod(&e)
		if e.Validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
