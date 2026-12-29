package town

import (
	"context"
	"errors"
	"fmt"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/town/panel"
)

// Ammo and ranged gear (docs/gear.md). Charsi's Misc tab sells Arrows and Bolts (V live, smoke-amazon finding 3); the
// quiver is worn in the left hand, body slot 5, replacing the Buckler (V live). Buying and the slot click are U until
// a live Amazon run (checklist in docs/gear.md).

// AmmoPath is "bow" or "javelin" for an Amazon (set by cmd/d2bot from the leveler build name), "" for every other
// class and for an Amazon that is not told: then only a worn launcher or thrown stack is restocked.
func (t *Town) SetAmmoPath(path string) { t.ammoPath = path }

// gearOf reads the worn main and left hand as the gear package wants them.
func (t *Town) gearOf(s *d2.Snapshot) (gear.Equipped, bool) {
	var e gear.Equipped
	if s == nil || s.Inventory == nil || t.e.Data == nil {
		return e, false
	}
	one := func(body int) (string, int) {
		u := s.Inventory.Equipped(body)
		if u == nil {
			return "", 0
		}
		b := t.base(*u)
		if b == nil {
			return "", 0
		}
		if _, ok := gear.BaseByCode(b.Code); !ok {
			return b.Code, 0
		}
		return b.Code, t.qty(*u)
	}
	e.Weapon, e.WeaponQty = one(d2.BodyRHand)
	e.Offhand, e.OffhandQty = one(d2.BodyLHand)
	return e, true
}

// packCodes lists the base codes of the pack items (a bought bow or quiver that is not worn yet).
func (t *Town) packCodes(s *d2.Snapshot) map[string]d2.Unit {
	out := map[string]d2.Unit{}
	for _, u := range s.Inventory.Container(d2.ContInventory) {
		if b := t.base(u); b != nil {
			out[b.Code] = u
		}
	}
	return out
}

// AmmoPlan is the pure decision: what to buy for a character wearing e with pack codes in pack. A bow-path Amazon
// without any launcher gets gear.StartPurchases; otherwise gear.Restock. Lines whose item is already in the pack are
// dropped (equip it instead). Needs no game data beyond gear's tables.
func AmmoPlan(class, path string, e gear.Equipped, pack map[string]bool) []gear.Purchase {
	var want []gear.Purchase
	if gear.ClassCode(class) != "ama" {
		// Only the Amazon fights with launcher or thrown ammo. A stray bow on a Sorceress made this chore spend the last
		// 250 and then 170 gold on Arrows, so the kit gate never cleared (soak kit i2, KITSTALL).
		return nil
	}
	if path == "bow" && !e.Launcher() {
		// The bow-path Amazon wears a launcher: one already bought (still in the pack) only needs a quiver.
		launcher := ""
		for code := range pack {
			if (gear.Equipped{Weapon: code}).Launcher() {
				launcher = code
			}
		}
		if launcher == "" {
			want = gear.StartPurchases(class, path)
		} else {
			want = gear.Restock(gear.Equipped{Weapon: launcher, Offhand: e.Offhand, OffhandQty: e.OffhandQty})
		}
	} else if want = gear.Restock(e); path == "javelin" && e.Weapon == "" {
		// A thrown stack that ran out leaves the hand empty, and Restock has nothing worn to top up (TASK-1137: the lab
		// Amazon's start Javelin left slot 4 in the field and no visit bought another). The table's thrown path buys
		// its start stack again unless one waits in the pack.
		thrower := false
		for code := range pack {
			thrower = thrower || (gear.Equipped{Weapon: code}).Thrower()
		}
		if !thrower {
			want = gear.StartPurchases(class, path)
		}
	}
	var out []gear.Purchase
	for _, p := range want {
		if !pack[p.Code] {
			out = append(out, p)
		}
	}
	return out
}

// startItem is the class's charstats start item in a body location ("rarm", "larm"), "" when it has none.
func startItem(class, loc string) string {
	for _, it := range gear.StartItems(class) {
		if it.Loc == loc {
			return it.Code
		}
	}
	return ""
}

// starterWeapon says whether the bot may still choose the weapon hand under the player gear policy (owner decision
// 2026-11-28): the hand is empty, or the table's path wants a launcher and the hand still holds the class's start weapon.
// Everything the player has chosen since stays the player's.
func (t *Town) starterWeapon(class string, e gear.Equipped) bool {
	if e.Weapon == "" {
		return true
	}
	return t.ammoPath == "bow" && !e.Launcher() && e.Weapon == startItem(class, "rarm")
}

