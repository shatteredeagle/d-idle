package bot

import (
	"testing"

	"d2lod-bot/internal/env"
)

// The knobs campaign.worthFloor and campaign.earlyGap default to the old constants, and Pick with the knob values
// equals Pick with the constants over two classes and the clvl 1 to 40 range (zero-diff proof).
func TestWorthFloorEarlyGapKnobsZeroDiff(t *testing.T) {
	c := env.DefaultCampaignTuning()
	if c.WorthFloor != worthFloor || c.EarlyGap != earlyGap {
		t.Fatalf("defaults %d/%d, want %d/%d", c.WorthFloor, c.EarlyGap, worthFloor, earlyGap)
	}
	p, _ := LoadPlan("")
	for _, class := range []string{"sorceress", "paladin"} {
		for lv := 1; lv <= 40; lv++ {
			for _, ex := range []map[int]bool{nil, {2: true}, {2: true, 8: true, 3: true}} {
				base := PickOptions{Acts: map[int]bool{1: true}, Exclude: ex, Cleared: ex, Class: class, FullKit: true, Merc: true}
				old, knob := base, base
				old.Floor = worthFloor
				knob.Floor, knob.EarlyGap = c.WorthFloor, c.EarlyGap
				s1, ok1 := p.Pick("normal", lv, old)
				s2, ok2 := p.Pick("normal", lv, knob)
				if ok1 != ok2 || s1.Area != s2.Area {
					t.Errorf("%s clvl %d ex=%v: old %v/%v knob %v/%v", class, lv, ex, s1.Area, ok1, s2.Area, ok2)
				}
			}
		}
	}
}
