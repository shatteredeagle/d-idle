package boss

import "testing"

// watchFake records the MercWatch calls of a run (card mercchores).
type watchFake struct {
	*fake
	calls []string
}

func (w *watchFake) MercWatch(on bool) func() {
	if on {
		w.calls = append(w.calls, "on")
	} else {
		w.calls = append(w.calls, "off")
	}
	return func() { w.calls = append(w.calls, "restore") }
}

// The Andariel script switches the merc watch off for its run and restores it at the end, for a caster and a melee hero
// (Kolbot's Andariel script; owner direction 2026-12-06). A script without MercWatchOff never touches it.
func TestAndarielRunSwitchesMercWatchOff(t *testing.T) {
	for _, melee := range []bool{false, true} {
		f := newFake()
		f.antidotes, f.level, f.melee = 2, 24, melee
		b := f.addBoss(Mon{Class: ClassAndariel, Name: "Andariel", Pos: Pt{22549, 9514}, UniqueNo: -1}, AreaCatacombs4, 150)
		b.approach, b.dmg = 3, 5
		f.pos = Pt{22549, 9520}
		f.arriveFn = func(f *fake, a int) { f.pos = Pt{22549, 9500} }
		w := &watchFake{fake: f}
		s := andariel()
		if !s.MercWatchOff {
			t.Fatal("andariel script lost MercWatchOff")
		}
		res, err := Run(t.Context(), s, f, w, Opts{})
		if err != nil || !res.Killed {
			t.Fatalf("melee %v: res %+v err %v", melee, res, err)
		}
		if len(w.calls) != 2 || w.calls[0] != "off" || w.calls[1] != "restore" {
			t.Fatalf("melee %v: calls %v", melee, w.calls)
		}
	}
	for _, s := range AllActs() {
		if s.MercWatchOff && s.Name != NameAndariel {
			t.Errorf("%s switches the merc watch off: only Andariel is decided (owner direction 2026-12-06)", s.Name)
		}
	}
}
