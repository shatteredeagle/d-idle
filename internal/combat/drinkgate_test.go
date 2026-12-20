package combat

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// TASK-75186 (RN6180): the guard's reflex drink and the fighter's own drink both reach drinkMode, which had no spacing
// of its own (only safety() and drinkIfDue read combat.potionGapMs) and let an emergency (life under potionEmergencyPct)
// through without any gap, so a second key press followed 76-110 ms after the first. Cause (a): two callers, no shared gate.
func TestDrinkGateOneDrinkPerGap(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} { // class factor 100 vs 150
		for _, lifePct := range []float64{20, 45} { // under and over potionEmergencyPct
			h := newHarness(t, withEffectRule)
			h.s.class = class
			h.s.life, h.s.maxL = lifePct, 100
			h.s.stock(itHP1, 0, 6)
			ctx := context.Background()
			if ok, err := h.f.ReflexDrink(ctx, DrinkLife); !ok || err != nil {
				t.Fatalf("%v %v%%: reflex %v %v", class, lifePct, ok, err)
			}
			h.s.Sleep(100 * time.Millisecond)
			h.s.mu.Lock()
			h.s.life = lifePct // the real heal is over time: life has not moved yet
			h.s.mu.Unlock()
			if ok, err := h.f.ReflexDrink(ctx, DrinkLife); !ok || err != nil {
				t.Fatalf("%v %v%%: second reflex %v %v", class, lifePct, ok, err)
			}
			h.s.mu.Lock()
			h.s.life = lifePct
			h.s.mu.Unlock()
			if err := h.f.Act(ctx, DrinkLife); err != nil {
				t.Fatal(err)
			}
			if n := countDrinks(h); n != 1 {
				t.Errorf("%v %v%%: %d drinks inside the gap, want 1", class, lifePct, n)
			}
			if lifePct < 30 { // an emergency may drink again once the gap has passed
				h.s.Sleep(1 * time.Second)
				h.s.mu.Lock()
				h.s.life = lifePct
				h.s.mu.Unlock()
				if err := h.f.Act(ctx, DrinkLife); err != nil {
					t.Fatal(err)
				}
				if n := countDrinks(h); n != 2 {
					t.Errorf("%v %v%%: %d drinks after the gap, want 2", class, lifePct, n)
				}
			}
		}
	}
}

func TestDrinkGateMana(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		h := newHarness(t, withEffectRule)
		h.s.class = class
		h.s.stock(itMP1, 1, 6)
		h.s.mana = 5
		ctx := context.Background()
		for i := 0; i < 3; i++ {
			if err := h.f.Act(ctx, DrinkMana); err != nil {
				t.Fatal(err)
			}
			h.s.Sleep(100 * time.Millisecond)
		}
		if n := h.s.drinks["mana"]; n != 1 {
			t.Errorf("%v: %d mana drinks inside the gap, want 1", class, n)
		}
		h.s.Sleep(time.Second)
		if err := h.f.Act(ctx, DrinkMana); err != nil {
			t.Fatal(err)
		}
		if n := h.s.drinks["mana"]; n != 2 {
			t.Errorf("%v: %d mana drinks after the gap, want 2", class, n)
		}
	}
}
