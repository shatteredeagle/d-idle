package combat

import (
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/town/panel"
)

// packPotionGame fakes the inventory panel with one healing potion in the pack (id 88, cell 4,1): a right click on its
// cell while the panel is open drinks it (it leaves the pack, life is restored).
type packPotionGame struct {
	*sim
	open       bool
	gone       bool
	keys       []string
	clicks     []input.Screen
	cell       input.Screen
	noPack     bool
	keepPortal bool
	ignores    int
}

func (g *packPotionGame) Key(name string) error {
	g.keys = append(g.keys, name)
	if name == "i" {
		g.open = !g.open
	}
	return nil
}
func (g *packPotionGame) CloseAll() error          { g.open = false; return nil }
func (g *packPotionGame) MoveMouse(x, y int) error { return nil }
func (g *packPotionGame) Click(b input.Button, x, y int, m ...input.Mod) error {
	at := input.Screen{X: x, Y: y}
	g.clicks = append(g.clicks, at)
	if g.open && b == input.Right && at == g.cell {
		if g.ignores > 0 {
			g.ignores--
			return nil
		}
		g.gone = true
		g.sim.life = g.sim.maxL
	}
	return nil
}
func (g *packPotionGame) snap() (*d2.Snapshot, error) {
	s, _ := g.sim.snapshot()
	if g.open {
		s.UI[d2.UIInventory] = 1
	}
	s.Screen = d2.Point{X: 800, Y: 600}
	if !g.keepPortal { // no portal source unless a test asks for one
		var keep []d2.Unit
		for _, u := range s.Inventory.Items {
			if u.Class != itTSC && u.Class != itTome {
				keep = append(keep, u)
			}
		}
		s.Inventory.Items = keep
	}
	if !g.gone && !g.noPack {
		u := d2.Unit{Type: d2.TypeItem, Class: itHP1, ID: 88, Item: &d2.Item{Where: d2.ContInventory, GX: 4, GY: 1}}
		s.Inventory.Items = append(s.Inventory.Items, u)
	}
	return s, nil
}

func newPackHarness(t *testing.T, class d2.Class) (*harness, *packPotionGame) {
	h := newHarness(t)
	h.s.class = class
	g := &packPotionGame{sim: h.s}
	grid := panel.Grid{Name: "inventory", Cols: 10, Rows: 4, Left: 497, Top: 375, CellW: 29, CellH: 29}
	g.cell = input.Screen{X: grid.Left + 4*29 + 14, Y: grid.Top + 29 + 14}
	h.f.e.In = g
	h.f.snapFn = g.snap
	h.f.gridFn = func(*d2.Snapshot) (panel.Grid, error) { return grid, nil }
	h.f.Portal = nil
	h.s.life = 30 // 30 percent: under combat.drinkRejuvPct (35), over the chicken line (25)
	h.s.addMon(10, clsFallen, 104, 100, 500, 0, 0)
	return h, g
}

// BELTFIX layer 3, the sandbox state: no healing potion in the belt (mana only), one in the pack, life 30 percent in a fight.
// Safety asks for a healing drink and the Fighter drinks it from the pack. Amazon (the harness default) and Sorceress.
func TestPackDrinkWhenBeltHasNoHealing(t *testing.T) {
	for _, class := range []d2.Class{d2.Amazon, d2.Sorceress} {
		h, g := newPackHarness(t, class)
		g.sim.stock(itMP1, 0, 6) // six mana potions in the belt
		snap, _ := g.snap()
		// no scroll in the harness pack: no portal, so the ladder has nothing else to offer
		a := h.f.Safety(snap)
		if a != DrinkLife {
			t.Fatalf("class %v: safety %v, want DrinkLife", class, a)
		}
		if err := h.f.Act(t.Context(), a); err != nil {
			t.Fatalf("class %v: %v", class, err)
		}
		if !g.gone || len(g.keys) == 0 || g.keys[0] != "i" || len(g.clicks) != 1 || g.open {
			t.Errorf("class %v: gone %v keys %v clicks %v open %v", class, g.gone, g.keys, g.clicks, g.open)
		}
	}
}

