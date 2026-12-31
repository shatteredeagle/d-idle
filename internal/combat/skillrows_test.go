package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/gear/geartest"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// Skill rows (card palskills). Two classes: the Paladin rows of profiles.json and a synthetic Sorceress profile that
// carries the same row types, so the rules are data and not Paladin code.

func palRows(t *testing.T) *Profile {
	t.Helper()
	return ProfileFor(d2.Paladin, "hammerdin")
}

func sorcRows() *Profile {
	return &Profile{Class: "sorceress", SkillRows: []SkillRow{
		{Name: "Fire Bolt", Only: "undead", NoWalk: true, KeepFromExploders: 6, Source: "U test"},
		{Name: "Frozen Armor", NeedsWorn: "shield", MarginSec: 30, Source: "U test"},
	}}
}

func TestHolyBoltUndeadOnly(t *testing.T) {
	order := []SkillSpec{{ID: 114, Name: "Holy Bolt"}, {ID: 112, Name: "Smite"}, {ID: 0, Name: "Attack"}}
	undead := &Target{Mon: &data.Monster{LUndead: true}}
	demon := &Target{Mon: &data.Monster{}}
	unknown := &Target{}
	pr := palRows(t)
	if got := filterRows(pr, undead, order); len(got) != 3 {
		t.Fatalf("undead target: %v", got)
	}
	got := filterRows(pr, demon, order)
	if len(got) != 2 || got[0].Name != "Smite" || len(order) != 3 || order[0].Name != "Holy Bolt" {
		t.Fatalf("living target: %v (input must stay untouched: %v)", got, order)
	}
	if got := filterRows(pr, unknown, order); len(got) != 3 {
		t.Fatalf("unknown class keeps the skill: %v", got)
	}
	// second class: the same row type on a Sorceress profile
	so := []SkillSpec{{Name: "Fire Bolt"}, {Name: "Ice Bolt"}}
	if got := filterRows(sorcRows(), demon, so); len(got) != 1 || got[0].Name != "Ice Bolt" {
		t.Fatalf("sorceress row: %v", got)
	}
	// a profile without rows (Sorceress shipped data) is untouched
	if got := filterRows(ProfileFor(d2.Sorceress, "blizzard"), demon, so); len(got) != 2 {
		t.Fatalf("shipped sorceress has no rows: %v", got)
	}
}

func TestRowKeepAndNoWalk(t *testing.T) {
	doll := &Target{Explodes: true}
	plain := &Target{}
	pr := palRows(t)
	if got := rowKeepRange(pr, "Blessed Hammer", doll); got != 4 {
		t.Fatalf("hammer vs doll keep %d", got)
	}
	if rowKeepRange(pr, "Blessed Hammer", plain) != 0 || rowKeepRange(pr, "Smite", doll) != 0 {
		t.Fatal("keep applies to the row's skill against exploders only")
	}
	if !rowNoWalk(pr, "Smite") || rowNoWalk(pr, "Blessed Hammer") {
		t.Fatal("Smite is the no-walk row")
	}
	so := sorcRows()
	if rowKeepRange(so, "Fire Bolt", doll) != 6 || !rowNoWalk(so, "Fire Bolt") {
		t.Fatal("sorceress rows")
	}
	if rowNoWalk(nil, "x") || rowKeepRange(nil, "x", doll) != 0 {
		t.Fatal("nil profile")
	}
}

func TestValidateSkillRows(t *testing.T) {
	sk := map[string]skillMeta{"Smite": {}}
	ok := SkillRow{Name: "Smite", NoWalk: true, Source: "U x"}
	if err := validateSkillRows([]Profile{{Class: "paladin", SkillRows: []SkillRow{ok}}}, sk); err != nil {
		t.Fatal(err)
	}
	bad := map[string]SkillRow{
		"unknown skill": {Name: "Nope", Source: "U x"},
		"no source":     {Name: "Smite"},
		"bad only":      {Name: "Smite", Only: "demon", Source: "U x"},
		"bad worn":      {Name: "Smite", NeedsWorn: "ring", Source: "U x"},
		"negative":      {Name: "Smite", MarginSec: -1, Source: "U x"},
	}
	for why, r := range bad {
		if validateSkillRows([]Profile{{Class: "paladin", SkillRows: []SkillRow{r}}}, sk) == nil {
			t.Errorf("%s accepted", why)
		}
	}
	if validateSkillRows([]Profile{{Class: "paladin", SkillRows: []SkillRow{ok, ok}}}, sk) == nil {
		t.Error("duplicate row accepted")
	}
}