// starterOffhand is the same for the left hand: free, or still the class's start item, so the first quiver may go there.
func (t *Town) starterOffhand(class string, e gear.Equipped) bool {
	return e.Offhand == "" || e.Offhand == startItem(class, "larm")
}

// ammoPlan is AmmoPlan under the gear policy. When the player owns equipment the plan restocks ammo for the launcher or
// thrown stack that is already worn and buys the first weapon only for an empty or starter weapon hand (starterWeapon).
func (t *Town) ammoPlan(class string, e gear.Equipped, pack map[string]bool) []gear.Purchase {
	plan := AmmoPlan(class, t.ammoPath, e, pack)
	if t.botGear() || t.starterWeapon(class, e) {
		return plan
	}
	var out []gear.Purchase
	for _, p := range plan {
		if p.Why == "ammo low" || p.Why == "thrown stack low" {
			out = append(out, p)
		}
	}
	return out
}

// ammoTodo is the chore's need check: something to buy or a bow/quiver in the pack that should be worn.
func (t *Town) ammoTodo(s *d2.Snapshot) bool {
	if s == nil || s.Player == nil || s.Inventory == nil {
		return false
	}
	e, ok := t.gearOf(s)
	if !ok {
		return false
	}
	pk := t.packCodes(s)
	codes := map[string]bool{}
	for c := range pk {
		codes[c] = true
	}
	class := s.Player.Class.String()
	if len(t.ammoPlan(class, e, codes)) > 0 {
		return true
	}
	if t.meleeExitDue(s, e, pk) {
		return true
	}
	return len(t.equipTodo(class, e, pk)) > 0
}

type equipJob struct {
	unit d2.Unit
	slot string // layout slot name
	body int
}

// equipTodo lists pack items to wear: a launcher into the right hand when none is worn (bow path only), a thrown stack
// into an empty right hand (thrown path only) and a matching quiver into the left hand when the launcher has none.
func (t *Town) equipTodo(class string, e gear.Equipped, pack map[string]d2.Unit) []equipJob {
	var jobs []equipJob
	if gear.ClassCode(class) != "ama" {
		return nil
	}
	bot, starter := t.botGear(), t.starterWeapon(class, e)
	if !bot && !starter && !(e.Launcher() && t.starterOffhand(class, e)) {
		return nil
	}
	launcher := e.Weapon
	if (bot || starter) && t.ammoPath == "bow" && !e.Launcher() && !t.isPinned(d2.BodyRHand) {
		for code, u := range pack {
			if !(gear.Equipped{Weapon: code}).Launcher() {
				continue
			}
			// A bow worn without arrows cannot shoot and the Javelin is gone: wear it once its ammo is in the pack.
			if _, ammo, ok := gear.AmmoFor(code); !ok || !hasCode(pack, ammo) {
				continue
			}
			jobs = append(jobs, equipJob{u, "rArm", d2.BodyRHand})
			launcher = code
			break
		}
	}
	if (bot || starter) && t.ammoPath == "javelin" && e.Weapon == "" && !t.isPinned(d2.BodyRHand) {
		for code, u := range pack {
			if (gear.Equipped{Weapon: code}).Thrower() {
				jobs = append(jobs, equipJob{u, "rArm", d2.BodyRHand})
				break
			}
		}
	}
	if (gear.Equipped{Weapon: launcher}).Launcher() {
		if b, code, ok := gear.AmmoFor(launcher); ok {
			quiverWorn := e.Offhand != "" && gear.IsA(gear.TypeOf(e.Offhand), b.Type)
			if u, have := pack[code]; have && !quiverWorn && !t.isPinned(d2.BodyLHand) && (bot || t.starterOffhand(class, e)) {
				jobs = append(jobs, equipJob{u, "lArm", d2.BodyLHand})
			}
		}
	}
	return jobs
}

func hasCode(pack map[string]d2.Unit, code string) bool {
	_, ok := pack[code]
	return ok
}

// launcherToWear is true for a pack launcher a bow-path Amazon still has to put on (none worn): selling it just to buy
// the same Short Bow again for 93 gold wasted the gold of the next arrows (card quivercheck, seed 6719).
func (t *Town) launcherToWear(s *d2.Snapshot, u d2.Unit) bool {
	if t.ammoPath != "bow" || s.Player == nil || gear.ClassCode(s.Player.Class.String()) != "ama" {
		return false
	}
	b := t.base(u)
	if b == nil || !(gear.Equipped{Weapon: b.Code}).Launcher() {
		return false
	}
	e, ok := t.gearOf(s)
	return ok && !e.Launcher()
}

