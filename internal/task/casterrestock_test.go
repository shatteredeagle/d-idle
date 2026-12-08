package task

import (
	"context"
	"testing"
)

// restockGame is a one-hero world for the Andariel gate: ToTown walks home, Chores fills the kit the shop can pay for,
// Travel reaches the boss level.
type restockGame struct {
	Actions
	w             World
	homes, shops  int
	fillMana      int // mana potions after a shop visit (the belt's mana boxes)
	fillHeal      int
	arrived       bool
	catacombs     Area
	manaPotionGP  int
	healPotionGP  int
	travelOutside int // Travel calls made outside town
}

func (g *restockGame) World(context.Context) (World, error) { return g.w, nil }

func (g *restockGame) ToTown(context.Context) error {
	g.homes++
	g.w.InTown, g.w.Area = true, RogueEncampment
	return nil
}

func (g *restockGame) Chores(context.Context) error {
	g.shops++
	for g.w.ManaPotions < g.fillMana && g.w.Gold >= g.manaPotionGP {
		g.w.ManaPotions++
		g.w.Gold -= g.manaPotionGP
	}
	for g.w.Potions < g.fillHeal && g.w.Gold >= g.healPotionGP {
		g.w.Potions++
		g.w.Gold -= g.healPotionGP
	}
	return nil
}

func (g *restockGame) Travel(_ context.Context, a Area) error {
	if !g.w.InTown {
		g.travelOutside++
	}
	g.w.InTown, g.w.Area = false, a
	g.arrived = a == g.catacombs
	return nil
}

func andyGatePlan(catacombs Area) fixedPlan {
	s := StepTravel(id(QAndariel, "to-catacombs"), "Go to Catacombs level 4", catacombs, func(w World) bool { return w.Area == catacombs })
	s.Ready = gateReady(QAndariel)
	return fixedPlan{Plan{Group: QAndariel, Nodes: []Node{{Step: s}}}}
}

type fixedPlan struct{ p Plan }

func (f fixedPlan) Plan(World, Session) Plan { return f.p }

// Card casterrestock (V lab level.fresh-andariel-sorc-a seed 2712, 2026-12-07): a hero in the field short of the Andariel
// gate's kit first holds for gold while the purse cannot pay (never counted toward a park), then, once it can, walks
// home, shops and goes on, even after an earlier tick spliced the chores step twice. Two builds: a Sorceress short of
// mana potions and a Paladin short of healing potions (the mechanism is class generic).
func TestGateKitShortInTheFieldHoldsForGoldThenRestocks(t *testing.T) {
	const catacombs Area = 37
	for _, c := range []struct {
		name   string
		caster bool
		mana   int
		heal   int
	}{
		{"sorceress short of mana", true, 2, 8},
		{"paladin short of healing", false, 0, 3},
	} {
		g := &restockGame{catacombs: catacombs, fillMana: 4, fillHeal: 8, manaPotionGP: 30, healPotionGP: 30}
		g.w = World{Level: 30, Area: 6, Caster: c.caster, Potions: c.heal, HasTP: true, ManaPotions: c.mana, Antidotes: 2,
			Gold: 50, BoardSM: true}
		if !c.caster {
			// the bot's supply plan says the purse cannot close the healing line (KitPlan.Short), as fillKit does
			g.w.KitPlan = &KitPlan{Healing: 4, Portals: 1, Short: "short of gold: needs 30 more for healing"}
		}
		ex := NewExecutor(g, g)
		plan := andyGatePlan(catacombs)

		// broke: every tick is a hold with the gold code, nothing is counted
		for i := 0; i < 5; i++ {
			r, err := ex.Tick(context.Background(), plan)
			if err != nil {
				t.Fatal(err)
			}
			if !r.Hold || r.Code != "needs_gold_farm" || r.Outcome == OutBlocked {
				t.Fatalf("%s: broke tick %d: outcome %v code %q hold %v (%v), want a needs_gold_farm hold", c.name, i, r.Outcome, r.Code, r.Hold, r.Err)
			}
		}
		if _, blocked := ex.Blocked(QAndariel); blocked {
			t.Fatalf("%s: a gold hold blocked the group", c.name)
		}

		// the purse fills while farming: home, shop, then the walk on
		g.w.Gold = 2000
		if g.w.KitPlan != nil {
			g.w.KitPlan.Short = ""
		}
		for i := 0; i < 8 && !g.arrived; i++ {
			r, err := ex.Tick(context.Background(), plan)
			if err != nil {
				t.Fatal(err)
			}
			if r.Outcome == OutBlocked {
				t.Fatalf("%s: tick %d blocked: %s", c.name, i, r.Attention)
			}
		}
		if g.homes != 1 || g.shops != 1 || !g.arrived {
			t.Errorf("%s: homes %d shops %d arrived %v, want one trip home, one shop visit and the boss level", c.name, g.homes, g.shops, g.arrived)
		}
	}
}

