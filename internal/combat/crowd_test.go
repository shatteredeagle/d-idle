package combat

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
)

func crowdIn(life, crowd, adj int, mut func(*SafetyInput)) SafetyInput {
	full := Belt{}
	full.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	in := SafetyInput{Life: life, Max: 100, Mana: 100, MMax: 100, Belt: full, InFight: true, HasPortal: true, HealReady: true, ManaReady: true,
		RejuvReady: true, Crowd: crowd, Adjacent: adj, CanRetreat: true, Tune: env.DefaultCombatTuning()}
	if mut != nil {
		mut(&in)
	}
	return in
}

func TestCrowdDecide(t *testing.T) {
	for _, c := range []struct {
		name string
		in   SafetyInput
		want SafetyAction
	}{
		{"ordinary fight 60% is left to the normal rules", crowdIn(60, 3, 2, nil), SafetyNone},
		{"ordinary fight 54% drinks as before", crowdIn(54, 3, 2, nil), DrinkLife},
		{"7 hostiles is not a crowd", crowdIn(68, 7, 2, nil), SafetyNone},
		{"crowd 70% portal when not surrounded", crowdIn(70, 8, 2, nil), TownPortal},
		{"crowd 71% fights on", crowdIn(71, 8, 2, nil), SafetyNone},
		{"crowd 62% surrounded drinks (cast would fail)", crowdIn(62, 12, 3, nil), DrinkLife},
		{"crowd 68% surrounded steps away", crowdIn(68, 12, 3, nil), CrowdRetreat},
		{"crowd 68% surrounded cannot step: fights", crowdIn(68, 12, 3, func(i *SafetyInput) { i.CanRetreat = false }), SafetyNone},
		{"crowd 60% no scroll drinks at 65", crowdIn(60, 9, 1, func(i *SafetyInput) { i.HasPortal = false }), DrinkLife},
		{"crowd 64% no scroll no potion", crowdIn(64, 9, 1, func(i *SafetyInput) { i.HasPortal = false; i.Belt = Belt{} }), SafetyNone},
		{"abandon on a walk at full life", crowdIn(100, 15, 0, func(i *SafetyInput) { i.Walking = true }), CrowdAbandon},
		{"15 hostiles in a fight at full life: fight", crowdIn(100, 15, 0, nil), SafetyNone},
		{"15 hostiles in a fight at 69%: abandon", crowdIn(69, 15, 1, nil), CrowdAbandon},
		{"abandon without a scroll steps away", crowdIn(100, 16, 0, func(i *SafetyInput) { i.Walking, i.HasPortal = true, false }), CrowdRetreat},
		{"abandon surrounded and hurt drinks first", crowdIn(60, 18, 4, func(i *SafetyInput) { i.Walking = true }), DrinkLife},
		{"chicken line still wins", crowdIn(25, 20, 4, func(i *SafetyInput) { i.Walking = true; i.Belt = Belt{} }), Chicken},
		{"rule off", crowdIn(60, 20, 4, func(i *SafetyInput) { i.Tune.CrowdN = 0; i.Walking = true }), SafetyNone},
	} {
		if got := Decide(c.in); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// Through the Fighter: nine monsters 5 to 7 subtiles away at 60% life: portal; the same life with two monsters: nothing.
// The reach is set to 3 so these monsters are a crowd but not "surrounded" (at the default reach 8 they would be, which
// TestSafetyMeleeCutCastDrillGeometry covers).
func TestSafetyCrowdFromSnapshot(t *testing.T) {
	h := newHarness(t)
	h.f.e.Tune.Combat.CrowdAdjacent = 3
	h.s.stock(itHP1, 0, 3)
	for i := 0; i < 9; i++ {
		h.s.addMon(uint32(10+i), clsFallen, 105+float64(i%3), 98+float64(i%5), 30, 5, 5)
	}
	snap, _ := h.s.snapshot()
	snap.Player.Life = 60
	if a := h.f.Safety(snap); a != TownPortal {
		t.Fatalf("crowd at 60%%: %v", a)
	}
	h.f.SetWalking(true)
	if a := h.f.Safety(snap); a != TownPortal { // 9 hostiles are below the abandon size 15
		t.Fatalf("walking crowd of 9: %v", a)
	}
	snap.Player.Life = 100
	if a := h.f.Safety(snap); a != SafetyNone {
		t.Fatalf("crowd of 9 at full life on a walk: %v", a)
	}
	few := newHarness(t)
	few.s.stock(itHP1, 0, 3)
	few.s.addMon(10, clsFallen, 106, 100, 30, 5, 5)
	few.s.addMon(11, clsFallen, 107, 101, 30, 5, 5)
	s2, _ := few.s.snapshot()
	s2.Player.Life = 60
	if a := few.f.Safety(s2); a != SafetyNone {
		t.Fatalf("two monsters at 60%%: %v", a)
	}
}

// CrowdAbandon walks away from the crowd (20+ subtiles, bounded steps) and then opens the portal.
func TestCrowdAbandonRetreatsThenPortals(t *testing.T) {
	h := newHarness(t)
	h.s.stock(itHP1, 0, 3)
	for i := 0; i < 16; i++ {
		h.s.addMon(uint32(10+i), clsFallen, 105+float64(i%4), 96+float64(i/2), 300, 0, 0)
	}
	start := h.s.px
	if err := h.f.Act(context.Background(), CrowdAbandon); err != nil {
		t.Fatal(err)
	}
	if !h.s.portalOpen {
		t.Fatal("no portal after the retreat")
	}
	if moved := start - h.s.px; moved < 8 {
		t.Fatalf("moved only %.1f subtiles away from the crowd", moved)
	}
}

func TestDrinkSkipReason(t *testing.T) {
	low := crowdIn(40, 3, 1, nil)
	if got := drinkSkipReason(low, DrinkLife); got != "" {
		t.Errorf("drinking: %q", got)
	}
	if got := drinkSkipReason(crowdIn(80, 3, 1, nil), SafetyNone); got != "" {
		t.Errorf("healthy: %q", got)
	}
	if got := drinkSkipReason(low, TownPortal); got != "chose "+TownPortal.String()+" first" {
		t.Errorf("portal: %q", got)
	}
	in := crowdIn(40, 3, 1, func(i *SafetyInput) { i.Belt = Belt{} })
	if got := drinkSkipReason(in, SafetyNone); got != "no healing potion in the belt" {
		t.Errorf("empty belt: %q", got)
	}
	in = crowdIn(40, 3, 1, func(i *SafetyInput) { i.HealReady, i.RejuvReady = false, false })
	if got := drinkSkipReason(in, SafetyNone); got != "potion cooldown" {
		t.Errorf("cooldown: %q", got)
	}
	// card leavefall4: a crowd verdict over an empty belt or a potion on cooldown is not a drink-against-leave disagreement.
	empty := crowdIn(40, 3, 1, func(i *SafetyInput) { i.Belt = Belt{} })
	for _, a := range []SafetyAction{CrowdAbandon, CrowdRetreat} {
		if got := drinkSkipReason(empty, a); got != "no healing potion in the belt" {
			t.Errorf("%v over an empty belt: %q", a, got)
		}
		if got := drinkSkipReason(in, a); got != "potion cooldown" {
			t.Errorf("%v on cooldown: %q", a, got)
		}
		if got := drinkSkipReason(low, a); got != "chose "+a.String()+" first" {
			t.Errorf("%v with a ready potion: %q", a, got)
		}
	}
}

// cainfix3 F2: a started quest chunk fights a crowd that the plain walk abandons; the quest line is a floor above the
// default only, and the other lines (drink, portal, chicken) still act.
func TestCrowdAbandonQuestOverride(t *testing.T) {
	walk := func(quest bool, crowd, life int) SafetyInput {
		return crowdIn(life, crowd, 0, func(i *SafetyInput) { i.Walking, i.Quest = true, quest })
	}
	for _, c := range []struct {
		name string
		in   SafetyInput
		want SafetyAction
	}{
		{"26 hostiles on a plain walk abandon", walk(false, 26, 100), CrowdAbandon},
		{"26 hostiles on a started chunk fight on", walk(true, 26, 100), SafetyNone},
		{"41 hostiles on a started chunk abandon", walk(true, 41, 100), CrowdAbandon},
		{"started chunk, 26 hostiles at 60% still portals", walk(true, 26, 60), TownPortal},
		{"override 0 keeps today's line", crowdIn(100, 26, 0, func(i *SafetyInput) { i.Walking, i.Quest, i.Tune.CrowdAbandonQuestN = true, true, 0 }), CrowdAbandon},
		{"override below the default never lowers it", crowdIn(100, 20, 0, func(i *SafetyInput) { i.Walking, i.Quest, i.Tune.CrowdAbandonQuestN = true, true, 5 }), CrowdAbandon},
		{"abandon off stays off", crowdIn(100, 50, 0, func(i *SafetyInput) { i.Walking, i.Quest, i.Tune.CrowdAbandonN = true, true, 0 }), SafetyNone},
	} {
		if got := Decide(c.in); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// Questy death 11: two hostiles inside 8 subtiles, seven inside 14 (four archers), life 49%: the near crowd rule saw nothing and no
// survival action ran. The far crowd rule leaves by portal at crowdFarPct, drinks without a scroll, and stays quiet for small packs,
// healthy life, no fight or the rule off. Normal and Nightmare.
func TestFarCrowdLeavesBeforeTheDeath(t *testing.T) {
	for _, diff := range []d2.Difficulty{d2.Normal, d2.Nightmare} {
		far := func(life, farN int, mut func(*SafetyInput)) SafetyInput {
			return crowdIn(life, 2, 1, func(i *SafetyInput) {
				i.Diff, i.CrowdFar = diff, farN
				if mut != nil {
					mut(i)
				}
			})
		}
		for _, c := range []struct {
			name string
			in   SafetyInput
			want SafetyAction
		}{
			{"7 within 14 at 49%: portal", far(49, 7, nil), TownPortal},
			{"7 within 14 at 56%: fight on", far(56, 7, nil), SafetyNone},
			{"4 within 14 at 49%: not a far crowd", far(49, 4, nil), DrinkLife},
			{"no scroll: drink", far(49, 7, func(i *SafetyInput) { i.HasPortal = false }), DrinkLife},
			{"no scroll no potion: nothing to do", far(49, 7, func(i *SafetyInput) { i.HasPortal = false; i.Belt = Belt{} }), SafetyNone},
			{"rule off: the normal drink line", far(54, 7, func(i *SafetyInput) { i.Tune.CrowdFarN = 0 }), DrinkLife},
		} {
			if got := Decide(c.in); got != c.want {
				t.Errorf("%v %s: got %v want %v", diff, c.name, got, c.want)
			}
		}
	}
}

// Questy death 15: the guard cancelled the fight while the fight loop was casting the town portal ("cancelled before the click"),
// and the second cast came too late. PortalInFlight is true for the whole TownPortal action and only then; with the portal override
// set, the action drinks first when life is under the drink line and a hostile is in reach. Two builds (Sorceress and Paladin stats).
func TestPortalActionIsInFlightAndDrinksFirst(t *testing.T) {
	for _, maxLife := range []int{100, 520} {
		h, g := newPortalHarness(t)
		h.s.stock(itHP1, 0, 4)
		h.s.life, h.s.maxL = float64(maxLife*33/100), float64(maxLife)
		h.s.addMon(10, clsFallen, 104, 100, 500, 5, 6)
		var during, drankBefore bool
		h.f.Portal = func(ctx context.Context) error {
			during = h.f.PortalInFlight()
			drankBefore = len(g.keys) > 0
			return nil
		}
		if h.f.PortalInFlight() {
			t.Fatalf("%d: in flight before any cast", maxLife)
		}
		if err := h.f.Act(t.Context(), TownPortal); err != nil {
			t.Fatalf("%d: %v", maxLife, err)
		}
		if !during || h.f.PortalInFlight() {
			t.Errorf("%d: in flight during %v, after %v", maxLife, during, h.f.PortalInFlight())
		}
		if !drankBefore {
			t.Errorf("%d: no healing potion before the cast (keys %v)", maxLife, g.keys)
		}
	}
}

// A staged boss fight (SetStaged): the safety ladder offers no town portal of its own, for the Amazon harness and a
// Sorceress; the line returns when the fight is over.
func TestStagedFightHasNoSafetyPortal(t *testing.T) {
	for _, class := range []d2.Class{d2.Amazon, d2.Sorceress} {
		h := newHarness(t)
		h.s.class = class
		h.f.e.Tune.Combat.CrowdAdjacent = 3
		h.s.stock(itHP1, 0, 3)
		for i := 0; i < 9; i++ {
			h.s.addMon(uint32(10+i), clsFallen, 105+float64(i%3), 98+float64(i%5), 30, 5, 5)
		}
		snap, _ := h.s.snapshot()
		snap.Player.Life = 60
		if a := h.f.Safety(snap); a != TownPortal {
			t.Fatalf("class %v: unstaged %v", class, a)
		}
		h.f.SetStaged(true)
		if a := h.f.Safety(snap); a == TownPortal || a == CrowdAbandon {
			t.Fatalf("class %v: staged still %v", class, a)
		}
		h.f.SetStaged(false)
		if a := h.f.Safety(snap); a != TownPortal {
			t.Fatalf("class %v: after %v", class, a)
		}
	}
}

// A boss fight with the staging portal open drinks a ready potion before it leaves the game (card bossbehaviour); without
// the staging portal the old rule stands (a healing potion does not save a character that low: leave).
func TestStagedDrinksBeforeChicken(t *testing.T) {
	for _, hell := range []bool{false, true} {
		for _, staged := range []bool{false, true} {
			in := crowdIn(8, 1, 1, func(i *SafetyInput) {
				i.InFight, i.Staged, i.HasPortal = true, staged, false
				i.Tune.ChickenPct, i.Tune.ChickenHellPct = 10, 10
				if hell {
					i.Diff = d2.Hell
				}
			})
			want := Chicken
			if staged {
				want = DrinkLife
			}
			if got := Decide(in); got != want {
				t.Errorf("hell %v staged %v: %v, want %v", hell, staged, got, want)
			}
			in.HealReady = false
			if got := Decide(in); got != Chicken {
				t.Errorf("hell %v staged %v, no potion ready: %v, want chicken", hell, staged, got)
			}
		}
	}
}

// In a staged boss fight a crowd does not step away or leave by portal (the row's retreat line is the escape): it drinks under
// the crowd drink line and otherwise leaves the decision to the normal rules. Without the stage the old crowd rules stand.
func TestStagedCrowdDrinksInsteadOfRetreating(t *testing.T) {
	for _, staged := range []bool{false, true} {
		low := crowdIn(30, 12, 1, func(i *SafetyInput) { i.Staged, i.HasPortal, i.CanRetreat = staged, false, true })
		if got := Decide(low); got != DrinkLife {
			t.Errorf("staged %v crowd at 30 percent: %v, want a drink", staged, got)
		}
		walking := crowdIn(100, 16, 0, func(i *SafetyInput) { i.Staged, i.HasPortal, i.CanRetreat, i.Walking = staged, false, true, true })
		want := CrowdRetreat
		if staged {
			want = SafetyNone
		}
		if got := Decide(walking); got != want {
			t.Errorf("staged %v walking crowd of 16: %v, want %v", staged, got, want)
		}
	}
}

// Card nopotion: with nothing to drink and the cast exposed, crowdAct steps away first and then opens the portal; with a
// runner close (RunnerGuard) the walk is skipped and nothing is done, as before the card.
func TestPotionlessAbandonRetreatsThenPortals(t *testing.T) {
	for _, c := range []struct {
		name   string
		class  int
		moved  bool
		portal bool
	}{{"melee pack", clsFallen, true, true}} {
		h := newHarness(t)
		for i := 0; i < 4; i++ {
			h.s.addMon(uint32(10+i), c.class, 102+float64(i%2), 99+float64(i/2), 300, 0, 0)
		}
		start := h.s.px
		if err := h.f.Act(context.Background(), CrowdAbandon); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := start-h.s.px >= 8; got != c.moved {
			t.Errorf("%s: moved=%v want %v (dx %.1f)", c.name, got, c.moved, start-h.s.px)
		}
		if h.s.portalOpen != c.portal {
			t.Errorf("%s: portal=%v want %v", c.name, h.s.portalOpen, c.portal)
		}
	}
	// a runner close: no walk, no cast
	h := newHarness(t)
	h.f.SetCatalog(MapCatalog{Monsters: map[int]*data.Monster{3: {Key: "zombie1", AI: "Zombie", Run: 3, Killable: true}}})
	for i := 0; i < 4; i++ {
		h.s.addMon(uint32(10+i), 3, 102+float64(i%2), 99+float64(i/2), 300, 0, 0)
	}
	start := h.s.px
	if err := h.f.Act(context.Background(), CrowdAbandon); err != nil {
		t.Fatal(err)
	}
	if h.s.px != start || h.s.portalOpen {
		t.Errorf("runner close: moved %.1f, portal %v; want neither", start-h.s.px, h.s.portalOpen)
	}
}

// Card mercchurn: crowdDrinkFirstN drinks before the portal line while the belt is full and life is above the floor; Barbarian
// numbers (crowdN 4, portal 45) and the default Sorceress row (crowdN 8, portal 70) both.
func TestCrowdDrinkFirst(t *testing.T) {
	drinkFirst := func(n, crowdN, portal int) func(*SafetyInput) {
		return func(i *SafetyInput) {
			i.Tune.CrowdDrinkFirstN, i.Tune.CrowdN, i.Tune.CrowdPortalPct = n, crowdN, portal
		}
	}
	for _, c := range []struct {
		name string
		in   SafetyInput
		want SafetyAction
	}{
		{"barbarian 44% full belt: drink", crowdIn(44, 5, 1, drinkFirst(4, 4, 45)), DrinkLife},
		{"barbarian 44% off: portal as before", crowdIn(44, 5, 1, drinkFirst(0, 4, 45)), TownPortal},
		{"barbarian 28% below the floor: portal", crowdIn(28, 5, 1, drinkFirst(4, 4, 45)), TownPortal},
		{"barbarian 44% 3 potions: portal", crowdIn(44, 5, 1, func(i *SafetyInput) {
			drinkFirst(4, 4, 45)(i)
			i.Belt.Cols[0].Count = 3
		}), TownPortal},
		{"barbarian 44% drink not ready: portal", crowdIn(44, 5, 1, func(i *SafetyInput) {
			drinkFirst(4, 4, 45)(i)
			i.HealReady = false
		}), TownPortal},
		{"sorceress row 60% full belt: drink", crowdIn(60, 8, 1, drinkFirst(4, 8, 70)), DrinkLife},
		{"sorceress row default: portal", crowdIn(60, 8, 1, nil), TownPortal},
	} {
		if got := Decide(c.in); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