func TestBuffMarginRow(t *testing.T) {
	// Frozen Armor (Sorceress) and Holy Shield style timed buffs: a row margin replaces the knob, no row keeps it.
	h := newHarness(t)
	cat := testCatalog()
	cat.Skills[40] = frozenArmorRow(true)
	h.f.SetCatalog(cat)
	p := &d2.Player{ID: 1, Class: d2.Sorceress, Level: 10, Skills: []d2.Skill{{ID: 40, Level: 1}}}
	sp := SkillSpec{ID: 40, Name: "Frozen Armor", Level: 1}
	base, timed := h.f.buffLimitFor(p, sp)
	if !timed {
		t.Fatal("frozen armor has a real duration")
	}
	want, _ := h.f.buffLimitM(sp, 30)
	if want == base && h.f.tune().BuffMarginSec != 30 {
		t.Fatal("test needs a margin that moves the limit")
	}
	if got, _ := h.f.buffLimitM(sp, 5); got <= want {
		t.Fatalf("a smaller margin recasts later: %v vs %v", got, want)
	}
	_ = time.Second
}

func TestWornShieldCheck(t *testing.T) {
	geartest.Need(t)
	h := newHarness(t)
	f := h.f
	f.e.Data = &data.DB{Items: []*data.ItemBase{{Code: "sbw"}, {Code: "buc"}}}
	f.statsFn = func(uint32) (d2.Stats, error) { return d2.Stats{}, nil }
	pr := &Profile{Class: "paladin", SkillRows: []SkillRow{{Name: "Holy Shield", NeedsWorn: "shield", Source: "U test"}}}
	item := func(cls, body int) d2.Unit {
		return d2.Unit{Addr: uint32(body + 1), Class: cls, Item: &d2.Item{Where: d2.ContEquipment, Body: body}}
	}
	snap := func(items ...d2.Unit) *d2.Snapshot {
		return &d2.Snapshot{Player: &d2.Player{Class: d2.Paladin}, Inventory: &d2.Inventory{Items: items}}
	}
	if !f.wornOK(&d2.Snapshot{Player: &d2.Player{}}, pr, "Holy Shield") {
		t.Fatal("unreadable gear must not refuse the cast")
	}
	if f.wornOK(snap(item(0, d2.BodyRHand)), pr, "Holy Shield") {
		t.Fatal("no shield worn: Holy Shield refused")
	}
	if f.wornOK(snap(item(0, d2.BodyRHand), item(0, d2.BodyLHand)), pr, "Holy Shield") {
		t.Fatal("a second weapon is no shield")
	}
	if !f.wornOK(snap(item(0, d2.BodyRHand), item(1, d2.BodyLHand)), pr, "Holy Shield") {
		t.Fatal("buckler worn: Holy Shield allowed")
	}
	if !f.wornOK(snap(item(0, d2.BodyRHand)), pr, "Might") {
		t.Fatal("a skill without a row is never refused")
	}
	// the same row type for another class: a Sorceress profile asking a shield for Frozen Armor
	so := &Profile{Class: "sorceress", SkillRows: []SkillRow{{Name: "Frozen Armor", NeedsWorn: "shield", Source: "U test"}}}
	if f.wornOK(snap(item(0, d2.BodyRHand)), so, "Frozen Armor") || !f.wornOK(snap(item(1, d2.BodyLHand)), so, "Frozen Armor") {
		t.Fatal("sorceress row")
	}
}

// Card kolbotbuffs AC1: the recast margin is row data (seconds or percent of the real duration); no row is today's
// knob. Two classes: the shipped Barbarian shout rows and synthetic Paladin and Sorceress rows.
func TestBuffMarginRowLimits(t *testing.T) {
	h := newHarness(t)
	cat := testCatalog()
	cat.Skills[40] = frozenArmorRow(true) // 120 s at level 1
	h.f.SetCatalog(cat)
	sp := SkillSpec{ID: 40, Name: "Frozen Armor", Level: 1}
	knob, timed := h.f.buffLimitRow(nil, sp)
	if want, _ := h.f.buffLimit(sp); !timed || knob != want || knob != 114*time.Second {
		t.Fatalf("no row must keep the knob (114 s): %v", knob)
	}
	bar, err := LookupProfile(d2.Barbarian, "frenzy")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		row  *SkillRow
		want time.Duration
	}{
		"barbarian shipped marginSec 30": {skillRow(bar, "Shout"), 90 * time.Second},
		"sorceress marginPct 25":         {&SkillRow{Name: "Frozen Armor", MarginPct: 25, Source: "S Kolbot Precast.js:47-50"}, 90 * time.Second},
		"paladin marginPct 50":           {&SkillRow{Name: "Frozen Armor", MarginPct: 50, Source: "U test"}, 60 * time.Second},
		"pct wins over sec":              {&SkillRow{Name: "Frozen Armor", MarginSec: 10, MarginPct: 25, Source: "U test"}, 90 * time.Second},
	}
	for name, c := range cases {
		if c.row == nil {
			t.Fatalf("%s: no row", name)
		}
		if got, ok := h.f.buffLimitRow(c.row, sp); !ok || got != c.want {
			t.Errorf("%s: limit %v ok %v, want %v", name, got, ok, c.want)
		}
	}
	sk := map[string]skillMeta{"Frozen Armor": {}}
	if validateSkillRows([]Profile{{Class: "sorceress", SkillRows: []SkillRow{{Name: "Frozen Armor", MarginPct: 95, Source: "U x"}}}}, sk) == nil {
		t.Error("marginPct 95 accepted")
	}
}
