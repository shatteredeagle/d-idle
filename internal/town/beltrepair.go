package town

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/town/belt"
	"d2lod-bot/internal/town/hand"
	"d2lod-bot/internal/town/panel"
)

// maxRepairColumns bounds the columns one FillBelt call empties (a chore step, not an overhaul).
const maxRepairColumns = 2

// beltRepair says which kind lacks a belt column (the plan has room for it, the pack holds some, and PlaceFor finds no
// box) and which belt boxes of another kind to empty for it (belt.Surplus). Healing first; a healing column above the plan is given up for mana (belt.Surplus). ok is false when the layout is
// fine or has nothing to give. Pure: NeedsBeltFill and FillBelt share it.
func (t *Town) beltRepair(s *d2.Snapshot) (starved belt.Kind, boxes []int, from belt.Kind, ok bool) {
	if s == nil || s.Inventory == nil || s.Player == nil || !s.Player.InTown() {
		return
	}
	band := t.plan(s.Player)
	st := belt.Read(t.e.Data, s.Inventory)
	placed := belt.PlacedItems(t.e.Data, s.Inventory)
	for _, k := range []belt.Kind{belt.HP, belt.RV, belt.MP} {
		if band.Capacity(k, st.Slots)-st.Count[k] <= 0 || belt.PackCount(t.e.Data, s.Inventory, k) == 0 {
			continue
		}
		if boxes, from, ok = belt.Surplus(st.Slots, placed, k, band); ok {
			return k, boxes, from, true
		}
	}
	return
}

// logOverPlan writes one line the first time a kind holds more belt columns than the plan (game-placed potions can do
// it, PlaceFor only stops our own fills): column kinds, plan, pack counts. The source of the potions is U, the next arm reads it here.
func (t *Town) logOverPlan(s *d2.Snapshot) {
	if t.overPlanLogged || s == nil || s.Inventory == nil || s.Player == nil {
		return
	}
	band := t.plan(s.Player)
	st := belt.Read(t.e.Data, s.Inventory)
	cols, over := belt.ColumnKinds(st.Slots, belt.PlacedItems(t.e.Data, s.Inventory), band)
	if over == belt.None {
		return
	}
	t.overPlanLogged = true
	t.e.Log.Info(fmt.Sprintf("belt over plan: %s holds more columns than planned (columns %v, plan %v, slots=%d, pack hp=%d mp=%d, source unknown)",
		over, cols, band.Cols, st.Slots, belt.PackCount(t.e.Data, s.Inventory, belt.HP), belt.PackCount(t.e.Data, s.Inventory, belt.MP)))
}

// repairBelt empties the surplus columns found by beltRepair, one potion at a time from the top of the column, into the
// pack (the pack must be open). It only touches potions in the belt, never equipment, and only in town. Logs
// `belt layout` with the state before it acts. Returns how many potions it moved.
func (t *Town) repairBelt(ctx context.Context, lay *panel.Layout, rep *BeltFillReport) int {
	moved := 0
	for col := 0; col < maxRepairColumns; col++ {
		s, err := t.current()
		if err != nil {
			return moved
		}
		starved, boxes, from, ok := t.beltRepair(s)
		if !ok {
			return moved
		}
		st := belt.Read(t.e.Data, s.Inventory)
		t.e.Log.Info(fmt.Sprintf("belt layout: violated, no column for %s (belt hp=%d mp=%d rv=%d slots=%d, pack %s=%d), emptying %d %s potions",
			starved, st.Count[belt.HP], st.Count[belt.MP], st.Count[belt.RV], st.Slots, starved, belt.PackCount(t.e.Data, s.Inventory, starved), len(boxes), from),
			"boxes", fmt.Sprint(boxes))
		if bd, ok := t.h.E.In.(beltDrinker); ok && len(boxes) > 0 {
			// d2d: a click on the belt rectangle lifts the worn belt, no verb lifts a potion (V lab run
			// level.fresh-andariel-sorc-a seed 2712; V logs of three Sorceress arms 2026-12-21, every repair failed that way and
			// the caster never got a mana column). Drink the surplus column empty instead: it is the cheapest grade of an
			// over-plan column. Whether the game drinks at full life is U live; the re-read below ends the loop if it did not.
			n, err := t.drinkColumn(ctx, bd, boxes[0]%belt.Columns, len(boxes))
			moved += n
			rep.Repaired += n
			if err != nil {
				t.e.Log.Warn("belt layout: could not drink a surplus column out", "column", boxes[0]%belt.Columns, "err", err)
				return moved
			}
			continue
		}
		for _, box := range boxes {
			if ctx.Err() != nil {
				return moved
			}
			u, found := beltUnitAt(s.Inventory, box)
			if !found {
				continue
			}
			if err := t.beltToPack(ctx, lay, u, st.Slots); err != nil {
				t.e.Log.Warn("belt layout: could not move a potion out", "item", t.nameOf(u), "box", box, "err", err)
				return moved
			}
			moved++
			rep.Repaired++
			if s, err = t.current(); err != nil {
				return moved
			}
		}
	}
	return moved
}