// A healing potion in the belt is drunk from the belt; the pack is not touched.
func TestPackDrinkNotUsedWhenBeltHasHealing(t *testing.T) {
	h, g := newPackHarness(t, d2.Amazon)
	g.sim.stock(itHP1, 0, 1)
	snap, _ := g.snap()
	if a := h.f.Safety(snap); a != DrinkLife {
		t.Fatalf("safety %v", a)
	}
	if err := h.f.Act(t.Context(), DrinkLife); err != nil {
		t.Fatal(err)
	}
	if g.gone || len(g.clicks) != 0 {
		t.Errorf("pack touched: gone %v clicks %v", g.gone, g.clicks)
	}
}

// Above combat.packDrinkPct (55) nothing is drunk from the pack, and below the chicken line the character leaves.
func TestPackDrinkLines(t *testing.T) {
	h, g := newPackHarness(t, d2.Amazon)
	g.sim.life = 60
	snap, _ := g.snap()
	if a := h.f.Safety(snap); a == DrinkLife {
		t.Errorf("60 percent: pack drink asked (%v)", a)
	}
	g.sim.life = 20
	snap, _ = g.snap()
	if a := h.f.Safety(snap); a != Chicken {
		t.Errorf("20 percent: %v, want Chicken", a)
	}
}

// Card potsupply: with an empty healing belt the pack is drunk from combat.packDrinkPct (55) down, not only under
// combat.drinkRejuvPct (35) where a crowd crosses the window between two ticks. 0 restores the old window. Amazon and Sorceress.
func TestPackDrinkWindowKnob(t *testing.T) {
	for _, class := range []d2.Class{d2.Amazon, d2.Sorceress} {
		h, g := newPackHarness(t, class)
		g.sim.life = 45
		snap, _ := g.snap()
		if a := h.f.Safety(snap); a != DrinkLife {
			t.Fatalf("class %v: 45 percent, safety %v, want DrinkLife", class, a)
		}
		if err := h.f.Act(t.Context(), DrinkLife); err != nil || !g.gone {
			t.Errorf("class %v: act err %v gone %v", class, err, g.gone)
		}
		h2, g2 := newPackHarness(t, class)
		h2.f.e.Tune.Combat.PackDrinkPct = 0
		g2.sim.life = 45
		snap, _ = g2.snap()
		if a := h2.f.Safety(snap); a == DrinkLife {
			t.Errorf("class %v: knob 0 still asks for a pack drink", class)
		}
	}
}

// A click that does nothing fails with an error and backs off, so the next tick does not reopen the panel.
func TestPackDrinkFailureBacksOff(t *testing.T) {
	h, g := newPackHarness(t, d2.Amazon)
	g.ignores = 99
	snap, _ := g.snap()
	if a := h.f.Safety(snap); a != DrinkLife {
		t.Fatalf("safety %v", a)
	}
	if err := h.f.Act(t.Context(), DrinkLife); err == nil {
		t.Fatal("want an error from an ignored click")
	}
	if a := h.f.Safety(snap); a == DrinkLife {
		t.Error("no backoff after a failed pack drink")
	}
}

// With a scroll in the pack the portal comes first, and the pack potion is drunk before the cast (drinkIfDue).
func TestPackDrinkBeforePortalCast(t *testing.T) {
	h, g := newPackHarness(t, d2.Amazon)
	h.f.Portal = nil
	g.keepPortal = true
	scroll := d2.Unit{Type: d2.TypeItem, Class: itTSC, ID: 77, Item: &d2.Item{Where: d2.ContInventory, GX: 6, GY: 1}}
	inner := g.snap
	h.f.snapFn = func() (*d2.Snapshot, error) {
		s, _ := inner()
		s.Inventory.Items = append(s.Inventory.Items, scroll)
		return s, nil
	}
	_ = h.f.openPortal(t.Context())
	if !g.gone {
		t.Errorf("pack potion not drunk before the cast: clicks %v", g.clicks)
	}
}

