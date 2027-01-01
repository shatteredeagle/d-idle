package boss

import (
	"context"
	"slices"
	"strings"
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
	if err != nil || !ok || pal.Class != "paladin" || !pal.OnByDefault || pal.Kite != "" || pal.RetreatPct != 45 {
		t.Fatalf("paladin row: %+v ok=%v err=%v", pal, ok, err)
	}
	sor, ok, err := pickEncounter(NameAndariel, Hero{Class: "sorceress"})
	if err != nil || !ok || sor.Class != "sorceress" || sor.Kite != "none" || sor.RetreatPct != 40 || !sor.PortalBeforePull {
		t.Fatalf("sorceress row: %+v ok=%v err=%v", sor, ok, err)
	}
}

// With the script kite left in, a non-melee hero walks to a stand point while the boss is close; the Sorceress and Necromancer rows
// suppress it, the unscoped row (a caster of another class, here the Druid) does not. Boss at 150,130 starts within the kite range.
func TestKiteRowControlsScriptKite(t *testing.T) {
	kites := func(class string) bool {
		d := newDuel(170, 10, 3, false)
		d.class = class
		d.mons[0].Pos = Pt{d.pos.X + 3, d.pos.Y}
		res, err := Run(context.Background(), andariel(), d.fake, d, Opts{RetreatForce: true})
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		return slices.Contains(res.Phases, "kite")
	}
	if !kites("druid") {
		t.Error("unscoped row: the script kite should still run (default unchanged)")
	}
	for _, c := range []string{"sorceress", "necromancer"} {
		if kites(c) {
			t.Errorf("%s row: kite none, but the script kited", c)
		}
	}
}

// Knob boss.retreat 0: only the Paladin row is on (data, onByDefault); the Sorceress and an unscoped hero stay off. Knob 1
// (force) turns every enabled row on.
func TestRetreatOnByDefaultPaladinOnly(t *testing.T) {
	for _, c := range []struct {
		h           Hero
		def, forced bool
	}{
		{Hero{Class: "paladin", Melee: true}, true, true},
		{Hero{Class: "sorceress"}, false, true},
		{Hero{Class: "necromancer"}, false, true},
	} {
		if got := RetreatOn(NameAndariel, c.h, false); got != c.def {
			t.Errorf("%s default: %v want %v", c.h.Class, got, c.def)
		}
		if got := RetreatOn(NameAndariel, c.h, true); got != c.forced {
			t.Errorf("%s forced: %v want %v", c.h.Class, got, c.forced)
		}
	}
	// the runner agrees: with the knob at 0 a paladin portals out, a sorceress does not
	for class, want := range map[string]int{"paladin": 1, "sorceress": 0} {
		d := newDuel(250, 45, 5, class == "paladin")
		d.class = class
		s := andariel()
		s.Kite = nil
		Run(context.Background(), s, d.fake, d, Opts{})
		if got := d.did("open-portal"); got != want {
			t.Errorf("%s: portal opened %d, want %d", class, got, want)
		}
	}
}

