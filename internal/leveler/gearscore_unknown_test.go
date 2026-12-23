package leveler

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/gear"
)

// rescoreGear rates for the classes the weights know and returns an error naming a class they do not, never scoreOf.
func TestRescoreGearUnknownClass(t *testing.T) {
	if err := gear.Available(); err != nil {
		t.Skip(err)
	}
	e := quietEnv()
	e.Data = &data.DB{Items: []*data.ItemBase{{Kind: data.KindArmor, MinAC: 20, MaxAC: 30}}}
	e.Tune = &env.Tuning{}
	l := &Leveler{e: e}
	cand := func() Cand {
		return Cand{Score: -1, Slots: []int{d2.BodyTorso}, Unit: d2.Unit{Item: &d2.Item{}}}
	}
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		cands := []Cand{cand()}
		if err := l.rescoreGear(&d2.Player{Class: cls, Level: 10}, nil, cands); err != nil {
			t.Fatalf("%s: %v", cls, err)
		}
		if cands[0].Score == -1 {
			t.Errorf("%s: score not replaced", cls)
		}
	}
	cands := []Cand{cand()}
	err := l.rescoreGear(&d2.Player{Class: d2.Class(99), Level: 10}, nil, cands)
	if err == nil || !strings.Contains(err.Error(), "Class(99)") {
		t.Fatalf("unknown class: want an error naming it, got %v", err)
	}
	if cands[0].Score != -1 {
		t.Errorf("unknown class kept a score: %v", cands[0].Score)
	}
}

// The error reaches the gear decision path: gearState (so Equip, the shop and PlayerEquip) returns it for an unknown
// class, and SwapsFor, which has no error path, plans nothing.
func TestGearStateUnknownClass(t *testing.T) {
	if err := gear.Available(); err != nil {
		t.Skip(err)
	}
	e := quietEnv()
	e.Data = &data.DB{Items: []*data.ItemBase{{Kind: data.KindArmor, MinAC: 20, MaxAC: 30}}}
	e.Tune = &env.Tuning{}
	e.Tune.Leveler.GearScore = 1
	l := &Leveler{e: e}
	snap := func(cls d2.Class) *d2.Snapshot {
		u := d2.Unit{ID: 1, Item: &d2.Item{Where: d2.ContEquipment, Body: d2.BodyTorso}}
		return &d2.Snapshot{Player: &d2.Player{Class: cls, Level: 10}, Inventory: &d2.Inventory{Items: []d2.Unit{u}}}
	}
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		if _, _, err := l.gearState(snap(cls)); err != nil {
			t.Errorf("%s: %v", cls, err)
		}
	}
	s := snap(d2.Class(99))
	if _, _, err := l.gearState(s); err == nil || !strings.Contains(err.Error(), "Class(99)") {
		t.Fatalf("gearState: want an error naming the class, got %v", err)
	}
	if _, err := l.swapsFor(s); err == nil {
		t.Error("swapsFor: no error")
	}
	if sws := l.SwapsFor(s); len(sws) != 0 {
		t.Errorf("SwapsFor planned %d swaps for an unknown class", len(sws))
	}
}
