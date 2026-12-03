package boss

import (
	"context"
	"slices"
	"testing"
)

// Precedence: a row scoped to the hero's class beats a style row beats the unscoped row; a row that names another class
// or style never matches; a scoped row that is disabled switches the tactic off instead of falling through.
func TestPickEncounterPrecedence(t *testing.T) {
	rows := []Encounter{
		{Boss: "B", Enabled: true, RetreatPct: 1},
		{Boss: "B", Style: "caster", Enabled: true, RetreatPct: 2},
		{Boss: "B", Class: "sorceress", Enabled: true, RetreatPct: 3},
		{Boss: "B", Class: "sorceress", Style: "melee", Enabled: true, RetreatPct: 4},
		{Boss: "C", Class: "paladin", Enabled: false},
		{Boss: "C", Enabled: true, RetreatPct: 5},
	}
	if _, err := Encounters(); err != nil { // load first so the override is not overwritten by a later load
		t.Fatal(err)
	}
	save := encAll
	t.Cleanup(func() { encAll = save })
	encAll = rows
	for _, c := range []struct {
		name string
		boss string
		h    Hero
		want int
		ok   bool
	}{
		{"paladin gets the unscoped row", "B", Hero{Class: "paladin", Melee: true}, 1, true},
		{"necromancer gets the style row", "B", Hero{Class: "necromancer"}, 2, true},
		{"sorceress gets the class row", "B", Hero{Class: "sorceress"}, 3, true},
		{"melee sorceress build gets the class+style row", "B", Hero{Class: "sorceress", Melee: true}, 4, true},
		{"unknown boss", "Z", Hero{}, 0, false},
		{"disabled scoped row wins", "C", Hero{Class: "paladin"}, 0, true},
		{"other class falls to the unscoped row", "C", Hero{Class: "sorceress"}, 5, true},
	} {
		e, ok, err := pickEncounter(c.boss, c.h)
		if err != nil || ok != c.ok || e.RetreatPct != c.want {
			t.Errorf("%s: got %d ok=%v err=%v, want %d ok=%v", c.name, e.RetreatPct, ok, err, c.want, c.ok)
		}
	}
}

func TestEncounterScopeValidation(t *testing.T) {
	base := Encounter{Boss: "x", Enabled: true, Stage: Stage{At: "arrival"}, PortalBeforePull: true, Retreat: "portal", RetreatPct: 40, MaxTrips: 2, ChickenPct: 10}
	for name, mod := range map[string]func(e *Encounter){
		"bad style": func(e *Encounter) { e.Style = "tank" },
		"bad kite":  func(e *Encounter) { e.Kite = "short" },
	} {
		e := base
		mod(&e)
		if e.Validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
	for _, e := range []Encounter{{Style: "melee"}, {Style: "caster", Kite: "none"}} {
		e.Boss, e.Enabled, e.Stage, e.PortalBeforePull, e.Retreat, e.RetreatPct, e.MaxTrips, e.ChickenPct =
			base.Boss, true, base.Stage, true, "portal", 40, 2, 10
		if err := e.Validate(); err != nil {
			t.Errorf("%+v: %v", e, err)
		}
	}
}

// The shipped data: the Paladin keeps the unscoped Andariel row (script kite untouched), the Sorceress gets her own row
// that turns the kite off and portals out at 40 percent.
func TestShippedAndarielRowsPaladinAndSorceress(t *testing.T) {
	pal, ok, err := pickEncounter(NameAndariel, Hero{Class: "paladin", Melee: true})
	if err != nil || !ok || pal.Class != "" || pal.Kite != "" || pal.RetreatPct != 45 {
		t.Fatalf("paladin row: %+v ok=%v err=%v", pal, ok, err)
	}
	sor, ok, err := pickEncounter(NameAndariel, Hero{Class: "sorceress"})
	if err != nil || !ok || sor.Class != "sorceress" || sor.Kite != "none" || sor.RetreatPct != 40 || !sor.PortalBeforePull {
		t.Fatalf("sorceress row: %+v ok=%v err=%v", sor, ok, err)
	}
}

// With the script kite left in, a non-melee hero walks to a stand point while the boss is close; the Sorceress row
// suppresses it, the unscoped row (a caster of another class) does not. Boss at 150,130 starts within the kite range.
func TestKiteRowControlsScriptKite(t *testing.T) {
	kites := func(class string) bool {
		d := newDuel(170, 10, 3, false)
		d.class = class
		d.mons[0].Pos = Pt{d.pos.X + 3, d.pos.Y}
		res, err := Run(context.Background(), andariel(), d.fake, d, Opts{})
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		return slices.Contains(res.Phases, "kite")
	}
	if !kites("necromancer") {
		t.Error("unscoped row: the script kite should still run (default unchanged)")
	}
	if kites("sorceress") {
		t.Error("sorceress row: kite none, but the script kited")
	}
}