// beltDrinker is an input that drinks the front potion of a belt column (d2d: "cmd belt N", the verb the fight uses).
type beltDrinker interface {
	BeltDrink(col int) error
}

// drinkColumn drinks up to n potions of belt column col and checks after each that the column lost one. Returns how many went.
func (t *Town) drinkColumn(ctx context.Context, bd beltDrinker, col, n int) (int, error) {
	done := 0
	for ; done < n; done++ {
		s, err := t.current()
		if err != nil {
			return done, err
		}
		before := beltColumnLen(s.Inventory, col)
		if before == 0 {
			return done, nil
		}
		if err := bd.BeltDrink(col); err != nil {
			return done, err
		}
		_, ok, err := t.h.Wait(ctx, t.uiTimeout(), func(s *d2.Snapshot) bool { return beltColumnLen(s.Inventory, col) < before })
		if err != nil {
			return done, err
		}
		if !ok {
			return done, fmt.Errorf("town: belt column %d did not lose a potion after the drink", col)
		}
	}
	return done, nil
}

func beltColumnLen(inv *d2.Inventory, col int) int {
	n := 0
	for _, u := range inv.Container(d2.ContBelt) {
		if u.Item != nil && (u.Item.GY*belt.Columns+u.Item.GX)%belt.Columns == col {
			n++
		}
	}
	return n
}

func beltUnitAt(inv *d2.Inventory, box int) (d2.Unit, bool) {
	for _, u := range inv.Container(d2.ContBelt) {
		if u.Item != nil && u.Item.GY*belt.Columns+u.Item.GX == box {
			return u, true
		}
	}
	return d2.Unit{}, false
}

