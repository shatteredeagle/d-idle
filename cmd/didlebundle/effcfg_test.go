package main

import (
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/apppreset"
	"d2lod-bot/internal/effcfg"
)

// The bundle's d2d arguments are the ones effcfg asserts against release/features.json, and the settings it lists as
// off by default are off in a fresh Settings.
func TestBundleMatchesEffectiveConfig(t *testing.T) {
	c := 2
	p, err := BuildPlan(testInput(false, &c))
	if err != nil {
		t.Fatal(err)
	}
	var d2dArgs, toggle string
	for i, a := range p.Bot.Args {
		switch a {
		case "--d2d-args":
			d2dArgs = p.Bot.Args[i+1]
		case "--toggle":
			toggle = p.Bot.Args[i+1]
		}
	}
	if d2dArgs != D2DArgs || toggle != apppreset.Toggles {
		t.Fatalf("bundle d2d args %q toggle %q", d2dArgs, toggle)
	}
	argv := effcfg.AppArgv()
	for _, f := range strings.Fields(d2dArgs) {
		if !slices.Contains(argv, f) {
			t.Errorf("effcfg app argv lacks %s", f)
		}
	}
	f, err := effcfg.LoadFeatures("../../release/features.json")
	if err != nil {
		t.Fatal(err)
	}
	var set Settings
	for _, off := range f.Off {
		for k, want := range off.Setting {
			if k != "update_check" { // fail closed: a setting this test does not know cannot be asserted
				t.Errorf("off item %s names setting %s, which this test cannot check", off.ID, k)
				continue
			}
			if set.UpdateCheck != want {
				t.Errorf("off item %s: a fresh Settings has update_check %v, want %v", off.ID, set.UpdateCheck, want)
			}
		}
	}
}
