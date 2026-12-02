package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/merc"
)

// A dead, bare level 12 Rogue: revive quote 1080. Cold Rogue rows cost 350, so the ratio 3 rule rehires (U in game).
func deadBare() merc.MercState {
	return merc.MercState{Known: true, Owned: true, Alive: false, Class: merc.ClassRogue, Level: 12, GearKnown: true}
}

var rehireRows = []merc.HireOffer{
	{Row: 0, Name: "Aliza", Class: merc.ClassRogue, Level: 12, Aura: "Cold Arrow", Price: 350},
	{Row: 1, Name: "Mira", Class: merc.ClassRogue, Level: 12, Aura: "Fire Arrow", Price: 200},
}

func rehireSnap(class d2.Class, gold int) *d2.Snapshot {
	s := townSnap(gold, true)
	s.Player.Class = class
	return s
}

func TestRehireStep(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		// rule on: the cheaper acceptable row is bought, the revive never runs
		rev := &fakeReviver{paid: 1080}
		w, buf, _ := testWire(t, &fakeReader{st: deadBare()}, rev)
		w.knobs.RehireRatio = 3
		h := &fakeHirer{rows: rehireRows, paid: 350}
		w.rehirer = h
		if got := w.ReviveStep(context.Background(), rehireSnap(class, 3000)); got != "merc rehired" {
			t.Fatalf("%v: got %q\n%s", class, got, buf)
		}
		if len(h.hired) != 1 || h.hired[0] != 0 || rev.calls != 0 || h.closed != 1 {
			t.Errorf("%v: hired %v revive calls %d closed %d", class, h.hired, rev.calls, h.closed)
		}
		if !strings.Contains(buf.String(), "merc: hired class=271 aura=Cold_Arrow price=350") {
			t.Errorf("%v: log\n%s", class, buf)
		}

		// knob 0 (the default): the actor is never touched, the revive runs
		rev = &fakeReviver{paid: 1080}
		w, _, _ = testWire(t, &fakeReader{st: deadBare()}, rev)
		h = &fakeHirer{rows: rehireRows, paid: 350}
		w.rehirer = h
		if got := w.ReviveStep(context.Background(), rehireSnap(class, 3000)); got != "merc revived" || len(h.hired) != 0 || h.closed != 0 {
			t.Errorf("%v knob 0: %q %v closed %d", class, got, h.hired, h.closed)
		}

		// a merc that still wears something is never rehired (the hire destroys the gear)
		geared := deadBare()
		geared.Gear[merc.SlotWeapon] = &merc.Item{Name: "Bow", W: 2, H: 3}
		w, _, _ = testWire(t, &fakeReader{st: geared}, &fakeReviver{paid: 1080})
		w.knobs.RehireRatio = 3
		h = &fakeHirer{rows: rehireRows, paid: 350}
		w.rehirer = h
		w.ReviveStep(context.Background(), rehireSnap(class, 3000))
		if h.closed != 0 || len(h.hired) != 0 {
			t.Errorf("%v: geared merc rehired", class)
		}

		// unreadable window (the production state today): the revive path still runs, once per gap
		rev = &fakeReviver{paid: 1080}
		w, _, _ = testWire(t, &fakeReader{st: deadBare()}, rev)
		w.knobs.RehireRatio = 3
		w.rehirer = &fakeHirer{winErr: errors.New("no reader")}
		if got := w.ReviveStep(context.Background(), rehireSnap(class, 3000)); got != "merc revived" || rev.calls != 1 {
			t.Errorf("%v window error: %q revive calls %d", class, got, rev.calls)
		}

		// ratio too high for the quote: no row qualifies, revive runs
		rev = &fakeReviver{paid: 1080}
		w, _, _ = testWire(t, &fakeReader{st: deadBare()}, rev)
		w.knobs.RehireRatio = 20
		h = &fakeHirer{rows: rehireRows, paid: 350}
		w.rehirer = h
		if got := w.ReviveStep(context.Background(), rehireSnap(class, 3000)); got != "merc revived" || len(h.hired) != 0 {
			t.Errorf("%v ratio 20: %q %v", class, got, h.hired)
		}
	}
}

type failHirer struct{ fakeHirer }

func (f *failHirer) Hire(context.Context, int) (int, error) { return 0, errors.New("price changed") }

func TestRehireFailureBacksOff(t *testing.T) {
	rev := &fakeReviver{paid: 1080}
	w, buf, _ := testWire(t, &fakeReader{st: deadBare()}, rev)
	w.knobs.RehireRatio = 3
	h := &failHirer{fakeHirer{rows: rehireRows}}
	w.rehirer = h
	if got := w.ReviveStep(context.Background(), rehireSnap(d2.Sorceress, 3000)); got != "merc rehire failed" || rev.calls != 0 {
		t.Fatalf("got %q revive %d\n%s", got, rev.calls, buf)
	}
	// same visit again: the backoff skips the window, the revive path decides
	if got := w.ReviveStep(context.Background(), rehireSnap(d2.Sorceress, 3000)); got != "merc revived" || h.closed != 1 {
		t.Errorf("second try: %q closed %d", got, h.closed)
	}
}