// Review G3: a bought antidote has no belt column and sits in the pack; Antidote drinks it from there and AntidotesHeld
// counts it (Antidotes stays the belt count). Amazon (the harness default) and Sorceress.
func TestAntidoteDrunkFromPack(t *testing.T) {
	const itAnti = 9100
	for _, class := range []d2.Class{d2.Amazon, d2.Sorceress} {
		h, g := newPackHarness(t, class)
		h.f.cat.(MapCatalog).Items[itAnti] = ItemClass{Potion: PotionAntidote, Tier: 1}
		h.f.snapFn = func() (*d2.Snapshot, error) {
			s, err := g.snap()
			for i := range s.Inventory.Items {
				if s.Inventory.Items[i].ID == 88 {
					s.Inventory.Items[i].Class = itAnti
				}
			}
			return s, err
		}
		snap, _ := h.f.snapFn()
		if h.f.Antidotes(snap) != 0 || h.f.AntidotesHeld(snap) != 1 {
			t.Fatalf("class %v: belt %d held %d", class, h.f.Antidotes(snap), h.f.AntidotesHeld(snap))
		}
		if err := h.f.Antidote(t.Context()); err != nil {
			t.Fatalf("class %v: %v", class, err)
		}
		if !g.gone || len(g.clicks) != 1 || g.open {
			t.Errorf("class %v: gone %v clicks %v open %v", class, g.gone, g.clicks, g.open)
		}
		if err := h.f.Antidote(t.Context()); !errors.Is(err, ErrNoPotion) {
			t.Errorf("class %v: second drink %v, want ErrNoPotion", class, err)
		}
	}
}

// refillGame fakes a pack of healing potions in one row: a shift-left click on a potion cell while the panel is open moves
// that potion into the belt (up to beltRoom), a right click drinks it.
type refillGame struct {
	*sim
	open     bool
	ids      []uint32
	beltRoom int
	shifts   int
	rights   int
	cells    map[input.Screen]uint32
	portal   bool
}

func (g *refillGame) Key(name string) error {
	if name == "i" {
		g.open = !g.open
	}
	return nil
}
func (g *refillGame) CloseAll() error          { g.open = false; return nil }
func (g *refillGame) MoveMouse(x, y int) error { return nil }
func (g *refillGame) Click(b input.Button, x, y int, m ...input.Mod) error {
	id, ok := g.cells[input.Screen{X: x, Y: y}]
	if !g.open || !ok {
		return nil
	}
	for i, p := range g.ids {
		if p != id {
			continue
		}
		switch {
		case b == input.Left && len(m) == 1 && m[0] == input.ModShift:
			g.shifts++
			if g.beltRoom > 0 {
				g.beltRoom--
				g.ids = append(g.ids[:i], g.ids[i+1:]...)
				g.sim.stock(itHP1, 0, 1)
			}
		case b == input.Right:
			g.rights++
			g.ids = append(g.ids[:i], g.ids[i+1:]...)
			g.sim.life = g.sim.maxL
		}
		return nil
	}
	return nil
}
func (g *refillGame) snap() (*d2.Snapshot, error) {
	s, _ := g.sim.snapshot()
	if g.open {
		s.UI[d2.UIInventory] = 1
	}
	s.Screen = d2.Point{X: 800, Y: 600}
	var keep []d2.Unit
	for _, u := range s.Inventory.Items {
		if g.portal || u.Class != itTSC && u.Class != itTome {
			keep = append(keep, u)
		}
	}
	s.Inventory.Items = keep
	for _, id := range g.ids {
		s.Inventory.Items = append(s.Inventory.Items, d2.Unit{Type: d2.TypeItem, Class: itHP1, ID: id, Item: &d2.Item{Where: d2.ContInventory, GX: int(id) - 90, GY: 1}})
	}
	return s, nil
}

func newRefillHarness(t *testing.T, class d2.Class, packN, beltRoom int) (*harness, *refillGame) {
	h := newHarness(t)
	h.s.class = class
	g := &refillGame{sim: h.s, beltRoom: beltRoom, cells: map[input.Screen]uint32{}}
	grid := panel.Grid{Name: "inventory", Cols: 10, Rows: 4, Left: 497, Top: 375, CellW: 29, CellH: 29}
	for i := 0; i < packN; i++ {
		id := uint32(90 + i)
		g.ids = append(g.ids, id)
		g.cells[input.Screen{X: grid.Left + i*29 + 14, Y: grid.Top + 29 + 14}] = id
	}
	h.f.e.In = g
	h.f.snapFn = g.snap
	h.f.gridFn = func(*d2.Snapshot) (panel.Grid, error) { return grid, nil }
	h.f.Portal = nil
	h.s.life = 40
	h.s.addMon(10, clsFallen, 104, 100, 500, 0, 0)
	return h, g
}

