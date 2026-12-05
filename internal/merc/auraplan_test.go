package merc

import (
	"slices"
	"strings"
	"testing"
)

func TestAuraPlan(t *testing.T) {
	d := DefaultAuraPlan()
	helm, wpn := &Item{Name: "h"}, &Item{Name: "w"}
	gear := [NumSlots]*Item{SlotHelm: helm, SlotWeapon: wpn}
	// two builds: a melee Paladin and a caster Sorceress, so the role comes from the traits, not a literal
	for _, class := range []string{"Paladin", "Sorceress"} {
		want := map[string]string{"Paladin": "Might", "Sorceress": "Holy Freeze"}[class]
		cases := []struct {
			name  string
			c     PlanCtx
			step  PlanStep
			strip []Slot
		}{
			{"normal no merc, rich", PlanCtx{Difficulty: Normal, Gold: 12000}, PlanHireTemp, nil},
			{"normal no merc, poor", PlanCtx{Difficulty: Normal, Gold: 9999}, PlanWait, nil},
			{"normal has merc", PlanCtx{Difficulty: Normal, Owned: true, Aura: "Prayer", Gold: 1}, PlanKeep, nil},
			{"nightmare right aura", PlanCtx{Difficulty: Nightmare, Owned: true, Aura: want, Gold: 1e6}, PlanKeep, nil},
			{"nightmare wrong aura, rich", PlanCtx{Difficulty: Nightmare, Owned: true, Aura: "Prayer", Gold: 100000, Gear: gear}, PlanReplace, []Slot{SlotHelm, SlotWeapon}},
			{"nightmare wrong aura, poor", PlanCtx{Difficulty: Nightmare, Owned: true, Aura: "Prayer", Gold: 99999, Gear: gear}, PlanWait, nil},
			{"nightmare unknown aura", PlanCtx{Difficulty: Nightmare, Owned: true, Gold: 1e6}, PlanKeep, nil},
			{"nightmare no merc", PlanCtx{Difficulty: Nightmare, Gold: 1e6}, PlanHire, nil},
			{"hell has no row", PlanCtx{Difficulty: Hell, Owned: true, Aura: "Prayer", Gold: 1e6}, PlanKeep, nil},
		}
		for _, tc := range cases {
			tc.c.Class = class
			r, err := AuraPlan(d, tc.c)
			if err != nil || r.Step != tc.step || !slices.Equal(r.Strip, tc.strip) {
				t.Errorf("%s/%s: %+v err %v", class, tc.name, r, err)
			}
			if tc.step == PlanReplace && r.Want != want {
				t.Errorf("%s/%s: want %q", class, tc.name, r.Want)
			}
		}
	}
}

func TestAuraPlanUnknownClassAndData(t *testing.T) {
	if _, err := AuraPlan(DefaultAuraPlan(), PlanCtx{Class: "Bard"}); err == nil || !strings.Contains(err.Error(), "Bard") {
		t.Errorf("unknown class: %v", err)
	}
	// aura names come from the table: a changed table changes the plan with no code change
	d := DefaultAuraPlan()
	d.Temp = "Defiance"
	d.Wanted[RoleMelee][Nightmare] = "Thorns"
	r, _ := AuraPlan(d, PlanCtx{Class: "Paladin", Difficulty: Normal, Gold: 20000})
	r2, _ := AuraPlan(d, PlanCtx{Class: "Paladin", Difficulty: Nightmare, Owned: true, Aura: "Might", Gold: 2e5})
	if r.Want != "Defiance" || r2.Want != "Thorns" || r2.Step != PlanReplace {
		t.Errorf("data driven: %+v %+v", r, r2)
	}
}
