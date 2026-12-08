package boss

import (
	"errors"
	"testing"
)

// TASK-22100 (gatefix): the attended bossrun path (cmd/d2bot/boss.go) runs these scripts through Run with no board in front, so
// the Blood Raven clvl floor (register B03) and the Andariel potion floor (B12) are live there. Pinned for a caster and a melee
// class so a later "inert" claim has to delete a failing test first.
var floorClasses = []struct {
	name, class string
	melee       bool
}{{"sorceress", "sorceress", false}, {"paladin", "paladin", true}}

func TestAttendedBloodRavenFloorPinned(t *testing.T) {
	s, ok := Lookup(NameBloodRaven)
	if !ok || s.MinLevel != [3]int{6, 40, 60} {
		t.Fatalf("Blood Raven floors %+v", s.MinLevel)
	}
	for _, c := range floorClasses {
		f := newFake()
		f.class, f.melee, f.level = c.class, c.melee, s.MinLevel[0]-1
		if _, err := run(t, NameBloodRaven, f, Opts{}); !errors.Is(err, ErrTooWeak) || len(f.log) != 0 {
			t.Errorf("%s clvl %d: %v %v", c.name, f.level, err, f.log)
		}
		f = newFake()
		f.class, f.melee, f.level = c.class, c.melee, s.MinLevel[0]
		if _, err := run(t, NameBloodRaven, f, Opts{}); errors.Is(err, ErrTooWeak) {
			t.Errorf("%s at the floor refused: %v", c.name, err)
		}
	}
}

func TestAttendedAndarielPotionFloorPinned(t *testing.T) {
	s, ok := Lookup(NameAndariel)
	if !ok || s.MinPotions != 3 {
		t.Fatalf("Andariel minPotions %d", s.MinPotions)
	}
	for _, c := range floorClasses {
		f := newFake()
		f.class, f.melee, f.level, f.potions = c.class, c.melee, 30, s.MinPotions-1
		if _, err := run(t, NameAndariel, f, Opts{}); !errors.Is(err, ErrAborted) || len(f.log) != 0 {
			t.Errorf("%s with %d potions: %v %v", c.name, f.potions, err, f.log)
		}
		f = newFake()
		f.class, f.melee, f.level, f.potions = c.class, c.melee, 30, s.MinPotions
		if _, err := run(t, NameAndariel, f, Opts{}); errors.Is(err, ErrAborted) && len(f.log) == 0 {
			t.Errorf("%s with %d potions refused at approach: %v", c.name, f.potions, err)
		}
	}
}
