package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// gear.decisions = player: across a town visit (found-gear equip, the poverty rebuy, the chores with a belt and a worn
// slot to fill) the town equips and buys no gear and makes no click on an equipment slot (docs/gear-policy.md).
func TestPlayerPolicyTownVisitMakesNoGearDecision(t *testing.T) {
	for _, cls := range []d2.Class{d2.Paladin, d2.Sorceress} {
		r := earlyRig(t, cls, 30)
		r.Env.Tune.Resource.GearDecisions = 0
		r.W.Player.Gold = 3000
		r.W.Add("hax", d2.ContInventory, 4, 0)
		r.W.Add("cap", d2.ContInventory, 0, 0)
		before := len(r.W.Items)
		if done, err := r.T.EquipFound(context.Background()); err != nil || len(done) != 0 {
			t.Fatalf("%v: EquipFound %v %v", cls, done, err)
		}
		rep, err := r.T.Rebuy(context.Background(), 3000)
		if err != nil {
			t.Fatal(err)
		}
		// owner decision 2026-11-28: an empty weapon hand is the one thing the bot still buys and wears
		if len(rep.Equipped) > 1 {
			t.Fatalf("%v: rebuy equipped %v, want at most the weapon", cls, rep.Equipped)
		}
		s, _ := r.W.Snapshot()
		for _, b := range []int{d2.BodyLHand, d2.BodyTorso, d2.BodyHead, d2.BodyBelt, d2.BodyFeet, d2.BodyGloves} {
			if s.Inventory.Equipped(b) != nil {
				t.Fatalf("%v: slot %d filled", cls, b)
			}
		}
		// the pack grew only by consumables, never by a vendor weapon or armor
		for _, u := range r.W.Items[before:] {
			if u.Item.Where == d2.ContInventory {
				if b := r.W.DB.Items[u.Class]; b != nil && (b.Code == "hax" || b.Code == "cap" || b.Code == "lbt" || b.Code == "buc") {
					t.Fatalf("%v: bought gear %s", cls, b.Code)
				}
			}
		}
	}
}

// The same hero under the bot policy still wears the weapon (the legacy path is reachable).
func TestPlayerPolicyOffKeepsLegacyEquip(t *testing.T) {
	r := earlyRig(t, d2.Paladin, 30)
	r.Env.Tune.Resource.GearDecisions = 1
	r.W.Add("hax", d2.ContInventory, 4, 0)
	if done, err := r.T.EquipFound(context.Background()); err != nil || len(done) == 0 {
		t.Fatalf("legacy equip: %v %v", done, err)
	}
}

// Owner decision 2026-11-28: under the player policy an empty weapon hand is bought and worn by the poverty rebuy, and
// nothing else is (Paladin and Sorceress; the weapon comes from the vendor stock, not from a class literal).
func TestPlayerPolicyBuysFirstWeaponOnly(t *testing.T) {
	for _, cls := range []d2.Class{d2.Paladin, d2.Sorceress} {
		r := earlyRig(t, cls, 30)
		r.Env.Tune.Resource.GearDecisions = 0
		r.W.Player.Gold = 3000
		if _, err := r.T.Rebuy(context.Background(), 3000); err != nil {
			t.Fatal(err)
		}
		s, _ := r.W.Snapshot()
		if s.Inventory.Equipped(d2.BodyRHand) == nil {
			t.Fatalf("%v: weapon hand still empty", cls)
		}
		for _, b := range []int{d2.BodyLHand, d2.BodyTorso, d2.BodyHead, d2.BodyBelt, d2.BodyFeet, d2.BodyGloves} {
			if s.Inventory.Equipped(b) != nil {
				t.Fatalf("%v: slot %d filled by the bot", cls, b)
			}
		}
	}
}

// The Amazon bow path: the start Javelin hand is still the starter weapon, so the bow and its quiver are bought and
// worn under the player policy; once the player chose a shield for the left hand the quiver is not forced on.
func TestPlayerPolicyAmazonStarterBow(t *testing.T) {
	geartest.Need(t)
	r := newRig(t)
	r.Env.Tune.Resource.GearDecisions = 0
	w := r.W
	w.Player.Class = d2.Amazon
	w.Stock(r.Charsi, "sbw", "aqv")
	w.Add("jav", d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
	w.Add("buc", d2.ContEquipment, 0, 0).Item.Body = d2.BodyLHand
	r.T.SetAmmoPath("bow")
	if _, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true}); err != nil {
		t.Fatal(err)
	}
	worn := map[int]string{}
	for _, u := range w.Items {
		if u.Item.Where == d2.ContEquipment {
			worn[u.Item.Body] = w.DB.Items[u.Class].Code
		}
	}
	if worn[d2.BodyRHand] != "sbw" {
		t.Fatalf("bow not worn under the player policy: %v", worn)
	}

	// a player-chosen weapon (a Long Bow stands in for any pick) is not replaced
	r2 := newRig(t)
	r2.Env.Tune.Resource.GearDecisions = 0
	r2.W.Player.Class = d2.Amazon
	r2.W.Stock(r2.Charsi, "sbw", "aqv")
	r2.W.Add("axe", d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
	r2.T.SetAmmoPath("bow")
	if _, err := r2.T.Chores(context.Background(), town.ChorePlan{Ammo: true}); err != nil {
		t.Fatal(err)
	}
	for _, u := range r2.W.Items {
		if u.Item.Where == d2.ContEquipment && u.Item.Body == d2.BodyRHand && r2.W.DB.Items[u.Class].Code != "axe" {
			t.Fatalf("the player's weapon was replaced: %s start=%v", r2.W.DB.Items[u.Class].Code, gear.StartItems("Amazon"))
		}
	}
}