// Card necroandy: the Necromancer has its own Andariel row (class scope, no script kite so the hero is not walked away from
// its army, staged retreat off by default until the arena decides); the Sorceress and Paladin keep theirs, an unknown class
// still takes the unscoped row, and the numbers are tagged U and copied from neither neighbour.
func TestShippedAndarielRowNecromancer(t *testing.T) {
	nec, ok, err := pickEncounter(NameAndariel, Hero{Class: "necromancer"})
	if err != nil || !ok || nec.Class != "necromancer" || !nec.Enabled || nec.OnByDefault || nec.Kite != "none" || nec.Retreat != "portal" || !nec.PortalBeforePull {
		t.Fatalf("necromancer row: %+v ok=%v err=%v", nec, ok, err)
	}
	if err := nec.Validate(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(nec.Stage.Note, "U until the arena") {
		t.Errorf("the note must tag the numbers U: %q", nec.Stage.Note)
	}
	pal, _, _ := pickEncounter(NameAndariel, Hero{Class: "paladin", Melee: true})
	sor, _, _ := pickEncounter(NameAndariel, Hero{Class: "sorceress"})
	if pal.Class != "paladin" || !pal.OnByDefault || sor.Class != "sorceress" || sor.Kite != "none" || sor.RetreatPct != 40 {
		t.Fatalf("neighbour rows changed: pal %+v sor %+v", pal, sor)
	}
	if nec.RetreatPct == pal.RetreatPct || nec.RetreatPct == sor.RetreatPct || nec.ChickenPct == pal.ChickenPct || nec.ChickenPct == sor.ChickenPct {
		t.Errorf("necromancer numbers copied from a neighbour: %+v", nec)
	}
	oth, ok, err := pickEncounter(NameAndariel, Hero{Class: "assassin", Melee: true})
	if err != nil || !ok || oth.Class != "" || oth.Kite != "" {
		t.Fatalf("a class without a row must take the unscoped row: %+v", oth)
	}
}

// Card barbarianfull: the Barbarian has its own Andariel row (class scope, staged retreat off by default until the arena
// decides, numbers tagged U); the Paladin row stays on by default and a class without a row still takes the unscoped row.
func TestShippedAndarielRowBarbarian(t *testing.T) {
	bar, ok, err := pickEncounter(NameAndariel, Hero{Class: "barbarian", Melee: true})
	if err != nil || !ok || bar.Class != "barbarian" || !bar.Enabled || bar.OnByDefault || bar.Retreat != "portal" || !bar.PortalBeforePull {
		t.Fatalf("barbarian row: %+v ok=%v err=%v", bar, ok, err)
	}
	if err := bar.Validate(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bar.Stage.Note, "U until its arena") {
		t.Errorf("the note must tag the numbers U: %q", bar.Stage.Note)
	}
	if RetreatOn(NameAndariel, Hero{Class: "barbarian", Melee: true}, false) || !RetreatOn(NameAndariel, Hero{Class: "barbarian", Melee: true}, true) {
		t.Error("barbarian retreat: off by default, on when the knob forces it")
	}
	if pal, _, _ := pickEncounter(NameAndariel, Hero{Class: "paladin", Melee: true}); pal.Class != "paladin" || !pal.OnByDefault {
		t.Errorf("paladin row changed: %+v", pal)
	}
}

// Card necrokit: the Necromancer door check wants 4 potions and the full antidote kit; the Paladin row keeps its own numbers except the door potion line (card paldoor: 1).
func TestNecromancerAndarielKitRow(t *testing.T) {
	nec, _, err := pickEncounter(NameAndariel, Hero{Class: "necromancer"})
	if err != nil || nec.Class != "necromancer" {
		t.Fatalf("necromancer row: %+v err=%v", nec, err)
	}
	if nec.PreAntidotes != 8 || nec.CarryAntidotes != 8 || nec.PullMinPotions != 4 || !nec.RestockVisit {
		t.Errorf("necromancer kit: pre %d carry %d pullMinPotions %d restock %v", nec.PreAntidotes, nec.CarryAntidotes, nec.PullMinPotions, nec.RestockVisit)
	}
	pal, _, err := pickEncounter(NameAndariel, Hero{Class: "paladin", Melee: true})
	if err != nil || pal.Class != "paladin" || pal.PreAntidotes != 8 || pal.CarryAntidotes != 8 || pal.PullMinPotions != 1 {
		t.Errorf("paladin row changed: %+v err=%v", pal, err)
	}
}

// Card paldoorknob: knob boss.pullMinPotions replaces the door potion line of a pullMinPotionsTunable row only; 0 keeps the row.
func TestPullMinPotionsKnobTunableRowOnly(t *testing.T) {
	for _, c := range []struct {
		class  string
		melee  bool
		row    int
		tunned bool
	}{{"paladin", true, 1, true}, {"necromancer", false, 4, true}, {"sorceress", false, 1, true}, {"amazon", false, 1, true}, {"barbarian", true, 0, false}} {
		for _, knob := range []int{0, 6} {
			r := &runner{s: &Script{Name: NameAndariel, Arena: 37}, o: Opts{PullMinPotions: knob, RetreatForce: true}}
			e := r.encounter(Hero{Class: c.class, Melee: c.melee})
			if e == nil || e.Class != c.class {
				t.Fatalf("%s knob %d: row %+v", c.class, knob, e)
			}
			want := c.row
			if c.tunned && knob > 0 {
				want = knob
			}
			if e.PullMinPotions != want || e.PullMinPotionsTunable != c.tunned {
				t.Errorf("%s knob %d: pullMinPotions %d tunable %v, want %d %v", c.class, knob, e.PullMinPotions, e.PullMinPotionsTunable, want, c.tunned)
			}
		}
	}
}

func TestPullMinPotionsTunableNeedsRestockVisit(t *testing.T) {
	e := Encounter{Boss: "x", Enabled: true, Stage: Stage{At: "arrival"}, PortalBeforePull: true, Retreat: "portal", RetreatPct: 40, MaxTrips: 2, ChickenPct: 10, PullMinPotionsTunable: true}
	if e.Validate() == nil {
		t.Error("tunable without restockVisit passed validation")
	}
	e.RestockVisit, e.CarryAntidotes, e.PullMinPotions = true, 8, 17
	if e.Validate() == nil {
		t.Error("pullMinPotions 17 passed validation")
	}
	e.PullMinPotions = 16
	if err := e.Validate(); err != nil {
		t.Errorf("valid tunable row: %v", err)
	}
}

// Card barbdoor: the Barbarian row picks up restockVisit and the door line only with the knob; the shipped row itself is unchanged.
func TestBarbDoorKnobRow(t *testing.T) {
	for _, knob := range []bool{false, true} {
		r := &runner{s: &Script{Name: NameAndariel, Arena: 37}, o: Opts{RetreatForce: true, BarbDoor: knob}}
		bar := r.encounter(Hero{Class: "barbarian", Melee: true})
		if bar == nil || bar.DoorKnobPotions != 6 || bar.RestockVisit != knob || bar.PullMinPotions != map[bool]int{false: 0, true: 6}[knob] {
			t.Errorf("barbarian knob %v: %+v", knob, bar)
		}
		if err := bar.Validate(); err != nil {
			t.Error(err)
		}
		sor := r.encounter(Hero{Class: "sorceress"})
		if sor == nil || sor.DoorKnobPotions != 0 || sor.PullMinPotions != 1 {
			t.Errorf("sorceress knob %v: %+v", knob, sor)
		}
	}
}

// Card doorfinish: the knob sends a belt under N to the restock visit and a belt at N goes on, for two builds (Sorceress, Amazon);
// knob 0 keeps the row line. The Barbarian row has no restockVisit and stays untunable (play at knob 0 would change).
func TestPullMinPotionsKnobMovesTheDoorLine(t *testing.T) {
	for _, class := range []string{"sorceress", "amazon"} {
		for _, c := range []struct{ knob, pots int }{{0, 1}, {0, 2}, {6, 5}, {6, 6}, {6, 10}} {
			d := newDuel(250, 1, 12, false)
			d.class, d.pos, d.antidotes, d.potions = class, Pt{181, 342}, 8, c.pots
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Behaviour: true, PullMinPotions: c.knob})
			if err != nil {
				t.Fatalf("%s %+v: %v %v", class, c, err, d.log)
			}
			line := 1
			if c.knob > 0 {
				line = c.knob
			}
			if want := c.pots < line; has(res, "restock-visit") != want {
				t.Errorf("%s knob %d potions %d: restock-visit %v, want %v", class, c.knob, c.pots, has(res, "restock-visit"), want)
			}
		}
	}
}

