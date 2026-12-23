package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
)

// Probe amazoncast-cause-2026-12-23: a bow-build Amazon wearing a melee weapon casts plain Attack. The poverty rebuy now
// also replaces a worn weapon the build's main attack (table data) cannot use, but only with one that can.
func weaponRig(t *testing.T, cls d2.Class, build, worn string, gold int) *rig {
	if err := gear.Available(); err != nil {
		t.Skip(err) // CI has no game tables (card gstablesskip)
	}
	r := earlyRig(t, cls, 14)
	r.Env.Tune.Resource.GearDecisions = 1
	r.W.Player.Gold = gold
	r.W.Player.Strength, r.W.Player.Dexterity = 60, 60
	r.W.Add(worn, d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
	r.T.SetBuild(build)
	r.W.Stock(r.Charsi, "ssd", "sbw", "hax", "lbw")
	return r
}

func rightHand(r *rig) string {
	s, _ := r.W.Snapshot()
	u := s.Inventory.Equipped(d2.BodyRHand)
	if u == nil {
		return ""
	}
	return r.W.DB.Items[u.Class].Code
}

func TestRebuyReplacesMeleeWeaponForBowBuild(t *testing.T) {
	r := weaponRig(t, d2.Amazon, "sololeveling_amazon_start", "scp", 900)
	if _, err := r.T.Rebuy(context.Background(), 900); err != nil {
		t.Fatal(err)
	}
	if got := rightHand(r); !(gear.Equipped{Weapon: got}).Launcher() {
		t.Fatalf("right hand %q, want a bow or crossbow", got)
	}
}

func TestRebuyKeepsLauncherAndNeedsGold(t *testing.T) {
	r := weaponRig(t, d2.Amazon, "sololeveling_amazon_start", "lbw", 900)
	if _, err := r.T.Rebuy(context.Background(), 900); err != nil || rightHand(r) != "lbw" {
		t.Fatalf("worn launcher changed: %q %v", rightHand(r), err)
	}
	r = weaponRig(t, d2.Amazon, "sololeveling_amazon_start", "scp", 5)
	if _, err := r.T.Rebuy(context.Background(), 5); err != nil || rightHand(r) != "scp" {
		t.Fatalf("no gold: right hand %q %v", rightHand(r), err)
	}
}

func TestRebuyKeepsMeleeWeaponOfMeleeBuilds(t *testing.T) {
	for cls, build := range map[d2.Class]string{d2.Barbarian: "barbarian_melee_normal30", d2.Druid: "druid_fire_normal30"} {
		r := weaponRig(t, cls, build, "scp", 900)
		if _, err := r.T.Rebuy(context.Background(), 900); err != nil || rightHand(r) != "scp" {
			t.Fatalf("%v: right hand %q %v", cls, rightHand(r), err)
		}
	}
}