// beltToPack takes one potion out of its belt box into the first free pack cell: a click on the box and a put in the pack
// (V live on the M4 lab, card beltgrade: the item verb refuses a belt item, "place: not in a grid", and Move means pack and stash) (U for d2d: does a left click on a belt box lift the potion; game.exe does).
func (t *Town) beltToPack(ctx context.Context, lay *panel.Layout, u d2.Unit, slots int) error {
	if t.beltLifts {
		return fmt.Errorf("%w: a belt box click already lifted the worn belt this game, not trying for %s", hand.ErrCursor, t.nameOf(u))
	}
	box := u.Item.GY*belt.Columns + u.Item.GX
	p, err := t.beltBoxPoint(lay, box, slots)
	if err != nil {
		return err
	}
	var wornBelt uint32
	if s, err := t.current(); err == nil && s.Inventory != nil {
		if w := s.Inventory.Equipped(d2.BodyBelt); w != nil {
			wornBelt = w.ID
		}
	}
	click := func() error { return t.h.E.In.Click(input.Left, p.X, p.Y) } // the box click; also puts a lifted belt back
	if err := click(); err != nil {
		return err
	}
	if s, ok, err := t.h.Wait(ctx, t.uiTimeout(), func(s *d2.Snapshot) bool {
		return s.Inventory.Cursor != nil && (s.Inventory.Cursor.ID == u.ID || wornBelt != 0 && s.Inventory.Cursor.ID == wornBelt)
	}); err != nil {
		return err
	} else if !ok || s.Inventory.Cursor.ID != u.ID {
		if ok {
			// The rectangle is the paper-doll belt slot (inventory.txt "belt"): in d2d the click lifts the worn belt, not a potion
			// (V lab run level.fresh-andariel-sorc-a seed 2712, 2026-12-07: the Sash went to the cursor, the pack was full, the
			// cursor could not be cleared and the hero lost its belt and could not use a waypoint). Put it straight back.
			t.e.Log.Warn("belt box click lifted the worn belt; putting it back", "box", box)
			t.beltLifts = true // the rectangle is the same for every box: later chores skip the click instead of lifting the belt again
			if err := click(); err != nil {
				return err
			}
			if _, back, err := t.h.Wait(ctx, t.uiTimeout(), func(s *d2.Snapshot) bool {
				w := s.Inventory.Equipped(d2.BodyBelt)
				return s.Inventory.Cursor == nil && w != nil && w.ID == wornBelt
			}); err != nil {
				return err
			} else if !back {
				return fmt.Errorf("%w: belt box %d lifted the worn belt and it did not go back", hand.ErrCursor, box)
			}
		}
		return fmt.Errorf("%w: belt box %d did not lift %s", hand.ErrCursor, box, t.nameOf(u))
	}
	if err := t.h.ClearCursor(ctx); err != nil {
		return err
	}
	cur, err := t.current()
	if err != nil {
		return err
	}
	if it, ok := hand.Find(cur.Inventory, u.ID); !ok || it.Item == nil || it.Item.Where != d2.ContInventory {
		return fmt.Errorf("town: %s is not in the pack after the move", t.nameOf(u))
	}
	return nil
}

// beltBoxPoint is the click point of belt box `box`. Today (town.beltStripClick 0) it is a cell of the paper-doll belt slot
// rectangle, which is the worn belt's body slot (V read, game.exe). With the knob on, a bottom-row box is the HUD strip box
// from belts.txt (panel.BeltBox); an upper-row box (needs the belt popup) or a worn belt without a belts.txt row keeps the
// old point, logged.
func (t *Town) beltBoxPoint(lay *panel.Layout, box, slots int) (panel.Pt, error) {
	if t.tune().BeltStripClick != 0 {
		var bl *data.Belt
		if s, e := t.current(); e == nil && s.Inventory != nil {
			if w := s.Inventory.Equipped(d2.BodyBelt); w != nil {
				bl = t.e.Data.BeltByIndex(t.base(*w).BeltIndex)
			}
		}
		pt, e := panel.BeltBox(bl, lay.Screen, box)
		if e == nil {
			return pt, nil
		}
		t.e.Log.Warn("belt strip click unavailable, using the belt slot rectangle", "box", box, "err", e)
	}
	slot, ok := lay.Slots["belt"]
	if !ok {
		return panel.Pt{}, fmt.Errorf("town: no belt slot in the layout")
	}
	rows := max(slots/belt.Columns, 1)
	cw, ch := (slot.R-slot.L)/belt.Columns, (slot.B-slot.T)/rows
	return panel.Pt{X: slot.L + box%belt.Columns*cw + cw/2, Y: slot.B - box/belt.Columns*ch - ch/2}, nil
}

