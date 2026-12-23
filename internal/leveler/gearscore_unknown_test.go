package leveler

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
)

// rescoreGear rates for the classes the weights know and returns an error naming a class they do not, never scoreOf.
func TestRescoreGearUnknownClass(t *testing.T) {
	e := quietEnv()
	e.Data = &data.DB{Items: []*data.ItemBase{{Kind: data.KindArmor, MinAC: 20, MaxAC: 30}}}
	e.Tune = &env.Tuning{}
	l := &Leveler{e: e}
	cand := func() Cand {
		return Cand{Score: -1, Slots: []int{d2.BodyTorso}, Unit: d2.Unit{Item: &d2.Item{}}}
	}
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		cands := []Cand{cand()}
		if err := l.rescoreGear(&d2.Player{Class: cls, Level: 10}, nil, cands); err != nil {
			t.Fatalf("%s: %v", cls, err)
		}
		if cands[0].Score == -1 {
			t.Errorf("%s: score not replaced", cls)
		}
	}
	cands := []Cand{cand()}
	err := l.rescoreGear(&d2.Player{Class: d2.Class(99), Level: 10}, nil, cands)
	if err == nil || !strings.Contains(err.Error(), "Class(99)") {
		t.Fatalf("unknown class: want an error naming it, got %v", err)
	}
	if cands[0].Score != -1 {
		t.Errorf("unknown class kept a score: %v", cands[0].Score)
	}
}
