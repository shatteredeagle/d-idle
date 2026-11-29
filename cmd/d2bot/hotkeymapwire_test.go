package main

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"d2lod-bot/internal/agency"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/hotkeymap"
)

type tableBinder struct {
	table [hotkeymap.Slots]int
	drop  int // slot index whose write is lost; -1 none
	binds int
}

func newTable(drop int) *tableBinder {
	t := &tableBinder{drop: drop}
	for i := range t.table {
		t.table[i] = hotkeymap.Unbound
	}
	return t
}
func (t *tableBinder) Writable() int { return popupSlots }
func (t *tableBinder) Bind(_ context.Context, slot, id int) error {
	if id == 0 { // what the game route does: the weapon swing has no skill row to bind (the pal2 WARN)
		return errors.New(`combat: skill "Attack" not known`)
	}
	t.binds++
	if slot != t.drop {
		t.table[slot] = id
	}
	return nil
}
func (t *tableBinder) Read(context.Context) ([hotkeymap.Slots]int, error) { return t.table, nil }

func twoClasses() []struct {
	name string
	plan agency.Plan
	ids  map[string]int
} {
	c := func(n string) *agency.Choice { return &agency.Choice{Skill: n} }
	return []struct {
		name string
		plan agency.Plan
		ids  map[string]int
	}{
		{"Paladin", agency.Plan{Main: c("Zeal"), Attack: c("Zeal"), Aura: c("Might"), Buffs: []agency.Choice{{Skill: "Holy Shield"}}},
			map[string]int{"Zeal": 101, "Might": 98, "Holy Shield": 117, townPortalSkill: 220}},
		{"Sorceress", agency.Plan{Main: c("Fire Ball"), Attack: c("Fire Ball"), Secondary: c("Blizzard"), Movement: []agency.Choice{{Skill: "Teleport"}}},
			map[string]int{"Fire Ball": 47, "Blizzard": 59, "Teleport": 54}}, // no town portal row: left out, not an error
	}
}

func TestApplyHotkeyMapWritesAndReadsBack(t *testing.T) {
	for _, c := range twoClasses() {
		tb := newTable(-1)
		ok := applyHotkeyMap(context.Background(), func() (agency.Plan, error) { return c.plan, nil },
			func(n string) (int, bool) { id, ok := c.ids[n]; return id, ok }, townPortalSkill, tb, slog.New(slog.DiscardHandler))
		if !ok || tb.table[0] != c.ids[c.plan.Main.Skill] || tb.binds == 0 {
			t.Fatalf("%s: ok %v slot0 %d binds %d", c.name, ok, tb.table[0], tb.binds)
		}
	}
}

// Must fail on both classes: a write the game ignores is reported (false) because the read-back differs.
func TestApplyHotkeyMapMustFailOnLostWrite(t *testing.T) {
	for _, c := range twoClasses() {
		tb := newTable(0)
		ok := applyHotkeyMap(context.Background(), func() (agency.Plan, error) { return c.plan, nil },
			func(n string) (int, bool) { id, ok := c.ids[n]; return id, ok }, townPortalSkill, tb, slog.New(slog.DiscardHandler))
		if ok {
			t.Fatalf("%s: a lost write was reported as applied", c.name)
		}
	}
	if applyHotkeyMap(context.Background(), func() (agency.Plan, error) { return agency.Plan{}, errors.New("no plan") },
		func(string) (int, bool) { return 0, false }, "", newTable(-1), slog.New(slog.DiscardHandler)) {
		t.Fatal("a missing plan was reported as applied")
	}
}

type stateStub struct{ line string }

func (s stateStub) Do(context.Context, string) (*d2dctl.Reply, error) {
	return &d2dctl.Reply{Cmd: "state", Lines: []string{s.line}}, nil
}

func TestPopupBinderReadsTheStateLine(t *testing.T) {
	b := popupBinder{state: stateStub{"screen=ingame hotkeys=101,65535,65535,65535,65535,65535,65535,65535,65535,65535,65535,65535,65535,65535,65535,65535 x=1"}}
	got, err := b.Read(context.Background())
	if err != nil || got[0] != 101 || got[1] != hotkeymap.Unbound {
		t.Fatalf("%v %v", got, err)
	}
	var keys []string
	b.bind = func(_ context.Context, id int, key string) error { keys = append(keys, key); return nil }
	b.Bind(context.Background(), 0, 7)
	b.Bind(context.Background(), 7, 8)
	if len(keys) != 2 || keys[0] != "f1" || keys[1] != "f8" {
		t.Fatalf("keys %v", keys)
	}
}

// The weapon swing is the main attack of a fresh hero: it has no hotkey slot, every other slot is written from 0 on
// and reads back, on two builds (the pal2 sandbox failure was a bind of slot 0 for Attack).
func TestApplyHotkeyMapBasicAttackMain(t *testing.T) {
	c := func(n string) *agency.Choice { return &agency.Choice{Skill: n} }
	cases := []struct {
		name string
		plan agency.Plan
		ids  map[string]int
		want []int
	}{
		{"Paladin", agency.Plan{Main: c("Attack"), Attack: c("Attack"), Aura: c("Might"), Buffs: []agency.Choice{{Skill: "Holy Shield"}}},
			map[string]int{"Attack": 0, "Might": 98, "Holy Shield": 117, townPortalSkill: 220}, []int{117, 98, 220}},
		{"Sorceress", agency.Plan{Main: c("Attack"), Attack: c("Attack"), Secondary: c("Fire Bolt"), Movement: []agency.Choice{{Skill: "Teleport"}}},
			map[string]int{"Attack": 0, "Fire Bolt": 36, "Teleport": 54}, []int{36, 54}},
	}
	for _, k := range cases {
		tb := newTable(-1)
		ok := applyHotkeyMap(context.Background(), func() (agency.Plan, error) { return k.plan, nil },
			func(n string) (int, bool) { id, ok := k.ids[n]; return id, ok }, townPortalSkill, tb, slog.New(slog.DiscardHandler))
		if !ok {
			t.Fatalf("%s: map not applied", k.name)
		}
		for i, id := range k.want {
			if tb.table[i] != id {
				t.Fatalf("%s: slot %d reads %d, want %d (table %v)", k.name, i, tb.table[i], id, tb.table)
			}
		}
		if tb.table[len(k.want)] != hotkeymap.Unbound {
			t.Fatalf("%s: extra slot written: %v", k.name, tb.table)
		}
	}
}

func TestNeedsNoHotkeyIsData(t *testing.T) {
	if !combat.NeedsNoHotkey("Attack") || combat.NeedsNoHotkey("Zeal") {
		t.Fatal("unbound table wrong")
	}
}