// beltUpgrade lists the belt potions to swap for a better grade of the same kind that sits in the pack (beltgrade: Minor
// Healing filled the belt while Light Healing drops stayed in the pack and the hero chickened with a belt of weak
// potions). Healing and mana only (rejuvenation is already best-first), only in town, only grades the plan band allows,
// the weakest belt potions first, at most BeltUpgradeMax. Each pair is belt grade < pack grade, so after the swap the
// fill puts the better grade into the freed boxes and nothing is left to swap: it converges. Pure.
func (t *Town) beltUpgrade(s *d2.Snapshot) []d2.Unit {
	up := t.beltUpgradeWanted(s)
	if !t.cannotLiftBeltPotion() {
		return up
	}
	// potionpackbelt: no lift here, but the front potion of a column can be drunk (belt drink verb), which frees its box for
	// the better pack grade. Only column fronts qualify: a drink takes the lowest box, not a chosen one.
	return slices.DeleteFunc(up, func(u d2.Unit) bool { return !beltColumnFront(s.Inventory, u) })
}

// beltColumnFront reports whether u sits in the lowest occupied box of its belt column (what the belt hotkey drinks).
func beltColumnFront(inv *d2.Inventory, u d2.Unit) bool {
	box := u.Item.GY*belt.Columns + u.Item.GX
	for _, o := range inv.Container(d2.ContBelt) {
		if o.Item == nil {
			continue
		}
		if ob := o.Item.GY*belt.Columns + o.Item.GX; ob%belt.Columns == box%belt.Columns && ob < box {
			return false
		}
	}
	return true
}

// cannotLiftBeltPotion is true for the d2d input: it has a belt drink but no way to lift a chosen belt potion (a click on
// the belt rectangle lifts the worn belt; V logs of the 2026-12-21 arms, "belt grade: could not move a potion out"). A
// grade swap would have to drink the front of a column, which is not the potion chosen and costs a potion at full life,
// so the swap is skipped there; the fill still puts the best grade into every free box.
func (t *Town) cannotLiftBeltPotion() bool {
	_, ok := t.h.E.In.(beltDrinker)
	return ok
}

// beltUpgradeWanted is beltUpgrade without the input check: what the swap would do on a backend that can lift a potion.
func (t *Town) beltUpgradeWanted(s *d2.Snapshot) []d2.Unit {
	if s == nil || s.Inventory == nil || s.Player == nil || !s.Player.InTown() || t.tune().BeltUpgradeMax <= 0 {
		return nil
	}
	band := t.plan(s.Player)
	var out []d2.Unit
	for _, k := range []belt.Kind{belt.HP, belt.MP} {
		var inBelt, inPack []d2.Unit
		for _, u := range s.Inventory.Container(d2.ContBelt) {
			if u.Item != nil && belt.PotionKind(t.base(u)) == k {
				inBelt = append(inBelt, u)
			}
		}
		for _, u := range s.Inventory.Container(d2.ContInventory) {
			if belt.PotionKind(t.base(u)) == k && belt.Tier(t.base(u)) <= band.MaxTier(k) {
				inPack = append(inPack, u)
			}
		}
		room := band.Capacity(k, belt.Read(t.e.Data, s.Inventory).Slots) - len(inBelt)
		if room < 0 {
			continue // over the plan: a swapped-out potion would not come back, so the belt would end up thinner
		}
		sort.SliceStable(inBelt, func(i, j int) bool { return belt.Tier(t.base(inBelt[i])) < belt.Tier(t.base(inBelt[j])) })
		sort.SliceStable(inPack, func(i, j int) bool { return belt.Tier(t.base(inPack[i])) > belt.Tier(t.base(inPack[j])) })
		// the fill puts the best `room` pack potions into free boxes without any swap; only the ones beyond that need one
		for i := 0; i < len(inBelt) && room+i < len(inPack) && len(out) < t.tune().BeltUpgradeMax; i++ {
			if belt.Tier(t.base(inBelt[i])) >= belt.Tier(t.base(inPack[room+i])) {
				break
			}
			if t.beltLifts {
				continue
			}
			out = append(out, inBelt[i])
		}
		// ORDER: the hotkey drinks the lowest box of a column, so a weaker potion below a better one is drunk first. Pull
		// such a front potion out; the fill puts it back on top of the column (the lowest FREE box). Each potion at most once,
		// so a backend whose belt does not close the gap cannot loop (t.pulled).
		for _, u := range inBelt {
			if len(out) >= t.tune().BeltUpgradeMax || slices.ContainsFunc(out, func(o d2.Unit) bool { return o.ID == u.ID }) || t.pulled[u.ID] {
				continue
			}
			if beltHasBetterAbove(t, inBelt, u) {
				out = append(out, u)
			}
		}
	}
	return out
}