// buyAmmo visits the act's ammo vendor and buys the AmmoPlan lines, then wears bow and quiver.
func (t *Town) buyAmmo(ctx context.Context, a *Act, rep *ChoreReport) error {
	s, err := t.current()
	if err != nil {
		return err
	}
	e, _ := t.gearOf(s)
	pk := t.packCodes(s)
	codes := map[string]bool{}
	for c := range pk {
		codes[c] = true
	}
	class := s.Player.Class.String()
	if t.meleeExitDue(s, e, pk) {
		// Broke with an empty quiver: the bow cannot shoot, so take it off and fight bare-handed for the arrow gold
		// (knob town.ammoMeleeExit). The bow stays in the pack; the visit that can pay the arrows wears it again below.
		return t.stowLauncher(ctx)
	}
	buys := t.ammoPlan(class, e, codes)
	var first error
	if len(buys) > 0 {
		first = t.buyFrom(ctx, a, buys, rep)
	}
	if err := t.wearRanged(ctx, class); err != nil && first == nil {
		first = err
	}
	return first
}

func (t *Town) buyFrom(ctx context.Context, a *Act, buys []gear.Purchase, rep *ChoreReport) error {
	v, ok := gear.VendorForAct(a.No)
	if !ok {
		return fmt.Errorf("town: no ammo vendor for act %d", a.No)
	}
	npc, err := t.openShop(ctx, []int{v.NPC}, t.npcPreset(v.NPC))
	if err != nil {
		return err
	}
	s, err := t.current()
	if err != nil {
		return err
	}
	lay, err := t.layout(s)
	if err != nil {
		return err
	}
	stock, err := t.Stock(npc)
	if err != nil {
		return err
	}
	buys = reserveForAmmo(buys, v.NPC, s.Player.Gold)
	for _, p := range buys {
		var it d2.Unit
		found := false
		for _, u := range stock {
			if b := t.base(u); b != nil && b.Code == p.Code {
				it, found = u, true
				break
			}
		}
		if !found {
			t.e.Log.Warn("town: ammo vendor does not stock", "code", p.Code, "vendor", v.Name)
			continue
		}
		price, err := t.buyUnit(ctx, lay, it)
		if errors.Is(err, ErrNoMoney) {
			rep.Broke = true
			return nil
		}
		if err != nil {
			return err
		}
		rep.Spent += price
		rep.Bought[t.nameOf(it)]++
	}
	return nil
}

// purchaseCost is the vendor's asking price for a purchase line (game.exe formula, docs: internal/data/price.go).
func purchaseCost(npc int, p gear.Purchase) int {
	b, ok := gear.BaseByCode(p.Code)
	if !ok {
		return 0
	}
	quiver := gear.IsA(b.Type, "bowq") || gear.IsA(b.Type, "xboq")
	return (&data.ItemBase{Cost: b.Cost}).BuyPrice(data.PriceFacts{Quiver: quiver, Qty: p.Qty}, data.VendorBuyMult(npc), false)
}

// reserveForAmmo drops a launcher line that gold cannot pay together with the ammo behind it. Card quivercheck (bot
// logs seeds 6718 and 6719): the Amazon bought a Short Bow at 162 gold, kept 69, could not afford the 81 gold Arrows
// and wore a bow that cannot shoot ("launcher without quiver"). A launcher is bought only with its ammo money in hand.
func reserveForAmmo(buys []gear.Purchase, npc, gold int) []gear.Purchase {
	need, launcher := 0, false
	for _, p := range buys {
		need += purchaseCost(npc, p)
		launcher = launcher || (gear.Equipped{Weapon: p.Code}).Launcher()
	}
	if !launcher || gold >= need {
		return buys
	}
	return nil // ammo alone would only strand the gold the launcher needs on the next visit
}

// wearRanged puts a bought launcher and quiver on, one verified click each (same proof as leveler.doSwap).
func (t *Town) wearRanged(ctx context.Context, class string) error {
	for i := 0; i < 2; i++ { // launcher first, then the quiver that fits it: plan again after each click
		s, err := t.current()
		if err != nil {
			return err
		}
		e, _ := t.gearOf(s)
		jobs := t.equipTodo(class, e, t.packCodes(s))
		if len(jobs) == 0 {
			return nil
		}
		if err := t.wear(ctx, jobs[0]); err != nil {
			return err
		}
	}
	return nil
}

