package town_test

import (
	"context"
	"d2lod-bot/internal/gear/geartest"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/town"
)

func codesOf(ps []gear.Purchase) (o []string) {
	for _, p := range ps {
		o = append(o, p.Code)
	}
	return
}

func TestAmmoPlan(t *testing.T) {
	geartest.Need(t)
	jav := gear.Equipped{Weapon: "jav", WeaponQty: 40, Offhand: "buc"}
	// bow path, nothing ranged: start list (bow, arrows)
	if got := codesOf(town.AmmoPlan("Amazon", "bow", jav, nil)); len(got) != 2 || got[0] != "sbw" || got[1] != "aqv" {
		t.Fatalf("start: %v", got)
	}
	// the bow is already in the pack: only arrows
	if got := codesOf(town.AmmoPlan("Amazon", "bow", jav, map[string]bool{"sbw": true})); len(got) != 1 || got[0] != "aqv" {
		t.Fatalf("bow in pack: %v", got)
	}
	// javelin path with a healthy stack, and other classes: nothing
	if got := town.AmmoPlan("Amazon", "javelin", jav, nil); len(got) != 0 {
		t.Fatalf("javelin ok: %v", got)
	}
	if got := town.AmmoPlan("Necromancer", "", gear.Equipped{Weapon: "wnd"}, nil); len(got) != 0 {
		t.Fatalf("necro: %v", got)
	}
	// KITSTALL: a Sorceress wearing a bow buys nothing
	if got := town.AmmoPlan("Sorceress", "", gear.Equipped{Weapon: "sbw"}, nil); len(got) != 0 {
		t.Fatalf("sorceress with a bow: %v", got)
	}
	// worn bow, low arrows: restock
	low := gear.Equipped{Weapon: "sbw", Offhand: "aqv", OffhandQty: 10}
	if got := codesOf(town.AmmoPlan("Amazon", "bow", low, nil)); len(got) != 1 || got[0] != "aqv" {
		t.Fatalf("low: %v", got)
	}
	// worn bow, healthy quiver
	if got := town.AmmoPlan("Amazon", "bow", gear.Equipped{Weapon: "sbw", Offhand: "aqv", OffhandQty: 300}, nil); len(got) != 0 {
		t.Fatalf("healthy: %v", got)
	}
}

// Needs /tmp/d2mpq (skipped without): the Amazon with a Javelin and Buckler buys a bow and arrows at Charsi and wears them.
func TestAmmoChoreStartFlow(t *testing.T) {
	geartest.Need(t)
	r := newRig(t)
	w := r.W
	w.Player.Class = d2.Amazon
	w.Stock(r.Charsi, "aqv", "sbw", "cqv")
	w.Add("jav", d2.ContEquipment, 0, 0)
	w.Add("buc", d2.ContEquipment, 0, 0)
	r.T.SetAmmoPath("bow")
	rep, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Bought["Short Bow"] != 1 {
		t.Fatalf("bought %v steps %+v", rep.Bought, rep.Steps)
	}
	if w.UI.AnyPanelOpen() || w.Cursor != nil {
		t.Errorf("panels %v cursor %v", w.UI, w.Cursor)
	}
}

// BUILDV2: the bow-path Amazon on the starting Javelin makes a trip at 150 gold for a bow, and stops once one is owned.
func TestBowTripAtGold(t *testing.T) {
	geartest.Need(t)
	r := earlyRig(t, d2.Amazon, 3)
	w := r.W
	for i := 0; i < 4; i++ {
		w.Add("hp1", d2.ContBelt, i, 0)
	}
	w.Add("mp1", d2.ContBelt, 3, 0)
	w.Add("tsc", d2.ContInventory, 9, 3)
	w.Add("jav", d2.ContEquipment, 0, 0)
	w.Add("buc", d2.ContEquipment, 0, 0)
	r.T.SetAmmoPath("bow")
	w.Player.Gold = 149
	s, _ := w.Snapshot()
	if ok, why := r.T.NeedsTrip(s); ok {
		t.Fatalf("trip at 149 gold: %q", why)
	}
	w.Player.Gold = 170 // card quivercheck: gold for the bow alone is not enough, the trip waits for bow plus arrows
	s, _ = w.Snapshot()
	if ok, why := r.T.NeedsTrip(s); ok {
		t.Fatalf("trip at 170 gold, below bow plus arrows: %q", why)
	}
	w.Player.Gold = 200
	s, _ = w.Snapshot()
	if ok, why := r.T.NeedsTrip(s); !ok || why != "bow-path Amazon without a bow and gold for one" {
		t.Fatalf("no bow trip at 200 gold: %v %q", ok, why)
	}
	w.Add("sbw", d2.ContInventory, 0, 0)
	s, _ = w.Snapshot()
	if ok, why := r.T.NeedsTrip(s); ok && why == "bow-path Amazon without a bow and gold for one" {
		t.Fatalf("bow trip with a bow in the pack")
	}
}

