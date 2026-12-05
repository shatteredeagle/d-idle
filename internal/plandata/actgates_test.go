package plandata

import (
	"strings"
	"testing"
)

func TestActGateRowsAboveBossFloor(t *testing.T) {
	arch := map[string]string{"paladin": "melee", "sorceress": "caster", "necromancer": "summoner"}
	for class, a := range arch {
		g, err := ActGateFor(GateAndariel, "normal", a, class)
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		bl, _ := BossLevels(GateAndariel, class)
		if g.Level <= bl.Floor || g.LevelMerc <= bl.FloorMerc || g.LevelMerc > g.Level {
			t.Errorf("%s: auto gate %+v must sit above the boss floor %+v", class, g, bl)
		}
	}
}

func TestActGateTwoBuilds(t *testing.T) {
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	full := ActHero{Level: 15, MercAlive: false, Potions: 6, Torso: true, RetreatOn: true}
	if s := pal.Short(full); len(s) != 0 {
		t.Errorf("paladin at 15 with a kit: %v", s)
	}
	if s := sor.Short(full); len(s) != 1 || s[0].Code != "gate_level" {
		t.Errorf("sorceress at 15 without a merc must be one level short: %v", s)
	}
	bare := full
	bare.Torso, bare.Potions = false, 2
	if s := pal.Short(bare); len(s) != 2 || s[0].Code != "gate_torso" || s[1].Code != "gate_potions" {
		t.Errorf("bare paladin: %v", s)
	}
	unread := full
	unread.Potions = -1
	if s := pal.Short(unread); len(s) != 1 {
		t.Errorf("unread belt must fail closed: %v", s)
	}
	merc := ActHero{Level: 14, MercAlive: true, Potions: 6, Torso: true, RetreatOn: true}
	if s := pal.Short(merc); len(s) != 0 {
		t.Errorf("paladin at 14 with a merc: %v", s)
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

// Paladin 15/14 needs the retreat on; off, the gate falls to the safe number of the arena sweep. The Sorceress row (18 with
// or without a merc since 2026-12-04, owner decision, card sorcfireball) does not read the retreat; the caster archetype
// row (any other caster) carries the same 18.
func TestActGateRetreatAndSorceressLevels(t *testing.T) {
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	oth, _ := ActGateFor(GateAndariel, "normal", "caster", "necromancer")
	kit := ActHero{Potions: 6, Torso: true}
	for _, c := range []struct {
		name  string
		g     ActGate
		lvl   int
		merc  bool
		retr  bool
		ready bool
	}{
		{"paladin 15 retreat on", pal, 15, false, true, true},
		{"paladin 14 merc retreat on", pal, 14, true, true, true},
		{"paladin 15 retreat off", pal, 15, false, false, false},
		{"paladin 20 merc retreat off", pal, 20, true, false, false},
		{"paladin 21 retreat off", pal, 21, false, false, true},
		{"sorceress 17 merc", sor, 17, true, false, false},
		{"sorceress 18 merc", sor, 18, true, false, true},
		{"sorceress 17 no merc", sor, 17, false, true, false},
		{"sorceress 18 no merc retreat off", sor, 18, false, false, true},
		{"other caster 17", oth, 17, false, false, false},
		{"other caster 18 merc", oth, 18, true, false, true},
	} {
		h := kit
		h.Level, h.MercAlive, h.RetreatOn = c.lvl, c.merc, c.retr
		if got := len(c.g.Short(h)) == 0; got != c.ready {
			t.Errorf("%s: ready %v want %v (%v)", c.name, got, c.ready, c.g.Short(h))
		}
	}
	bad := ActGate{Level: 15, LevelMerc: 14, RequiresRetreat: true, NoRetreatLevel: 10, NoRetreatLevelMerc: 10}
	if bad.check("g", "x") == nil {
		t.Error("a retreat row whose no-retreat level is below the retreat level must be rejected")
	}
}

// Card necroandy: the Necromancer has its own PROVISIONAL class row (hypothesis 18, U; the arena card measures it); the
// Sorceress and Paladin rows are unchanged and the row is a class row, not the summoner archetype it used to inherit.
func TestActGateNecromancerProvisional(t *testing.T) {
	nec, err := ActGateFor(GateAndariel, "normal", "summoner", "necromancer")
	if err != nil {
		t.Fatal(err)
	}
	arch, _ := ActGateFor(GateAndariel, "normal", "summoner", "x")
	if !nec.Provisional || nec.Level != 18 || nec.LevelMerc != 18 || nec.RequiresRetreat || arch.Provisional {
		t.Fatalf("necromancer %+v archetype %+v", nec, arch)
	}
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	if pal.Provisional || sor.Provisional || pal.Level != 15 || sor.Level != 18 {
		t.Fatalf("neighbour rows changed: %+v %+v", pal, sor)
	}
}