// The splice depth no longer leaks across ticks (card casterrestock): a chores step left queued in town (the shop could
// not finish the kit) must still splice the walk home when the hero is next in the field, every time.
func TestQueuedChoresStillSplicesTheWalkHome(t *testing.T) {
	const catacombs Area = 37
	g := &restockGame{catacombs: catacombs, fillMana: 2, fillHeal: 8, manaPotionGP: 30, healPotionGP: 30} // the shop stops one short
	g.w = World{Level: 30, Area: 6, Caster: true, Potions: 8, HasTP: true, ManaPotions: 1, Antidotes: 2, Gold: 2000, BoardSM: true}
	ex := NewExecutor(g, g)
	plan := andyGatePlan(catacombs)
	for round := 1; round <= 3; round++ {
		g.w.InTown, g.w.Area, g.w.ManaPotions = false, 6, 1 // the bot's own loop took the hero back out and it drank
		before := g.homes
		for i := 0; i < 4 && g.homes == before; i++ {
			if _, err := ex.Tick(context.Background(), plan); err != nil {
				t.Fatal(err)
			}
		}
		if g.homes != before+1 {
			t.Fatalf("round %d: the queued chores step did not send the hero home (homes %d)", round, g.homes)
		}
		if _, err := ex.Tick(context.Background(), plan); err != nil { // the shop visit, one short
			t.Fatal(err)
		}
	}
}

// The gate's mana floor follows the supply plan (beltSlots row, clamped to the belt's mana boxes): an 8-box belt plan of
// 2 opens the Andariel gate at 2 mana potions; without a plan the flat 3 stands; a Paladin is never asked for mana.
func TestGateManaFloorFollowsThePlan(t *testing.T) {
	g := bossGates[QAndariel]
	base := World{Level: 30, Potions: 8, HasTP: true, ManaPotions: 2, Antidotes: 2, Gold: 500, Caster: true}
	if why := g.kitShort(base); why == "" {
		t.Fatal("no plan: 2 mana potions should be short of the flat 3")
	}
	w := base
	w.KitPlan = &KitPlan{Healing: 6, Mana: 2, Portals: 1}
	if why := g.kitShort(w); why != "" {
		t.Errorf("plan mana 2: kit short %q, want complete", why)
	}
	if need, _ := g.choresStep("x").Need(w); need {
		t.Error("plan mana 2: the chores step still runs for mana")
	}
	w.KitPlan = &KitPlan{Healing: 6, Mana: 4, Portals: 1} // a 12-box belt plan never raises the gate above its own 3
	if got := g.manaFloor(w); got != g.ManaPots {
		t.Errorf("plan mana 4: floor %d, want the gate's %d", got, g.ManaPots)
	}
	p := base
	p.Caster, p.ManaPotions = false, 0
	if why := g.kitShort(p); why != "" {
		t.Errorf("paladin: kit short %q, want complete", why)
	}
}
