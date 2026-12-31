package plandata

import (
	"strings"
	"testing"
)

// Every class row is NONE since 2026-12-21 (owner decision D1, card slgate-none); the game's own floor is enforced elsewhere
// (task.BossGate and the board knob quests.andarielGateLevel), so no row sits above it any more.
func TestActGateRowsAreNoneForAllClasses(t *testing.T) {
	for _, c := range []struct{ arch, class string }{
		{"melee", "paladin"}, {"caster", "sorceress"}, {"melee", "amazon"}, {"melee", "assassin"},
		{"melee", "barbarian"}, {"summoner", "druid"}, {"summoner", "necromancer"},
	} {
		g, err := ActGateFor(GateAndariel, "normal", c.arch, c.class)
		if err != nil {
			t.Fatalf("%s: %v", c.class, err)
		}
		if g.Level != 1 || g.LevelMerc != 1 || g.KitLevel != 18 || g.KitLevelMerc != 18 || g.Potions != 1 || g.Torso || g.Provisional {
			t.Errorf("%s: row %+v is not the none row", c.class, g)
		}
		if c.class != "paladin" && (g.RequiresRetreat || g.MinLife != 0 || g.Antidotes != 0 || g.TwoWeapons) {
			t.Errorf("%s: row %+v carries an old requirement", c.class, g)
		}
	}
}

// A clvl 11 hero (the board floor, quests.andarielGateLevel) with one potion and nothing else reads ready for the five
// classes of card slgate-none, with and without a merc; with an empty belt it is short of the potion only.
func TestActGateClvl11OnePotionReadyFiveClasses(t *testing.T) {
	for _, c := range []struct{ arch, class string }{
		{"melee", "amazon"}, {"melee", "assassin"}, {"melee", "barbarian"}, {"summoner", "druid"}, {"summoner", "necromancer"},
	} {
		g, err := ActGateFor(GateAndariel, "normal", c.arch, c.class)
		if err != nil {
			t.Fatalf("%s: %v", c.class, err)
		}
		g = g.WithLevel(11)
		for _, merc := range []bool{false, true} {
			h := ActHero{Level: 11, MercAlive: merc, Potions: 1, MaxLife: 100}
			if s := g.Short(h); len(s) != 0 {
				t.Errorf("%s clvl 11 merc %v one potion: %v", c.class, merc, s)
			}
			h.Potions = 0
			if s := g.Short(h); len(s) != 1 || s[0].Code != "gate_potions" {
				t.Errorf("%s: only the potion item must hold: %v", c.class, s)
			}
		}
	}
}

func TestActGateTwoBuilds(t *testing.T) {
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	full := ActHero{Level: 18, MercAlive: false, Potions: 6, Torso: true, RetreatOn: true}
	if s := pal.Short(full); len(s) != 0 {
		t.Errorf("paladin at 18 with a kit: %v", s)
	}
	short := full
	short.Level = 1
	if s := sor.Short(short); len(s) != 0 {
		t.Errorf("sorceress at 1 has no level gate (owner decision 2026-12-18): %v", s)
	}
	bare := full
	bare.Torso, bare.Potions = false, 0 // SL alignment (card sleconkit): no torso test, the belt must only not be empty
	if s := pal.Short(bare); len(s) != 1 || s[0].Code != "gate_potions" {
		t.Errorf("bare paladin: %v", s)
	}
	unread := full
	unread.Potions = -1
	if s := pal.Short(unread); len(s) != 1 {
		t.Errorf("unread belt must fail closed: %v", s)
	}
	merc := ActHero{Level: 1, MercAlive: true, Potions: 6, Torso: true, RetreatOn: true}
	if s := pal.Short(merc); len(s) != 0 {
		t.Errorf("paladin at 1 with a merc and the retreat on has no level gate: %v", s)
	}
}

