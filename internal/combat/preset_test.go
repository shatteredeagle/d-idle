package combat

import (
	"reflect"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/loadout"
)

// knownSets are the hero knowledge cases of the parity tests: everything, nothing, and each band's requires skill
// alone (the band rule depends only on clvl and the requires skills).
func knownSets(pr *Profile) []func(string) bool {
	out := []func(string) bool{func(string) bool { return true }, func(string) bool { return false }}
	for _, b := range pr.Bands {
		if r := b.Requires; r != "" {
			out = append(out, func(n string) bool { return n == r })
		}
	}
	return out
}

// Golden parity (card loadoutmodel, design 8.1 "parity"): for every shipped profile, every level 1 to 99 and every
// knowledge case, the example compiled through the loadout package equals Profile.Rotation slot for slot.
func TestPresetFromProfileEqualsRotation(t *testing.T) {
	caps, err := loadout.DefaultCaps()
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]bool{}
	for i := range Profiles() {
		pr := &Profiles()[i]
		classes[pr.Class] = true
		lib, err := ClassLibrary(pr, nil)
		if err != nil {
			t.Fatal(err)
		}
		f := loadout.Example(pr.Class)
		if err := loadout.Validate(f, pr.Class, caps, lib); err != nil {
			t.Fatalf("%s: %v", pr.ProfileID(), err)
		}
		byID := &loadout.File{Schema: loadout.Schema, Class: pr.Class, Follow: "preset:" + pr.ProfileID()}
		for k, known := range knownSets(pr) {
			for clvl := 1; clvl <= 99; clvl++ {
				want := pr.Rotation(clvl, known)
				for _, file := range []*loadout.File{f, byID} {
					got, err := loadout.Compile(file, pr.Class, caps, lib, clvl, known)
					if err != nil {
						t.Fatalf("%s: %v", pr.ProfileID(), err)
					}
					if !reflect.DeepEqual(got.Rotation, want) {
						t.Fatalf("%s follow %q clvl %d known %d:\n got  %+v\n want %+v", pr.ProfileID(), file.Follow, clvl, k, got.Rotation, want)
					}
					if got.Origin == loadout.OriginOwn || got.Origin == loadout.OriginAuto {
						t.Fatalf("%s: a followed profile is origin %s", pr.ProfileID(), got.Origin)
					}
				}
			}
		}
	}
	for _, c := range []string{"paladin", "sorceress", "barbarian"} {
		if !classes[c] {
			t.Errorf("no %s profile was compared", c)
		}
	}
}

// The parity test must be able to fail: a preset with two swapped attack slots differs (Paladin and Sorceress).
func TestPresetParityFailsOnAReorder(t *testing.T) {
	all := func(string) bool { return true }
	for _, id := range []string{"paladin", "sorceress/blizzard"} {
		var pr *Profile
		for i := range Profiles() {
			if p := &Profiles()[i]; p.ProfileID() == id {
				pr = p
			}
		}
		if pr == nil {
			t.Fatalf("no profile %s", id)
		}
		ps := pr.Preset()
		s := ps.Stages[0].Slots
		s[0], s[1] = s[1], s[0]
		if reflect.DeepEqual(ps.At(60, all), pr.Rotation(60, all)) {
			t.Errorf("%s: a reordered preset must differ", id)
		}
	}
}

// The class library never mixes classes: a preset id of another class is follow_unknown (no Sorceress fallback).
func TestClassLibraryKeepsToItsClass(t *testing.T) {
	caps, err := loadout.DefaultCaps()
	if err != nil {
		t.Fatal(err)
	}
	lib, err := ClassLibrary(ProfileFor(d2.Paladin, ""), nil)
	if err != nil {
		t.Fatal(err)
	}
	if lib.Class != "paladin" || lib.Presets["paladin/hammerdin"] == nil || lib.Presets["sorceress/blizzard"] != nil {
		t.Fatalf("library %s presets %v", lib.Class, len(lib.Presets))
	}
	f := &loadout.File{Schema: loadout.Schema, Class: "paladin", Follow: "preset:sorceress/blizzard"}
	err = loadout.Validate(f, "paladin", caps, lib)
	if e, ok := err.(*loadout.Error); !ok || e.Problems[0].Code != loadout.CodeFollowUnknown {
		t.Fatalf("want follow_unknown, got %v", err)
	}
	if _, err := ClassLibrary(nil, nil); err == nil {
		t.Error("a nil example must be an error")
	}
}
