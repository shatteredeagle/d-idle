package combat

import (
	"context"
	"errors"
	"strconv"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/town/panel"
)

// Pack drink (docs/beltfix.md): the belt holds no healing or rejuvenation potion, life is under combat.drinkRejuvPct and the
// pack holds one. In D2 a right click on a potion in the open inventory drinks it (S, docs/research/belt-trace.md Q3 table
// "right on a pack potion = use"; the portal scroll uses the same click here, V live). The panel has to be opened and
// closed around it, so this is the fallback for an empty belt, never the normal drink: about 100 ms hover, up to 900 ms
// for the effect, plus the panel opening (waitUI). Not verified live on d2d (U).

// packDrinkBackoff keeps a failed pack drink from re-firing every tick.
const packDrinkBackoff = 3 * time.Second

// packPotion is the pack potion to drink in an emergency: a rejuvenation first when kind is rejuvenation, else the
// strongest healing potion (an emergency takes the strongest, like the belt rule).
func (f *Fighter) packPotion(snap *d2.Snapshot, kind PotionKind) *d2.Unit {
	if snap == nil || snap.Inventory == nil {
		return nil
	}
	var best *d2.Unit
	bestTier := -1
	for i := range snap.Inventory.Items {
		u := &snap.Inventory.Items[i]
		if u.Item == nil || u.Item.Where != d2.ContInventory {
			continue
		}
		c := f.cat.Item(u.Class)
		if c.Potion == kind && c.Tier > bestTier {
			best, bestTier = u, c.Tier
		}
	}
	return best
}

// packDrinkLine is the life percent below which the pack is drunk: combat.packDrinkPct, or combat.drinkRejuvPct when it is 0.
func packDrinkLine(t env.CombatTuning) int {
	if t.PackDrinkPct > 0 {
		return t.PackDrinkPct
	}
	return t.DrinkRejuvPct
}

// packDrinkWanted says whether Safety should ask for a healing drink although the belt has none: in a fight, below
// the rejuvenation line, with a pack potion, not backed off. The chicken line stays above it (decideBase runs first).
func (f *Fighter) packDrinkWanted(snap *d2.Snapshot, in SafetyInput) bool {
	if in.InTown || !in.InFight || !in.HealReady || in.Belt.Count(PotionHealing)+in.Belt.Count(PotionRejuv) > 0 {
		return false
	}
	if pct(in.Life, in.Max) >= packDrinkLine(in.Tune) {
		return false
	}
	f.diagMu.Lock()
	backed := f.now().Before(f.packDrinkBackoff)
	f.diagMu.Unlock()
	return !backed && (f.packPotion(snap, PotionHealing) != nil || f.packPotion(snap, PotionRejuv) != nil)
}

// drinkFromPack opens the inventory, right-clicks the strongest pack potion of the kind and checks it is gone.
func (f *Fighter) drinkFromPack(ctx context.Context, snap *d2.Snapshot, kind PotionKind) (err error) {
	it := f.packPotion(snap, kind)
	if kind == PotionHealing && it == nil {
		kind = PotionRejuv
		it = f.packPotion(snap, kind)
	}
	if it == nil {
		return ErrNoPotion
	}
	defer func() {
		if err != nil {
			f.diagMu.Lock()
			f.packDrinkBackoff = f.now().Add(packDrinkBackoff)
			f.diagMu.Unlock()
		}
	}()
	grid, err := f.inventoryGrid(snap)
	if err != nil {
		return err
	}
	if err := f.openPack(ctx, snap); err != nil {
		return err
	}
	defer f.e.In.CloseAll()
	if err := f.clickPackItem(ctx, grid, it, input.Right, 100*time.Millisecond); err != nil {
		return err
	}
	for i := 0; i < 6; i++ {
		if err := f.sleep(ctx, 150*time.Millisecond); err != nil {
			return err
		}
		s, e := f.snapFn()
		if e != nil || s == nil || s.Inventory == nil {
			continue
		}
		if !packHas(s, it.ID) {
			if snap.Player != nil {
				f.noteDrunk(kind, f.cat.Item(it.Class).Tier, snap.Player.Class)
			} else {
				f.noteDrunk(kind, 0, 0)
			}
			f.info("potion: pack drink", "kind", kind.String(), "tier", f.cat.Item(it.Class).Tier, "life", snap.Player.Life, "max", snap.Player.MaxLife)
			act := DrinkLife
			if kind == PotionRejuv {
				act = DrinkRejuv
			}
			f.logDrank(ctx, act, kind, snap.Player, "pack")
			f.emit(goals.Event{Type: goals.EvPotion, Potion: kind.String(),
				Message: "Drank a " + kind.String() + " potion from the pack at " + strconv.Itoa(pct(snap.Player.Life, snap.Player.MaxLife)) + "% life"})
			return nil
		}
	}
	return errors.New("combat: the pack potion was not used after the click")
}

func packHas(s *d2.Snapshot, id uint32) bool {
	for i := range s.Inventory.Items {
		if u := &s.Inventory.Items[i]; u.ID == id && u.Item != nil && u.Item.Where == d2.ContInventory {
			return true
		}
	}
	return false
}

