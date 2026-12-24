package leveler_test

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/town/sim"
)

// With leveler.gearScore on, a better body armor and a belt with more potion columns are worn, for a Paladin and a
// Sorceress alike (the weights are data, the class picks its role row). With the knob off nothing about the choice changes.
func TestGearScoreEquipTwoClasses(t *testing.T) {
	geartest.Need(t)
	for _, cls := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, on := range []int{0, 1} {
			r := sim.NewRig(t)
			w := r.W
			w.Player.Class = cls
			w.Player.Level, w.Player.Strength, w.Player.Dexterity = 12, 60, 40
			r.Env.Tune.Leveler.GearScore = on
			add := func(code string, i int) d2.Unit {
				u := w.Add(code, d2.ContInventory, i, 0)
				u.Item.Quality = 2
				u.Item.Flags |= d2.FlagIdentified
				w.Items[len(w.Items)-1] = u
				return u
			}
			plain := add("qui", 0)  // quilted armor
			better := add("chn", 1) // chain mail: more defense
			lv := leveler.New(r.Env, leveler.Options{Snapshot: w.Snapshot, Build: "sololeveling_" + strings.ToLower(cls.String()) + "_start"})
			rep := lv.Equip(context.Background())
			if rep.Err != nil {
				t.Fatalf("%s knob %d: %v", cls, on, rep.Err)
			}
			if body, ok := worn(w, better.ID); !ok || body != d2.BodyTorso {
				t.Errorf("%s knob %d: chain mail not worn (plain worn: %v)", cls, on, func() bool { _, o := worn(w, plain.ID); return o }())
			}
		}
	}
}

func TestGearScoreKnobDefaultOn(t *testing.T) {
	r := sim.NewRig(t)
	if r.Env.Tune.Leveler.GearScore != 1 {
		t.Fatal("leveler.gearScore must default to 1 (bot-decided gear; the player lock is resource.gearDecisions 0)")
	}
}

// With the knob left at its default, an Amazon wears a bow and a Paladin the better armor; the item and its slot come
// from the item tables and the class's build, not from a class literal in the leveler.
func TestGearScoreDefaultEquipsBowAndArmor(t *testing.T) {
	geartest.Need(t)
	for _, tc := range []struct {
		cls         d2.Class
		code, worse string
		body        int
	}{
		{d2.Amazon, "sbw", "", d2.BodyRHand},
		{d2.Paladin, "chn", "qui", d2.BodyTorso},
	} {
		r := sim.NewRig(t)
		w := r.W
		w.Player.Class = tc.cls
		w.Player.Level, w.Player.Strength, w.Player.Dexterity = 12, 60, 40
		add := func(code string, i int) d2.Unit {
			u := w.Add(code, d2.ContInventory, i, 0)
			u.Item.Quality = 2
			u.Item.Flags |= d2.FlagIdentified
			w.Items[len(w.Items)-1] = u
			return u
		}
		if tc.worse != "" {
			add(tc.worse, 0)
		}
		best := add(tc.code, 2)
		lv := leveler.New(r.Env, leveler.Options{Snapshot: w.Snapshot, Build: "sololeveling_" + strings.ToLower(tc.cls.String()) + "_start"})
		if rep := lv.Equip(context.Background()); rep.Err != nil {
			t.Fatalf("%s: %v", tc.cls, rep.Err)
		}
		if body, ok := worn(w, best.ID); !ok || body != tc.body {
			t.Errorf("%s: %s not worn in slot %d (worn %v, slot %d)", tc.cls, tc.code, tc.body, ok, body)
		}
	}
}