func TestActGateUnknownNamesIt(t *testing.T) {
	for _, c := range []struct{ g, d, a, want string }{
		{"mephisto", "normal", "melee", "mephisto"}, {GateAndariel, "hell", "melee", "hell"}, {GateAndariel, "normal", "tank", "tank"},
	} {
		if _, err := ActGateFor(c.g, c.d, c.a, "x"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

// Paladin 18/18 needs the retreat on; off, the gate falls to the safe number of the arena sweep. The Sorceress row (18 with
// or without a merc since 2026-12-04, owner decision, card sorcfireball) does not read the retreat; the caster archetype
// row (any other caster) carries the same 18.
func TestActGateRetreatAndSorceressLevels(t *testing.T) {
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	oth, _ := ActGateFor(GateAndariel, "normal", "caster", "x") // a class without a row reads the archetype
	kit := ActHero{Potions: 6, Torso: true}
	for _, c := range []struct {
		name  string
		g     ActGate
		lvl   int
		merc  bool
		retr  bool
		ready bool
	}{
		// none for the two recert classes at their default (retreat on); the owner decided only the LEVEL gate, so the
		// Paladin's retreat-off levels (21) stay as they were
		{"paladin 1 retreat on", pal, 1, false, true, true},
		{"paladin 1 merc retreat on", pal, 1, true, true, true},
		{"paladin 20 merc retreat off", pal, 20, true, false, false},
		{"paladin 21 retreat off", pal, 21, false, false, true},
		{"sorceress 1 merc", sor, 1, true, false, true},
		{"sorceress 1 no merc retreat on", sor, 1, false, true, true},
		{"other caster 17", oth, 17, false, false, false},
		{"other caster 18 merc", oth, 18, true, false, true},
	} {
		h := kit
		h.Level, h.MercAlive, h.RetreatOn = c.lvl, c.merc, c.retr
		if got := len(c.g.Short(h)) == 0; got != c.ready {
			t.Errorf("%s: ready %v want %v (%v)", c.name, got, c.ready, c.g.Short(h))
		}
	}
	bad := ActGate{Level: 18, LevelMerc: 18, RequiresRetreat: true, NoRetreatLevel: 10, NoRetreatLevelMerc: 10}
	if bad.check("g", "x") == nil {
		t.Error("a retreat row whose no-retreat level is below the retreat level must be rejected")
	}
}

// Owner decision 2026-12-18 (card slecongate18): the level gate of the Paladin and Sorceress is NONE (SoloLeveling has none).
// "None" is level 1 in this data (check() rejects 0, and plandata/actgates.go is not in the card): no clvl-1 hero is ever short
// of a level, the retreat adds no level back, and WithLevel(0) (knob quests.andarielGateLevel 0) keeps it. The five other
// classes joined them in card slgate-none; the potion item still applies.
func TestActGateAndarielLevelNone(t *testing.T) {
	for _, c := range [][2]string{{"melee", "paladin"}, {"caster", "sorceress"}} {
		g, err := ActGateFor(GateAndariel, "normal", c[0], c[1])
		if err != nil {
			t.Fatalf("%s: %v", c[1], err)
		}
		if g.Level != 1 || g.LevelMerc != 1 || g.KitLevel != 18 || g.KitLevelMerc != 18 {
			t.Errorf("%s: row %+v is not the none row", c[1], g)
		}
		if n, m := g.Levels(true); n != 1 || m != 1 {
			t.Errorf("%s retreat on: levels %d/%d", c[1], n, m)
		}
		// the boss kit is still shopped from the old level (a clvl 1 hero must not buy it): knob 0 reads these
		if n, m := g.KitLevels(); n != 18 || m != 18 {
			t.Errorf("%s: kit levels %d/%d, want 18/18", c[1], n, m)
		}
		for _, merc := range []bool{false, true} {
			h := ActHero{Level: 1, MercAlive: merc, Potions: 1, RetreatOn: true}
			if s := g.Short(h); len(s) != 0 {
				t.Errorf("%s at clvl 1 merc %v: %v", c[1], merc, s)
			}
			h.Potions = 0
			if s := g.Short(h); len(s) != 1 || s[0].Code != "gate_potions" {
				t.Errorf("%s: the potion item must still hold at none: %v", c[1], s)
			}
		}
		if got := g.WithLevel(0); got != g {
			t.Errorf("%s: WithLevel(0) changed the none row", c[1])
		}
	}
	if n, m := (ActGate{Level: 5, LevelMerc: 4}).KitLevels(); n != 5 || m != 4 {
		t.Errorf("a row without kit levels reads its own gate levels: %d/%d", n, m)
	}
	nec, _ := ActGateFor(GateAndariel, "normal", "summoner", "necromancer")
	if s := nec.Short(ActHero{Level: 1, Potions: 1}); len(s) != 0 {
		t.Errorf("necromancer row is none too since card slgate-none: %v", s)
	}
}

// Card necroandy (superseded by slgate-none): the Necromancer keeps its own class row, now none and no longer provisional;
// the archetype rows every other summoner reads are not provisional either.
func TestActGateNecromancerOwnRow(t *testing.T) {
	nec, err := ActGateFor(GateAndariel, "normal", "summoner", "necromancer")
	if err != nil {
		t.Fatal(err)
	}
	arch, _ := ActGateFor(GateAndariel, "normal", "summoner", "x")
	if nec.Provisional || nec.Level != 1 || nec.LevelMerc != 1 || nec.RequiresRetreat || arch.Provisional || arch.Level != 15 {
		t.Fatalf("necromancer %+v archetype %+v", nec, arch)
	}
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	if pal.Provisional || sor.Provisional || pal.Level != 1 || sor.Level != 1 {
		t.Fatalf("neighbour rows changed: %+v %+v", pal, sor)
	}
}

// Card palgatefix (owner decision 2026-12-05): the Paladin class row is 18/18 and needs the retreat; the Sorceress stays 18;
// the melee archetype stays 15/14 for a class without a row (slgate-none gave the Barbarian its own none row).
func TestActGatePaladin18AndMeleeArchetypeUnchanged(t *testing.T) {
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	bar, _ := ActGateFor(GateAndariel, "normal", "melee", "barbarian")
	if pal.Level != 1 || pal.LevelMerc != 1 || !pal.RequiresRetreat || pal.Potions != 1 || pal.Torso || pal.NoRetreatLevel != 21 {
		t.Errorf("paladin %+v", pal)
	}
	if sor.Level != 1 || sor.LevelMerc != 1 {
		t.Errorf("sorceress %+v", sor)
	}
	if bar.Level != 1 || bar.LevelMerc != 1 || bar.RequiresRetreat {
		t.Errorf("barbarian %+v", bar)
	}
	// an archetype class without a row of its own still reads the archetype (a class the table does not name)
	if x, _ := ActGateFor(GateAndariel, "normal", "melee", "x"); x.Provisional || x.Level != 15 || x.LevelMerc != 14 {
		t.Errorf("archetype %+v", x)
	}
}

// Card slgate-none supersedes the 0.1.9 Barbarian card row: the Barbarian has its own class row (not the archetype), which is
// none and carries none of the old provisional requirements.
func TestActGateBarbarianOwnRow(t *testing.T) {
	bar, err := ActGateFor(GateAndariel, "normal", "melee", "barbarian")
	if err != nil {
		t.Fatal(err)
	}
	arch, _ := ActGateFor(GateAndariel, "normal", "melee", "x")
	if bar.Provisional || arch.Provisional || bar == arch {
		t.Errorf("barbarian %+v archetype %+v: want its own unflagged class row", bar, arch)
	}
	if bar.Level != 1 || bar.LevelMerc != 1 || bar.Potions != 1 || bar.Torso || bar.RequiresRetreat {
		t.Errorf("barbarian %+v", bar)
	}
}

func TestActGateWithLevel(t *testing.T) {
	for _, class := range []string{"paladin", "sorceress"} {
		g, err := ActGateFor(GateAndariel, "normal", "caster", class)
		if err != nil {
			t.Fatal(err)
		}
		if got := g.WithLevel(0); got != g {
			t.Fatalf("%s: WithLevel(0) changed the row: %+v", class, got)
		}
		if got := g.WithLevel(11); got.Level != 11 || got.LevelMerc != 11 || got.Potions != g.Potions || got.Torso != g.Torso {
			t.Fatalf("%s: WithLevel(11) = %+v", class, got)
		}
	}
}

// SME review 2026-12-10 (S) asked the Barbarian for life 260, 6 potions, 3 antidotes and two weapons; owner decision D1
// 2026-12-21 (card slgate-none) removed all of it: no class row carries a life floor, antidote count or two-weapon item.
func TestActGateNoOldBarbarianRequirements(t *testing.T) {
	for _, c := range [][2]string{{"melee", "barbarian"}, {"caster", "sorceress"}, {"melee", "amazon"}, {"melee", "assassin"}, {"summoner", "druid"}} {
		g, _ := ActGateFor(GateAndariel, "normal", c[0], c[1])
		if g.MinLife != 0 || g.Antidotes != 0 || g.TwoWeapons {
			t.Errorf("%s row %+v carries the old Barbarian requirements", c[1], g)
		}
	}
	bar, _ := ActGateFor(GateAndariel, "normal", "melee", "barbarian")
	if s := bar.Short(ActHero{Level: 11, Potions: 1, MaxLife: 150}); len(s) != 0 {
		t.Errorf("barbarian clvl 11 with one potion is short: %+v", s)
	}
}

// Card gatekitwait: the wall relief comes from data for both builds, lowers potions and torso only, never the level.
func TestActGateWallRelief(t *testing.T) {
	// the Paladin and Sorceress rows ask 1 potion and no torso since card sleconkit (SL alignment), so the wall has nothing
	// left to relieve there; the Barbarian row keeps 6 potions and a torso and carries the wall test
	// every shipped row now asks 1 potion, so the relief is tested on a row with the difficulty wall and a bigger kit
	d, _ := ActGateFor(GateAndariel, "normal", "melee", "barbarian")
	g := ActGate{Level: 16, LevelMerc: 15, Potions: 6, Torso: true, Wall: d.Wall}
	if g.Wall.Minutes <= 0 {
		t.Fatalf("difficulty wall %+v", g.Wall)
	}
	h := ActHero{Level: 16, Potions: 3, Torso: false, RetreatOn: true}
	if s := g.Short(h); len(s) != 2 {
		t.Errorf("unrelieved: %v", s)
	}
	if s := g.Relieved().Short(h); len(s) != 0 {
		t.Errorf("relieved: %v", s)
	}
	h.Level = 15
	if s := g.Relieved().Short(h); len(s) != 1 || s[0].Code != "gate_level" {
		t.Errorf("relief must not touch the level: %v", s)
	}
	var none ActGate
	none.Potions = 6
	if none.Relieved() != none {
		t.Error("a row without a wall changes")
	}
}

func TestActGateHolds(t *testing.T) {
	g := ActGate{Potions: 1, HoldPotions: 4, Wall: ActWall{Minutes: 10, Potions: 1}}
	for p, want := range map[int]bool{-1: false, 0: true, 3: true, 4: false} {
		if got := g.Holds(ActHero{Potions: p}); got != want {
			t.Errorf("potions %d: holds %v, want %v", p, got, want)
		}
	}
	r := g.Relieved()
	if r.Holds(ActHero{Potions: 1}) || !r.Holds(ActHero{Potions: 0}) {
		t.Errorf("relieved hold line %d", r.HoldPotions)
	}
}