// equipfail (VERIFIED LIVE): the Amazon's Short Bow was refused while the Javelin AND the Buckler were worn (one worn
// item may come off per equip click), bought, sold and bought again. The bow must end up worn with the quiver.
func TestAmmoWearsTwoHandedBowOverJavelinAndBuckler(t *testing.T) {
	geartest.Need(t)
	r := newRig(t)
	w := r.W
	w.OneOffPerClick = true
	for _, b := range w.DB.Items {
		if b.Code == "sbw" && !b.TwoHanded {
			t.Fatal("Short Bow is not two-handed in this table: the rule under test does not apply")
		}
	}
	w.Player.Class = d2.Amazon
	w.Stock(r.Charsi, "aqv", "sbw", "cqv")
	w.Add("jav", d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
	w.Add("buc", d2.ContEquipment, 0, 0).Item.Body = d2.BodyLHand
	r.T.SetAmmoPath("bow")
	rep, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true})
	if err != nil {
		t.Fatal(err)
	}
	codes := map[int]string{}
	for _, u := range w.Items {
		if u.Item.Where == d2.ContEquipment {
			codes[u.Item.Body] = w.DB.Items[u.Class].Code
		}
	}
	if codes[d2.BodyRHand] != "sbw" || w.Cursor != nil {
		t.Fatalf("worn %v cursor %v steps %+v", codes, w.Cursor, rep.Steps)
	}
}

// TASK-1137: a thrown stack that is gone leaves the hand empty and nothing to top up. The thrown path buys its start
// stack again; a stack waiting in the pack is worn, not bought twice; the bow path and a class without an ammo path
// keep their own rules for an empty hand.
func TestAmmoPlanThrownStackGone(t *testing.T) {
	geartest.Need(t)
	bare := gear.Equipped{Offhand: "buc"}
	if got := codesOf(town.AmmoPlan("Amazon", "javelin", bare, nil)); len(got) != 1 || got[0] != "jav" {
		t.Fatalf("thrown path, empty hand: %v, want [jav]", got)
	}
	if got := town.AmmoPlan("Amazon", "javelin", bare, map[string]bool{"jav": true}); len(got) != 0 {
		t.Fatalf("thrown path, stack in the pack: %v, want nothing", got)
	}
	if got := codesOf(town.AmmoPlan("Amazon", "bow", bare, nil)); len(got) != 2 || got[0] != "sbw" || got[1] != "aqv" {
		t.Fatalf("bow path, empty hand: %v, want [sbw aqv]", got)
	}
	for _, class := range []string{"Barbarian", "Sorceress"} {
		if got := town.AmmoPlan(class, "", gear.Equipped{}, nil); len(got) != 0 {
			t.Fatalf("%s, empty hand, no ammo path: %v, want nothing", class, got)
		}
	}
}

// The chore end to end on the fake town: the thrown-path hero with an empty weapon hand buys the stack and wears it.
func TestAmmoChoreRebuysGoneThrownStack(t *testing.T) {
	geartest.Need(t)
	r := newRig(t)
	w := r.W
	w.Player.Class = d2.Amazon
	w.Stock(r.Charsi, "jav", "aqv")
	w.Add("buc", d2.ContEquipment, 0, 0).Item.Body = d2.BodyLHand
	r.T.SetAmmoPath("javelin")
	rep, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Bought["Javelin"] != 1 {
		t.Fatalf("bought %v steps %+v", rep.Bought, rep.Steps)
	}
	worn := ""
	for _, u := range w.Items {
		if u.Item.Where == d2.ContEquipment && u.Item.Body == d2.BodyRHand {
			worn = w.DB.Items[u.Class].Code
		}
	}
	if worn != "jav" {
		t.Errorf("weapon hand holds %q, want the bought stack; steps %+v", worn, rep.Steps)
	}
	if w.UI.AnyPanelOpen() || w.Cursor != nil {
		t.Errorf("panels %v cursor %v", w.UI, w.Cursor)
	}
}