// Card potgrade: an empty healing belt and a pack of five potions: one panel visit shift-clicks combat.fightRefillN (4) of
// them into the belt and drinks nothing; the next tick drinks from the belt. Amazon and Sorceress.
func TestFightRefillMovesSeveral(t *testing.T) {
	for _, class := range []d2.Class{d2.Amazon, d2.Sorceress} {
		h, g := newRefillHarness(t, class, 5, 9)
		snap, _ := g.snap()
		if a := h.f.Safety(snap); a != DrinkLife {
			t.Fatalf("class %v: safety %v", class, a)
		}
		if err := h.f.Act(t.Context(), DrinkLife); err != nil {
			t.Fatalf("class %v: %v", class, err)
		}
		if g.shifts != 4 || g.rights != 0 || len(g.ids) != 1 || g.open {
			t.Errorf("class %v: shifts %d rights %d pack %d open %v", class, g.shifts, g.rights, len(g.ids), g.open)
		}
		snap, _ = g.snap()
		if err := h.f.Act(t.Context(), DrinkLife); err != nil || g.rights != 0 || g.sim.life != 40 && g.sim.life == g.sim.maxL {
			t.Errorf("class %v: belt drink err %v rights %d", class, err, g.rights)
		}
	}
}

// A full belt moves nothing: the visit falls back to drinking one from the pack. Knob 0 keeps the old single drink.
func TestFightRefillFallbacks(t *testing.T) {
	h, g := newRefillHarness(t, d2.Amazon, 3, 0)
	if err := h.f.Act(t.Context(), DrinkLife); err != nil || g.shifts != 1 || g.rights != 1 {
		t.Errorf("full belt: err %v shifts %d rights %d", err, g.shifts, g.rights)
	}
	h2, g2 := newRefillHarness(t, d2.Sorceress, 3, 9)
	h2.f.e.Tune.Combat.FightRefillN = 0
	if err := h2.f.Act(t.Context(), DrinkLife); err != nil || g2.shifts != 0 || g2.rights != 1 {
		t.Errorf("knob 0: err %v shifts %d rights %d", err, g2.shifts, g2.rights)
	}
}

// Card potgrade: with a portal scroll Decide answers TownPortal below the drink line when the belt has no healing (the
// pack was never reached in the bossarena logs); two or more pack potions turn that into the belt refill, one potion
// keeps the portal, and knob 0 restores the old answer. Amazon and Sorceress.
func TestFightRefillOverridesTownPortal(t *testing.T) {
	for _, class := range []d2.Class{d2.Amazon, d2.Sorceress} {
		for _, c := range []struct {
			pack, knob int
			want       SafetyAction
		}{{3, 4, DrinkLife}, {1, 4, TownPortal}, {3, 0, TownPortal}} {
			h, g := newRefillHarness(t, class, c.pack, 9)
			g.portal = true
			h.f.e.Tune.Combat.FightRefillN = c.knob
			snap, _ := g.snap()
			if a := h.f.Safety(snap); a != c.want {
				t.Errorf("class %v pack %d knob %d: safety %v, want %v", class, c.pack, c.knob, a, c.want)
			}
		}
	}
}

// Card potgrade (V, bot logs): the belt runs dry while a Minor Healing is still working above combat.potionEmergencyPct,
// where HealReady is false and nothing asked for a drink: the refill must not wait for it. Amazon and Sorceress.
func TestFightRefillDuringHealEffect(t *testing.T) {
	for _, class := range []d2.Class{d2.Amazon, d2.Sorceress} {
		h, g := newRefillHarness(t, class, 4, 9)
		h.f.noteDrunk(PotionHealing, 1, class)
		g.sim.life = 40 // over potionEmergencyPct (30), under packDrinkPct (55)
		snap, _ := g.snap()
		if a := h.f.Safety(snap); a != DrinkLife {
			t.Fatalf("class %v: safety %v, want DrinkLife", class, a)
		}
		if err := h.f.Act(t.Context(), DrinkLife); err != nil || g.shifts != 4 || g.rights != 0 {
			t.Errorf("class %v: err %v shifts %d rights %d", class, err, g.shifts, g.rights)
		}
	}
}