// shelveOffhand frees the left hand before a two-handed weapon goes into an occupied right hand. The game takes off at
// most one worn item per equip click and refuses the click otherwise (d2d rules::equip: "as long as only one item comes
// off in all"), so a Javelin in the right hand plus a Buckler in the left hand refuses the bought Short Bow and leaves
// it on the cursor (equipfail: the Amazon bought, could not wear, sold and bought the bow again). The shield goes back
// into the pack; the quiver job that follows replaces nothing. Does nothing for one-handed jobs and a free hand.
func (t *Town) shelveOffhand(ctx context.Context, s *d2.Snapshot, lay *panel.Layout, j equipJob) error {
	b := t.base(j.unit)
	if j.body != d2.BodyRHand || b == nil || !b.TwoHanded || b.Kind != data.KindWeapon {
		return nil
	}
	if s.Inventory.Equipped(d2.BodyRHand) == nil {
		return nil
	}
	off := s.Inventory.Equipped(d2.BodyLHand)
	if off == nil {
		return nil
	}
	r, ok := lay.Slots["lArm"]
	if !ok {
		return fmt.Errorf("town: no screen position for slot lArm")
	}
	c := r.Center()
	if err := t.e.In.MoveMouse(c.X, c.Y); err != nil {
		return err
	}
	t.e.Clock.Sleep(equipHover)
	if err := t.e.In.Click(input.Left, c.X, c.Y); err != nil {
		return err
	}
	id := off.ID
	_, done, err := t.h.Wait(ctx, 2*time.Second, func(s *d2.Snapshot) bool {
		return s.Inventory.Cursor != nil && s.Inventory.Cursor.ID == id
	})
	if err != nil {
		return err
	}
	if !done {
		return fmt.Errorf("town: left hand item %d did not come to the cursor", id)
	}
	if err := t.h.ClearCursor(ctx); err != nil {
		return fmt.Errorf("town: left hand item %d could not go to the pack: %w", id, err)
	}
	return nil
}

func (t *Town) wear(ctx context.Context, j equipJob) error {
	s, err := t.h.OpenInventory(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = t.h.CloseAll(ctx) }()
	lay, err := t.layout(s)
	if err != nil {
		return err
	}
	r, ok := lay.Slots[j.slot]
	if !ok {
		return fmt.Errorf("town: no screen position for slot %s", j.slot)
	}
	if s.Inventory.Cursor != nil {
		if err := t.h.ClearCursor(ctx); err != nil {
			return fmt.Errorf("cursor not empty: %w", err)
		}
	}
	if err := t.shelveOffhand(ctx, s, lay, j); err != nil {
		return err
	}
	if err := t.h.Take(ctx, j.unit, lay.Inventory); err != nil {
		return err
	}
	c := r.Center()
	if err := t.e.In.MoveMouse(c.X, c.Y); err != nil {
		return err
	}
	t.e.Clock.Sleep(450 * time.Millisecond)
	if err := t.e.In.Click(input.Left, c.X, c.Y); err != nil {
		return err
	}
	id := j.unit.ID
	s2, done, err := t.h.Wait(ctx, 2*time.Second, func(s *d2.Snapshot) bool {
		it, found := findIn(s.Inventory, id)
		return found && it.Item != nil && it.Item.Where == d2.ContEquipment && it.Item.Body == j.body
	})
	if err != nil {
		return err
	}
	if !done {
		_ = t.h.ClearCursor(ctx)
		return fmt.Errorf("town: item %d did not reach slot %s", id, j.slot)
	}
	if s2.Inventory.Cursor != nil { // the displaced Buckler or Javelin
		if err := t.h.ClearCursor(ctx); err != nil {
			return fmt.Errorf("displaced item stays on the cursor: %w", err)
		}
	}
	return nil
}

// bowTripGold is the gold at which a bow-path Amazon still fighting with the starting Javelin makes a town trip for a
// Short Bow (about 100) and arrows (BUILDV2, SME: before any potion top-up beyond the 4 starting ones; U price of the quiver).
const bowTripGold = 150

// wantsBow says whether the character is a bow-path Amazon with no launcher worn or in the pack and the gold to buy one.
func (t *Town) wantsBow(s *d2.Snapshot) bool {
	if t.ammoPath != "bow" || s.Player.Class != d2.Amazon || s.Player.Gold < bowTripGold {
		return false
	}
	kit := 0
	for _, p := range gear.StartPurchases(s.Player.Class.String(), t.ammoPath) {
		kit += purchaseCost(154, p) // the bow is bought only together with its arrows (reserveForAmmo)
	}
	if s.Player.Gold < kit {
		return false
	}
	e, ok := t.gearOf(s)
	if !ok || e.Launcher() || !(t.botGear() || t.starterWeapon(s.Player.Class.String(), e)) {
		return false
	}
	for code := range t.packCodes(s) {
		if (gear.Equipped{Weapon: code}).Launcher() {
			return false
		}
	}
	return true
}