// Card amaquiver: the ammo trip reason is raised at or below 40 percent of a full stack and is not gold-gated; a class
// without a launcher raises none. Two builds: the bow Amazon (Short Bow, Arrows 350) and the default Sorceress.
func TestAmmoTripAtFortyPercentWithoutGold(t *testing.T) {
	geartest.Need(t)
	ammoTrip := func(cls d2.Class, qty int, withBow bool) bool {
		r := earlyRig(t, cls, 8)
		w := r.W
		for i := 0; i < 4; i++ {
			w.Add("hp1", d2.ContBelt, i, 0)
		}
		w.Add("mp1", d2.ContBelt, 3, 0)
		w.Add("tsc", d2.ContInventory, 9, 3)
		if withBow {
			w.Add("sbw", d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
			q := w.Add("aqv", d2.ContEquipment, 0, 0)
			q.Item.Body = d2.BodyLHand
			w.Stats[q.Addr] = d2.Stats{70: int32(qty)}
		}
		w.Player.Gold = 5 // below TripMinGold: a gold-gated reason stays quiet
		s, _ := w.Snapshot()
		ok, why := r.T.NeedsTrip(s)
		return ok && why == "ammo low"
	}
	for _, c := range []struct {
		qty  int
		want bool
	}{{141, false}, {140, true}, {20, true}} {
		if got := ammoTrip(d2.Amazon, c.qty, true); got != c.want {
			t.Errorf("Amazon with %d arrows: ammo reason %v want %v", c.qty, got, c.want)
		}
	}
	if ammoTrip(d2.Sorceress, 0, false) {
		t.Error("Sorceress without a launcher raised an ammo trip")
	}
}

// Card quivercheck (seed 6718): at 162 gold a Short Bow plus Arrows (about 93 + 81) is out of reach. The chore must not
// buy the bow alone and strand the Amazon with a bow it cannot shoot. Two classes: the bow Amazon with and without the
// gold, and a Sorceress that never buys a launcher.
func TestAmmoReservesArrowMoney(t *testing.T) {
	geartest.Need(t)
	run := func(cls d2.Class, gold int) (map[string]int, map[int]string) {
		r := newRig(t)
		w := r.W
		w.Player.Class = cls
		w.Player.Gold = gold
		w.Stock(r.Charsi, "aqv", "sbw", "cqv")
		w.Add("jav", d2.ContEquipment, 0, 0)
		w.Add("buc", d2.ContEquipment, 0, 0)
		r.T.SetAmmoPath("bow")
		rep, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true})
		if err != nil {
			t.Fatal(err)
		}
		worn := map[int]string{}
		for _, u := range w.Items {
			if u.Item.Where == d2.ContEquipment {
				worn[u.Item.Body] = w.DB.Items[u.Class].Code
			}
		}
		return rep.Bought, worn
	}
	if bought, _ := run(d2.Amazon, 162); len(bought) != 0 {
		t.Errorf("Amazon with 162 gold bought %v, want nothing (bow and arrows cost more)", bought)
	}
	if bought, _ := run(d2.Amazon, 600); bought["Short Bow"] != 1 || bought["Arrows"] != 1 {
		t.Errorf("Amazon with 600 gold bought %v, want bow and arrows", bought)
	}
	if bought, _ := run(d2.Sorceress, 600); len(bought) != 0 {
		t.Errorf("Sorceress bought %v", bought)
	}
}

// meleeHand is the base code worn in the fake world's right hand, "" when empty.
func meleeHand(r *rig) string {
	for _, u := range r.W.Items {
		if u.Item != nil && u.Item.Where == d2.ContEquipment && u.Item.Body == d2.BodyRHand {
			if b := r.Env.Data.Items[u.Class]; b != nil {
				return b.Code
			}
		}
	}
	return ""
}

// Card amameleeexit: with the knob on a broke Amazon (empty quiver, gold under the 81 gold arrow price) takes the bow
// off and keeps it in the pack; with the knob off, with the gold in hand, and for the classes without a meleeExit row
// (Sorceress, Paladin: the control builds, a stray bow stays) nothing changes. The next visit with the gold buys the
// arrows and wears the bow again.
func TestAmmoMeleeExit(t *testing.T) {
	geartest.Need(t)
	for _, c := range []struct {
		name       string
		class      d2.Class
		gold, knob int
		wantHand   string
	}{
		{"amazon broke off", d2.Amazon, 40, 0, "sbw"},
		{"amazon broke on", d2.Amazon, 40, 1, ""},
		{"amazon rich on", d2.Amazon, 600, 1, "sbw"},
		{"sorceress broke on", d2.Sorceress, 40, 1, "sbw"},
		{"paladin broke on", d2.Paladin, 40, 1, "sbw"},
	} {
		r := ammoHero(t, c.class, "bow", 0, c.gold, 0)
		r.Env.Tune.Town.AmmoMeleeExit = c.knob
		r.Env.Tune.Town.AmmoFirst = 0
		if _, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true}); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := meleeHand(r); got != c.wantHand {
			t.Errorf("%s: right hand %q, want %q", c.name, got, c.wantHand)
		}
		if r.W.Cursor != nil || r.W.UI.AnyPanelOpen() {
			t.Errorf("%s: cursor %v panels %v", c.name, r.W.Cursor, r.W.UI)
		}
	}
}