// packPotionCount is how many pack potions of the kind the snapshot holds.
func (f *Fighter) packPotionCount(snap *d2.Snapshot, kind PotionKind) int {
	n := 0
	for i := range snap.Inventory.Items {
		u := &snap.Inventory.Items[i]
		if u.Item != nil && u.Item.Where == d2.ContInventory && f.cat.Item(u.Class).Potion == kind {
			n++
		}
	}
	return n
}

// refillBelt moves up to combat.fightRefillN pack potions of the kind into the belt with shift-clicks in the one open
// panel visit (card potgrade): the belt then drinks by hotkey, where each pack drink costs a visit. It stops at the first
// click that moves nothing (belt full for the kind; S: docs/research/belt-trace.md) and reports how many moved. The
// panel is open when it runs; it returns 0 (nothing done, caller drinks one) with fewer than two potions in the pack.
func (f *Fighter) refillBelt(ctx context.Context, snap *d2.Snapshot, grid panel.Grid, kind PotionKind) int {
	max := f.tune().FightRefillN
	if max <= 0 || f.packPotionCount(snap, kind) < 2 {
		return 0
	}
	moved := 0
	cur := snap
	for moved < max {
		it := f.packPotion(cur, kind)
		if it == nil || (moved > 0 && f.packPotionCount(cur, kind) < 1) {
			break
		}
		if f.clickPackItem(ctx, grid, it, input.Left, 60*time.Millisecond, input.ModShift) != nil {
			break
		}
		ok := false
		for i := 0; i < 3 && !ok; i++ {
			if f.sleep(ctx, 100*time.Millisecond) != nil {
				return moved
			}
			s, e := f.snapFn()
			if e != nil || s == nil || s.Inventory == nil {
				continue
			}
			if !packHas(s, it.ID) {
				ok, cur = true, s
			}
		}
		if !ok {
			break
		}
		moved++
	}
	return moved
}

// refillWanted says a fight with an empty healing belt and two or more healing potions in the pack may spend one panel
// visit on refilling the belt (combat.fightRefillN > 0). It does not wait for HealReady: a Minor Healing still working
// above combat.potionEmergencyPct holds the next drink back (healAllowed), which is exactly when the belt runs dry (V, bot
// logs: chicken at 27 to 29 percent with the belt empty and 11 potions in the pack).
func (f *Fighter) refillWanted(snap *d2.Snapshot, in SafetyInput) bool {
	return in.InFight && f.refillOK(snap, in.Belt)
}

// refillOK is refillWanted without the fight test (drinkMode already follows a decision): knob on, not in town, no
// healing or rejuvenation in the belt, life under the pack drink line, no backoff, two or more pack potions.
func (f *Fighter) refillOK(snap *d2.Snapshot, belt Belt) bool {
	if snap == nil || snap.Inventory == nil || snap.Player == nil || snap.Player.InTown() || f.tune().FightRefillN <= 0 {
		return false
	}
	if belt.Count(PotionHealing)+belt.Count(PotionRejuv) > 0 || pct(snap.Player.Life, snap.Player.MaxLife) >= packDrinkLine(f.tune()) {
		return false
	}
	f.diagMu.Lock()
	backed := f.now().Before(f.packDrinkBackoff)
	f.diagMu.Unlock()
	return !backed && f.packPotionCount(snap, PotionHealing) >= 2
}

// refillVisit opens the inventory, moves pack potions into the belt (refillBelt) and closes it. It reports how many moved;
// a visit that moved none backs off like a failed pack drink.
func (f *Fighter) refillVisit(ctx context.Context, snap *d2.Snapshot, kind PotionKind) int {
	grid, err := f.inventoryGrid(snap)
	if err != nil {
		return 0
	}
	if f.openPack(ctx, snap) != nil {
		return 0
	}
	defer f.e.In.CloseAll()
	n := f.refillBelt(ctx, snap, grid, kind)
	if n == 0 {
		f.diagMu.Lock()
		f.packDrinkBackoff = f.now().Add(packDrinkBackoff)
		f.diagMu.Unlock()
		return 0
	}
	f.info("potion: in-fight belt refill", "kind", kind.String(), "moved", n, "life", snap.Player.Life, "max", snap.Player.MaxLife)
	return n
}

// openPack opens the inventory panel unless it is open.
func (f *Fighter) openPack(ctx context.Context, snap *d2.Snapshot) error {
	if snap.UI.Open(d2.UIInventory) {
		return nil
	}
	if err := f.e.In.Key("i"); err != nil {
		return err
	}
	if !f.waitUI(ctx, d2.UIInventory) {
		return errors.New("combat: inventory panel did not open for the pack potion")
	}
	return nil
}

// clickPackItem hovers a pack item, waits for the hover and clicks it with the button and modifiers.
func (f *Fighter) clickPackItem(ctx context.Context, grid panel.Grid, it *d2.Unit, b input.Button, hover time.Duration, mods ...input.Mod) error {
	w, h := f.itemSize(it.Class)
	c := grid.ItemCenter(it.Item.GX, it.Item.GY, w, h)
	if err := f.e.In.MoveMouse(c.X, c.Y); err != nil {
		return err
	}
	if err := f.sleep(ctx, hover); err != nil {
		return err
	}
	return f.e.In.Click(b, c.X, c.Y, mods...)
}
