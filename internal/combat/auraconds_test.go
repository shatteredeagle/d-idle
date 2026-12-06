package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// Aura conditions of card palskills: Redemption by mana and corpse count, a travel aura between fights, Cleansing
// while poisoned. The zealer build carries the rows; the ladder code is class free, so a second class runs the same
// predicates through the delivery slot round trip.

func zealerHero(t *testing.T) (*harness, *d2.Player) {
	t.Helper()
	h := newHarness(t)
	cat := palCatalog()
	for id, name := range map[int]string{120: "Redemption", 121: "Vigor", 122: "Cleansing", 123: "Fanaticism", 124: "Prayer"} {
		sp := *cat.Skills[98]
		sp.ID, sp.Key, sp.Name = id, name, name
		cat.Skills[id] = &sp
	}
	h.f.SetCatalog(cat)
	h.f.Build = "zealer"
	p := palPlayer()
	p.Level = 14
	for _, id := range []int{120, 121, 122, 123, 124} {
		p.Skills = append(p.Skills, d2.Skill{ID: id, Level: 1})
	}
	h.f.SetHotkeys(map[int]string{102: "f2", 98: "f1", 120: "f3", 121: "f4", 122: "f5", 123: "f6", 124: "f7"})
	return h, p
}

func TestRedemptionManaAndCorpses(t *testing.T) {
	h, p := zealerHero(t)
	pr := h.f.profileFor(p)
	p.MaxLife, p.MaxMana = 100, 100
	cases := []struct {
		name         string
		life, mana   int
		corpses      int
		resting      bool
		wantRedeemed bool
	}{
		{"life low, bodies", 40, 100, 3, true, true},
		{"mana low, bodies", 100, 40, 3, true, true},
		{"mana low, two bodies", 100, 40, 2, true, false},
		{"healthy", 100, 100, 5, true, false},
		{"not resting", 40, 40, 5, false, false},
	}
	for _, c := range cases {
		p.Life, p.Mana = c.life, c.mana
		h.f.auraCorpses = c.corpses
		sp, ok := h.f.wantAura(p, pr, nil, c.resting)
		got := ok && sp.Name == "Redemption"
		if got != c.wantRedeemed {
			t.Errorf("%s: want Redemption %v, got %q ok=%v", c.name, c.wantRedeemed, sp.Name, ok)
		}
	}
}

func TestTravelAuraBetweenFights(t *testing.T) {
	h, p := zealerHero(t)
	pr := h.f.profileFor(p)
	p.Life, p.MaxLife, p.Mana, p.MaxMana = 100, 100, 100, 100
	now := h.f.now()
	h.f.auraFightAt = now
	if sp, ok := h.f.wantAura(p, pr, nil, false); !ok || sp.Name == "Vigor" {
		t.Fatalf("right after a fight the fighting aura stays: %q", sp.Name)
	}
	h.s.Sleep(auraHold + time.Second)
	if sp, ok := h.f.wantAura(p, pr, nil, false); !ok || sp.Name != "Vigor" {
		t.Fatalf("walking between fights wants Vigor, got %q", sp.Name)
	}
	if sp, _ := h.f.wantAura(p, pr, &Target{}, false); sp.Name == "Vigor" {
		t.Fatal("a target in view: the fighting aura")
	}
	if sp, _ := h.f.wantAura(p, pr, nil, true); sp.Name == "Vigor" {
		t.Fatal("resting is not travelling")
	}
}

func TestCleansingWhilePoisoned(t *testing.T) {
	h, p := zealerHero(t)
	pr := h.f.profileFor(p)
	p.Life, p.MaxLife, p.Mana, p.MaxMana = 100, 100, 100, 100
	h.f.auraFightAt = h.f.now()
	p.States = d2.StateSet{}
	if sp, _ := h.f.wantAura(p, pr, nil, false); sp.Name == "Cleansing" {
		t.Fatal("not poisoned")
	}
	p.States[d2.StatePoison/32] |= 1 << (d2.StatePoison % 32)
	if sp, _ := h.f.wantAura(p, pr, nil, false); sp.Name != "Cleansing" {
		t.Fatalf("poisoned and no target: Cleansing, got %q", sp.Name)
	}
	if sp, _ := h.f.wantAura(p, pr, &Target{}, false); sp.Name == "Cleansing" {
		t.Fatal("in a fight the fighting aura wins")
	}
}

// The new conditions survive the profile to rotation to ladder round trip for any class (a Barbarian ladder here).
func TestAuraConditionsRoundTrip(t *testing.T) {
	in := []AuraPref{
		{Name: "Battle Orders", RestLifePct: 50, RestManaPct: 40, MinCorpses: 2},
		{Name: "Shout", Travel: true},
		{Name: "Iron Skin", WhenPoisoned: true},
	}
	p := Profile{Class: "barbarian", Aura: in}
	out := auraPrefs(p.Rotation(30, func(string) bool { return true }))
	if len(out) != len(in) {
		t.Fatalf("round trip lost rows: %+v", out)
	}
	for i := range in {
		if out[i] != in[i] {
			t.Errorf("row %d: %+v became %+v", i, in[i], out[i])
		}
	}
	_ = data.Skill{}
}

func TestNeedsCorpsesOnlyForRows(t *testing.T) {
	p := Profile{Class: "paladin", Aura: []AuraPref{{Name: "Redemption", RestLifePct: 50, MinCorpses: 3}}}
	if !needsCorpses(p.Rotation(30, func(string) bool { return true })) {
		t.Fatal("a MinCorpses row needs the corpse count")
	}
	q := Profile{Class: "paladin", Aura: []AuraPref{{Name: "Might"}}}
	if needsCorpses(q.Rotation(30, func(string) bool { return true })) {
		t.Fatal("no row, no count")
	}
}
