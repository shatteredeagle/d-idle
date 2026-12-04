package main

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/leveler"
)

func testClasses() []*data.CharClass {
	cs := make([]*data.CharClass, 7)
	cs[d2.Sorceress] = &data.CharClass{Name: "Sorceress", Str: 10, Dex: 25, Vit: 10, Int: 35}
	cs[d2.Paladin] = &data.CharClass{Name: "Paladin", Str: 25, Dex: 20, Vit: 25, Int: 15}
	return cs
}

// The read-back model of the design (section 1) for two classes and every scope: a scope refunds only its half.
func TestRespecExpectedModel(t *testing.T) {
	for _, c := range []struct {
		cls        d2.Class
		pre        [4]int // str dex vit ene before the reset
		skills     []d2.Skill
		skillPts   int
		statPts    int
		wantBoth   [2]int
		wantSkills [2]int
		wantStats  [2]int
	}{
		{d2.Sorceress, [4]int{10, 25, 40, 60}, []d2.Skill{{ID: 36, Level: 12}, {ID: 40, Level: 1}}, 2, 5, [2]int{15, 60}, [2]int{15, 5}, [2]int{2, 60}},
		{d2.Paladin, [4]int{60, 20, 80, 15}, []d2.Skill{{ID: 97, Level: 20}}, 0, 0, [2]int{20, 90}, [2]int{20, 0}, [2]int{0, 90}},
	} {
		a := &akaraD2D{Classes: testClasses(), pre: &c.pre}
		s := &d2.Snapshot{Player: &d2.Player{Class: c.cls, Skills: c.skills, SkillPoints: c.skillPts, StatPoints: c.statPts}}
		for scope, want := range map[string][2]int{leveler.RefundBoth: c.wantBoth, leveler.RefundSkills: c.wantSkills, leveler.RefundStats: c.wantStats} {
			sk, st, ok := a.expected(s, scope)
			if !ok || sk != want[0] || st != want[1] {
				t.Errorf("%v %s: got %d %d %v, want %v", c.cls, scope, sk, st, ok, want)
			}
		}
		if _, _, ok := (&akaraD2D{Classes: testClasses()}).expected(s, leveler.RefundBoth); ok {
			t.Errorf("%v: no base attributes read before the reset must turn the model off", c.cls)
		}
	}
}

// ResetByVerb: the typed errors and the read-back from the reply, over the in-memory fork stand-in.
func TestAkaraVerbMapping(t *testing.T) {
	f := &d2dctl.RespecFake{Token: "open", Pts: d2dctl.RespecPoints{SkillLevels: 8, Str: 30, Vit: 40}, Base: d2dctl.RespecPoints{Str: 10, Vit: 10}}
	a := &akaraD2D{Verb: f}
	rb, err := a.ResetByVerb(context.Background(), leveler.RefundStats)
	if err != nil || rb.Token != d2.TokenUsed || rb.StatPts != 50 || rb.SkillsZero || rb.SkillPts != 0 {
		t.Fatalf("stats: %+v %v", rb, err)
	}
	if _, err := a.ResetByVerb(context.Background(), leveler.RefundBoth); !errors.Is(err, bot.ErrRespecNoToken) {
		t.Fatalf("second use must be a typed no-token refusal: %v", err)
	}
	f.FlagOff = true
	if _, err := a.ResetByVerb(context.Background(), leveler.RefundBoth); !errors.Is(err, bot.ErrRespecNeedsVerb) {
		t.Fatalf("verb off: %v", err)
	}
	if _, err := (&akaraD2D{}).ResetByVerb(context.Background(), leveler.RefundBoth); !errors.Is(err, bot.ErrRespecNeedsVerb) {
		t.Fatalf("no verb: %v", err)
	}
}
