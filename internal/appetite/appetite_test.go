package appetite

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

func TestDefaultBandIsValid(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestWealthIgnoresPurseAndProtectsTheReserve(t *testing.T) {
	up := Costs{Repair: 300, Shop: 200, Revive: 600}
	if w := Wealth(3000, up, 100); w != 1800 {
		t.Fatalf("wealth %d, want 1800", w)
	}
	if w := Wealth(3000, Costs{}, -50); w != 3000 {
		t.Fatalf("a negative reserve must not add wealth: %d", w)
	}
	if w := Wealth(100, up, 0); w >= 0 {
		t.Fatalf("costs above the stash read negative: %d", w)
	}
}

// Two heroes with different upkeep (a cheap-repair caster-like and an expensive-repair melee-like one, as cost inputs
// only: no class is named in the package).
func TestLinesScaleWithTheCycleAndHaveFloors(t *testing.T) {
	c := Default()
	cheap := Costs{Repair: 10, Shop: 20, Revive: 70}
	dear := Costs{Repair: 900, Shop: 300, Revive: 1500}
	lc, hc := c.Lines(cheap)
	ld, hd := c.Lines(dear)
	if lc != c.LowFloor || hc != c.HighFloor {
		t.Fatalf("cheap upkeep sits on the floors: %d %d", lc, hc)
	}
	if ld != int(c.LowCycles*2700) || hd != int(c.HighCycles*2700) {
		t.Fatalf("dear upkeep scales: %d %d", ld, hd)
	}
	if hc <= lc || hd <= ld {
		t.Fatal("high must stay above low")
	}
}

func TestHysteresisNoFlipFlopAtTheEdge(t *testing.T) {
	b, err := New(Default())
	if err != nil {
		t.Fatal(err)
	}
	cyc := Costs{Repair: 400, Shop: 200, Revive: 400} // 1000: low 2000, high 6000
	if s := b.Update(t0, 0, cyc); s != Hungry {
		t.Fatal("a new hero starts hungry")
	}
	if s := b.Update(t0.Add(time.Minute), 6001, cyc); s != Sated {
		t.Fatal("above the high line turns sated")
	}
	since := b.View().Since
	// wealth wobbling around the high line and anywhere between the lines keeps sated
	for i, w := range []int{6000, 5999, 6001, 5000, 2500, 2000, 6001, 3000} {
		if s := b.Update(t0.Add(time.Duration(i+2)*time.Minute), w, cyc); s != Sated {
			t.Fatalf("wealth %d flipped to %v inside the band", w, s)
		}
	}
	if !b.View().Since.Equal(since) {
		t.Fatal("since moved without a flip")
	}
	if s := b.Update(t0.Add(time.Hour), 1999, cyc); s != Hungry {
		t.Fatal("below the low line turns hungry")
	}
	// back in the band stays hungry until above the high line
	for _, w := range []int{2000, 4000, 6000} {
		if s := b.Update(t0.Add(2*time.Hour), w, cyc); s != Hungry {
			t.Fatalf("wealth %d flipped to %v inside the band", w, s)
		}
	}
	if s := b.Update(t0.Add(3*time.Hour), 6001, cyc); s != Sated {
		t.Fatal("sated again above the high line")
	}
}

func TestSameWealthTwoHeroes(t *testing.T) {
	cheap, dear := Costs{Repair: 10, Shop: 20, Revive: 70}, Costs{Repair: 900, Shop: 300, Revive: 1500}
	a, _ := New(Default())
	b, _ := New(Default())
	a.Update(t0, 0, cheap)
	b.Update(t0, 0, dear)
	if a.Update(t0, 2500, cheap) != Sated {
		t.Fatal("cheap upkeep: 2500 is above the 2000 floor line")
	}
	if b.Update(t0, 2500, dear) != Hungry {
		t.Fatal("dear upkeep: 2500 is below 6 cycles")
	}
}

func TestValidateRefusesBadBands(t *testing.T) {
	for _, c := range []Config{{LowCycles: 0, HighCycles: 1}, {LowCycles: 3, HighCycles: 2}, {LowCycles: 1, HighCycles: 2, LowFloor: 9, HighFloor: 1}} {
		if _, err := New(c); err == nil {
			t.Fatalf("%+v accepted", c)
		}
	}
}
