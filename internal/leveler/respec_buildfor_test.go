package leveler

import (
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
)

// buildFor on shipped data: Sorceress fire (has the step) moves to the Blizzard target after the reset; the Paladin
// table (no step) is the same table with or without an activeTable hook.
func TestBuildForActiveTable(t *testing.T) {
	active := ""
	opt := func(build string) Options { return Options{Build: build, ActiveTable: func() string { return active }} }
	sorc := &d2.Player{Class: d2.Sorceress, Level: 27}
	pal := &d2.Player{Class: d2.Paladin, Level: 27}

	l := New(quietEnv(), opt("sorceress_fire_normal30"))
	src, err := l.buildFor(sorc)
	if err != nil || len(src.RespecSteps) != 1 {
		t.Fatalf("source %v %v", src, err)
	}
	active = src.RespecSteps[0].To
	got, err := l.buildFor(sorc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != active || got.Rows[0].Clvl != src.RespecSteps[0].AtClvl || len(got.RespecSteps) != 0 {
		t.Fatalf("buildFor did not resolve through After: %s row0 %d", got.Name, got.Rows[0].Clvl)
	}

	lp := New(quietEnv(), opt("paladin-normal30"))
	active = ""
	plain, err := lp.buildFor(pal)
	if err != nil {
		t.Fatal(err)
	}
	plain2, err := New(quietEnv(), Options{Build: "paladin-normal30"}).buildFor(pal)
	if err != nil || plain2.Name != plain.Name || len(plain2.Rows) != len(plain.Rows) {
		t.Fatal("empty activeTable changed a build without respec")
	}
	active = "sorceress_blizzard_endgame90"
	if _, err := lp.buildFor(pal); !errors.Is(err, ErrRespecBad) {
		t.Fatalf("a Paladin with a foreign activeTable must be an error, got %v", err)
	}
}