func TestAmmoMeleeExitRewear(t *testing.T) {
	geartest.Need(t)
	r := ammoHero(t, d2.Amazon, "bow", 0, 40, 0)
	r.Env.Tune.Town.AmmoMeleeExit = 1
	if _, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true}); err != nil {
		t.Fatal(err)
	}
	if meleeHand(r) != "" {
		t.Fatalf("bow still worn: %q", meleeHand(r))
	}
	r.W.Player.Gold = 600
	// A plain visit (no Ammo in the plan) still tries the arrows while the bow waits in the pack.
	rep, err := r.T.Chores(context.Background(), town.ChorePlan{})
	if err != nil {
		t.Fatal(err)
	}
	if boughtLike(rep, "Arrows") < 1 || meleeHand(r) != "sbw" {
		t.Errorf("bought %v, right hand %q, want arrows and the bow back", rep.Bought, meleeHand(r))
	}
}

// Card ammoexitreview: the default flip. With no override the Amazon (the class row) exits to melee when broke and the
// Paladin (no meleeExit row, the other class) keeps its bow; the knob override 0 is the old behaviour.
func TestAmmoMeleeExitDefault(t *testing.T) {
	geartest.Need(t)
	if got := env.DefaultTownTuning().AmmoMeleeExit; got != 1 {
		t.Fatalf("town.ammoMeleeExit default %d, want 1", got)
	}
	for _, c := range []struct {
		class    d2.Class
		wantHand string
	}{{d2.Amazon, ""}, {d2.Paladin, "sbw"}} {
		r := ammoHero(t, c.class, "bow", 0, 40, 0)
		r.Env.Tune.Town.AmmoMeleeExit = env.DefaultTownTuning().AmmoMeleeExit
		r.Env.Tune.Town.AmmoFirst = 0
		if _, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true}); err != nil {
			t.Fatal(err)
		}
		if got := meleeHand(r); got != c.wantHand {
			t.Errorf("%v: right hand %q, want %q", c.class, got, c.wantHand)
		}
	}
}

// Card ammoflip, case G1 Amazon run 129502: the purse holds 22 gold, the stash none, the bow is worn with no quiver, and
// the pack and belt hold no town portal scroll and no potion. meleeExitDue reads only the launcher, the ammo, the
// thrown stacks, the act's vendor price and purse plus stash gold (not the scroll or the potions), so the ammo chore
// takes the bow off (knob on, Amazon); the Paladin (no meleeExit row) keeps it. Gold 5 (the forced-broke row) and 22
// behave the same: both are under the 81 gold arrow price. Snapshot fields set: Player.Gold, StashGold 0, Class, the
// worn sbw, no quiver (aqv absent), pack and belt emptied of tsc, mp1 and rvs.
func TestAmmoMeleeExitNoScrollNoPotions(t *testing.T) {
	geartest.Need(t)
	for _, c := range []struct {
		class    d2.Class
		gold     int
		wantHand string
	}{
		{d2.Amazon, 22, ""}, {d2.Amazon, 5, ""}, {d2.Paladin, 22, "sbw"}, {d2.Paladin, 5, "sbw"},
	} {
		r := ammoHero(t, c.class, "bow", 0, c.gold, 0)
		r.Env.Tune.Town.AmmoMeleeExit = 1
		r.Env.Tune.Town.AmmoFirst = 0
		items := r.W.Items[:0]
		for _, u := range r.W.Items {
			if b := r.Env.Data.Items[u.Class]; u.Item != nil && b != nil {
				switch b.Code {
				case "tsc", "mp1", "rvs", "hp1", "aqv": // scroll, potions, the quiver
					continue
				}
			}
			items = append(items, u)
		}
		r.W.Items = items
		r.W.Player.StashGold = 0
		if _, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true}); err != nil {
			t.Fatalf("%v gold %d: %v", c.class, c.gold, err)
		}
		if got := meleeHand(r); got != c.wantHand {
			t.Errorf("%v gold %d: right hand %q, want %q", c.class, c.gold, got, c.wantHand)
		}
	}
}
