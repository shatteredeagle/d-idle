package loadout_test

import (
	"reflect"
	"testing"

	"d2lod-bot/internal/agency"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/loadout"
)

// follow: auto compiles the planner's derivation unchanged (design 4.7) and is an experimental origin (the breaker
// acts there), for a Paladin and a Sorceress.
func TestAutoFollowsThePlanner(t *testing.T) {
	caps, err := loadout.DefaultCaps()
	if err != nil {
		t.Fatal(err)
	}
	env, err := agency.NewEnv()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		class  d2.Class
		skills map[string]int
	}{
		{d2.Paladin, map[string]int{"Might": 5, "Sacrifice": 1, "Zeal": 5, "Holy Shield": 1}},
		{d2.Sorceress, map[string]int{"Fire Bolt": 10, "Frozen Armor": 1}},
	} {
		key := "paladin"
		if tc.class == d2.Sorceress {
			key = "sorceress"
		}
		pl, err := agency.Derive(agency.Allocation{Class: key, Clvl: 20, Skills: tc.skills}, env)
		if err != nil {
			t.Fatal(err)
		}
		lib, err := combat.ClassLibrary(combat.ProfileFor(tc.class, ""), func() (*loadout.Preset, error) {
			return loadout.AutoPreset(key, pl.Rotation()), nil
		})
		if err != nil {
			t.Fatal(err)
		}
		f := &loadout.File{Schema: loadout.Schema, Class: key, Follow: loadout.FollowAuto}
		if err := loadout.Validate(f, key, caps, lib); err != nil {
			t.Fatal(err)
		}
		got, err := loadout.Compile(f, key, caps, lib, 20, func(string) bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		if want := pl.Rotation(); !reflect.DeepEqual(got.Rotation, want) || len(want.Slots) == 0 {
			t.Errorf("%s: auto %+v, plan %+v", key, got.Rotation, want)
		}
		if got.Origin != loadout.OriginAuto || !got.Origin.Experimental() {
			t.Errorf("%s: origin %s", key, got.Origin)
		}
	}
}