// Card retreatline: the knob boss.retreatPct replaces the retreat line of the Sorceress Andariel row only (retreatPctTunable);
// knob 0 keeps the row (40), and the other class rows (Barbarian, Paladin, Amazon, Necromancer) ignore it. Two builds.
func TestRetreatPctKnobRow(t *testing.T) {
	for _, knob := range []int{0, 50} {
		r := &runner{s: &Script{Name: NameAndariel, Arena: 37}, o: Opts{RetreatForce: true, RetreatPct: knob}}
		sor := r.encounter(Hero{Class: "sorceress"})
		want := 40
		if knob > 0 {
			want = knob
		}
		if sor == nil || sor.RetreatPct != want || !sor.RetreatPctTunable {
			t.Fatalf("sorceress knob %d: %+v", knob, sor)
		}
		if err := sor.Validate(); err != nil {
			t.Error(err)
		}
		bar := r.encounter(Hero{Class: "barbarian", Melee: true})
		if bar == nil || bar.RetreatPct != 40 || bar.RetreatPctTunable {
			t.Errorf("barbarian knob %d: the row must not move: %+v", knob, bar)
		}
		pal := r.encounter(Hero{Class: "paladin", Melee: true})
		if pal == nil || pal.RetreatPct != 45 {
			t.Errorf("paladin knob %d: the row must not move: %+v", knob, pal)
		}
	}
}
