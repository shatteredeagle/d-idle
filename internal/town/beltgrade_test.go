package town_test

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
)

// Card beltgrade: Minor Healing filled the belt while Light Healing sat in the pack. A town visit swaps the weakest belt
// potions for the better grade, for a Paladin and a Sorceress, and a second visit changes nothing.
func TestBeltTakesBestHealingGrade(t *testing.T) {
	geartest.Need(t)
	for _, cls := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(cls.String(), func(t *testing.T) {
			r := newRig(t)
			dressed(r.W)
			r.W.Player.Class = cls
			r.W.Player.Level = 22
			r.W.Add("hp1", d2.ContBelt, 0, 0)
			r.W.Add("hp1", d2.ContBelt, 1, 0)
			r.W.Add("mp1", d2.ContBelt, 2, 0)
			r.W.Add("mp1", d2.ContBelt, 3, 0)
			addPack(r, "hp2", 2)
			if !r.T.NeedsBeltFill(mustSnap(t, r)) {
				t.Fatal("a better grade in the pack is not a belt need")
			}
			if _, err := r.T.FillBelt(context.Background()); err != nil {
				t.Fatal(err)
			}
			hp2 := 0
			for _, c := range beltBoxes(r) {
				if strings.HasPrefix(c, "hp2") {
					hp2++
				}
			}
			if hp2 != 2 || count(r.W, d2.ContBelt) != 4 {
				t.Fatalf("belt %v, want two hp2 and four potions", beltBoxes(r))
			}
			n0 := len(r.W.Clicks)
			if rep, err := r.T.FillBelt(context.Background()); err != nil || rep.Moved != 0 || rep.Repaired != 0 || len(r.W.Clicks) != n0 {
				t.Errorf("second visit moved things: %+v err %v", rep, err)
			}
		})
	}
}

func TestBeltGradeKnobOff(t *testing.T) {
	geartest.Need(t)
	r := newRig(t)
	dressed(r.W)
	r.Env.Tune.Town.BeltUpgradeMax = 0
	for c := 0; c < 4; c++ {
		r.W.Add("hp1", d2.ContBelt, c, 0)
	}
	addPack(r, "hp2", 2)
	if r.T.NeedsBeltFill(mustSnap(t, r)) {
		t.Fatal("knob 0 must leave the belt alone")
	}
}

// A Light Healing above a Minor one in the same column is drunk second (the hotkey takes the lowest box): the visit pulls the
// Minor out and the fill puts it back above the better grade. Once only: a second visit leaves the belt alone.
func TestBeltOrdersWeakerPotionAboveTheBetterOne(t *testing.T) {
	geartest.Need(t)
	for _, cls := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(cls.String(), func(t *testing.T) {
			r := newRig(t)
			dressed(r.W)
			r.W.Player.Class = cls
			r.W.Player.Level = 22
			r.W.Add("hp1", d2.ContBelt, 0, 0)
			r.W.Add("hp2", d2.ContBelt, 0, 1)
			if !r.T.NeedsBeltFill(mustSnap(t, r)) {
				t.Fatal("a Minor below a Light is not a belt need")
			}
			if _, err := r.T.FillBelt(context.Background()); err != nil {
				t.Fatal(err)
			}
			front := ""
			low := 99
			for box, c := range beltBoxes(r) {
				if box%4 == 0 && box < low {
					low, front = box, c
				}
			}
			if front != "hp2" {
				t.Fatalf("front of the column is %q, belt %v", front, beltBoxes(r))
			}
			n0 := len(r.W.Clicks)
			if _, err := r.T.FillBelt(context.Background()); err != nil || len(r.W.Clicks) != n0 {
				t.Errorf("second visit clicked: err %v", err)
			}
		})
	}
}