// beltHasBetterAbove reports a potion of a better grade in the same belt column, in a higher box than u.
func beltHasBetterAbove(t *Town, same []d2.Unit, u d2.Unit) bool {
	box := u.Item.GY*belt.Columns + u.Item.GX
	for _, o := range same {
		ob := o.Item.GY*belt.Columns + o.Item.GX
		if ob%belt.Columns == box%belt.Columns && ob > box && belt.Tier(t.base(o)) > belt.Tier(t.base(u)) {
			return true
		}
	}
	return false
}

// upgradeBelt moves the potions beltUpgrade chose out to the pack (the pack must be open); the fill that follows puts the
// better grade in, best first. Returns how many it moved.
func (t *Town) upgradeBelt(ctx context.Context, lay *panel.Layout, up []d2.Unit, rep *BeltFillReport) int {
	moved := 0
	s, err := t.current()
	if err != nil {
		return 0
	}
	slots := belt.Read(t.e.Data, s.Inventory).Slots
	if bd, ok := t.h.E.In.(beltDrinker); ok {
		return t.drinkUpgrade(ctx, bd, up, rep)
	}
	t.e.Log.Info(fmt.Sprintf("belt grade: swapping %d belt potions for a better grade from the pack", len(up)), "slots", slots)
	for _, u := range up {
		if ctx.Err() != nil {
			break
		}
		if t.pulled == nil {
			t.pulled = map[uint32]bool{}
		}
		t.pulled[u.ID] = true
		if err := t.beltToPack(ctx, lay, u, slots); err != nil {
			t.e.Log.Warn("belt grade: could not move a potion out", "item", t.nameOf(u), "err", err)
			break
		}
		moved++
		rep.Repaired++
	}
	return moved
}

// drinkUpgrade is upgradeBelt for an input that cannot lift a belt potion (d2d): it drinks the weak front potion of the
// column, re-reads and repeats while a better pack grade still has no free box, at most BeltUpgradeMax drinks in all and
// each potion once (t.pulled). The fill that follows puts the better grade into the freed boxes. A Minor potion drunk at
// full life costs a few gold; the stronger grade is the point (docs/probes/potiontier-study-2026-12-23.md).
func (t *Town) drinkUpgrade(ctx context.Context, bd beltDrinker, up []d2.Unit, rep *BeltFillReport) int {
	moved := 0
	for len(up) > 0 && moved < t.tune().BeltUpgradeMax && ctx.Err() == nil {
		if t.pulled == nil {
			t.pulled = map[uint32]bool{}
		}
		u := up[0]
		if t.pulled[u.ID] {
			break
		}
		t.pulled[u.ID] = true
		t.e.Log.Info("belt grade: drinking a weak belt potion for a better pack grade", "item", t.nameOf(u))
		n, err := t.drinkColumn(ctx, bd, (u.Item.GY*belt.Columns+u.Item.GX)%belt.Columns, 1)
		moved += n
		rep.Repaired += n
		if err != nil {
			t.e.Log.Warn("belt grade: could not drink a potion out", "item", t.nameOf(u), "err", err)
			break
		}
		s, err := t.current()
		if err != nil {
			break
		}
		up = t.beltUpgrade(s)
	}
	return moved
}