// meleeExitOn is true when the broke-start melee exit applies to this hero's class and gear policy (knob
// town.ammoMeleeExit, supplypolicy.json meleeExit): a bow-path hero of a class whose row opts in, on bot-decided gear
// with the weapon hand not pinned by the player.
func (t *Town) meleeExitOn(class d2.Class) bool {
	row, ok := supplyRows[class.String()]
	return t.tune().AmmoMeleeExit != 0 && ok && row.MeleeExit != nil && *row.MeleeExit &&
		t.ammoPath == "bow" && t.botGear() && !t.isPinned(d2.BodyRHand)
}

// meleeExitDue says the launcher must come off now: a launcher worn with no round to shoot, no ammo in the pack, no
// thrown stack in the pack (that is the javelin fallback's case, not this one) and gold, purse plus stash, under the
// vendor price of the restock. Everything is read, nothing is written (card amameleeexit).
func (t *Town) meleeExitDue(s *d2.Snapshot, e gear.Equipped, pack map[string]d2.Unit) bool {
	if s == nil || s.Player == nil || !t.meleeExitOn(s.Player.Class) || !e.Launcher() || ammoRounds(e) != 0 {
		return false
	}
	_, ammo, ok := gear.AmmoFor(e.Weapon)
	if !ok || hasCode(pack, ammo) {
		return false
	}
	for code := range pack {
		if (gear.Equipped{Weapon: code}).Thrower() {
			return false
		}
	}
	a := ActOfLevel(s.Player.Area)
	if a == nil {
		return false
	}
	v, vok := gear.VendorForAct(a.No)
	if !vok {
		return false
	}
	codes := map[string]bool{}
	for c := range pack {
		codes[c] = true
	}
	plan := t.ammoPlan(s.Player.Class.String(), e, codes)
	price := 0
	for _, p := range plan {
		price += purchaseCost(v.NPC, p)
	}
	return price > 0 && s.Player.Gold+s.Player.StashGold < price
}

// meleeExitHeld is the state after the exit: the knob is on, the weapon hand is empty and the bow waits in the pack.
// Every visit then runs the ammo chore so the bow goes back on as soon as the arrows are paid.
func (t *Town) meleeExitHeld(s *d2.Snapshot) bool {
	if s == nil || s.Player == nil || s.Inventory == nil || !t.meleeExitOn(s.Player.Class) {
		return false
	}
	e, ok := t.gearOf(s)
	if !ok || e.Weapon != "" {
		return false
	}
	for code := range t.packCodes(s) {
		if (gear.Equipped{Weapon: code}).Launcher() {
			return true
		}
	}
	return false
}

// stowLauncher clicks the worn launcher onto the cursor and puts it in the pack, leaving the weapon hand empty so the
// basic attack can hit (a bow in hand without arrows swings at nothing; V bot logs of arms 129444 and 129447).
func (t *Town) stowLauncher(ctx context.Context) error {
	s, err := t.h.OpenInventory(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = t.h.CloseAll(ctx) }()
	lay, err := t.layout(s)
	if err != nil {
		return err
	}
	r, ok := lay.Slots["rArm"]
	if !ok {
		return fmt.Errorf("town: no screen position for slot rArm")
	}
	w := s.Inventory.Equipped(d2.BodyRHand)
	if w == nil {
		return nil
	}
	if s.Inventory.Cursor != nil {
		if err := t.h.ClearCursor(ctx); err != nil {
			return fmt.Errorf("cursor not empty: %w", err)
		}
	}
	c := r.Center()
	if err := t.e.In.MoveMouse(c.X, c.Y); err != nil {
		return err
	}
	t.e.Clock.Sleep(equipHover)
	if err := t.e.In.Click(input.Left, c.X, c.Y); err != nil {
		return err
	}
	id := w.ID
	_, done, err := t.h.Wait(ctx, 2*time.Second, func(s *d2.Snapshot) bool {
		return s.Inventory.Cursor != nil && s.Inventory.Cursor.ID == id
	})
	if err != nil {
		return err
	}
	if !done {
		return fmt.Errorf("town: launcher %d did not come to the cursor", id)
	}
	t.e.Log.Info("town: broke with an empty quiver, launcher taken off to fight bare-handed", "item", id)
	if err := t.h.ClearCursor(ctx); err != nil {
		return fmt.Errorf("town: launcher %d could not go to the pack: %w", id, err)
	}
	return nil
}
