package bot

import "testing"

// The schedule changes a class without an active v3 plan (the default Sorceress) and never one that has it (Paladin).
func TestApplyFarmBandTwoClasses(t *testing.T) {
	off, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	on, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	if err := on.ApplyFarmBand(); err != nil {
		t.Fatal(err)
	}
	pal := on.ClassSteps["normal"]["paladin"]
	if len(pal) != len(off.ClassSteps["normal"]["paladin"]) || len(pal) == 0 {
		t.Fatalf("paladin steps changed: %d -> %d", len(off.ClassSteps["normal"]["paladin"]), len(pal))
	}
	for i, s := range pal {
		if s != off.ClassSteps["normal"]["paladin"][i] {
			t.Fatalf("paladin step %d changed", i)
		}
	}
	o := PickOptions{Margin: 0, Slack: 0, Class: "sorceress", FullKit: true, Merc: true}
	// clvl 15: the shipped caster rows send her to the weak fields, the schedule to the Catacombs.
	got, ok := on.Pick("normal", 15, o)
	if !ok || (got.Area != 36 && got.Area != 35 && got.Area != 34) {
		t.Fatalf("scheduled sorceress clvl 15: %+v ok=%v", got, ok)
	}
	if _, has := off.ClassSteps["normal"]["sorceress"]; has {
		t.Fatal("sorceress already has a v3 plan: this test no longer shows the change")
	}
	if _, ok := on.ClassSteps["normal"]["sorceress"]; !ok {
		t.Fatal("no sorceress steps applied")
	}
	for _, s := range on.ClassSteps["normal"]["sorceress"] {
		if s.Area >= 66 && s.Area <= 72 {
			t.Fatalf("Tal Rasha step %d applied without its summoner flag", s.Area)
		}
	}
}
