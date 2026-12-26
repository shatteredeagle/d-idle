package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// ammoHero dresses the heal-belt rig as an Amazon with the quiver or thrown stack of the build ("bow": Short Bow plus
// Arrows qty; "javelin": a Javelin stack of qty) or, for the Sorceress control, no launcher at all.
func ammoHero(t *testing.T, class d2.Class, build string, qty, gold, knob int) *rig {
	r, _ := healBeltRig(t, class, gold)
	r.W.Stock(r.Charsi, "aqv", "jav")
	items := r.W.Items[:0]
	for _, u := range r.W.Items { // the rig's dagger leaves the weapon hand
		if !(u.Item != nil && u.Item.Where == d2.ContEquipment && u.Item.Body == d2.BodyRHand) {
			items = append(items, u)
		}
	}
	r.W.Items = items
	wear := func(code string, body int) d2.Unit {
		u := r.W.Add(code, d2.ContEquipment, 0, 0)
		u.Item.Body = body
		r.W.Items[len(r.W.Items)-1] = u
		return u
	}
	r.Env.Tune.Town.AmmoFirst, r.Env.Tune.Town.ClassSupply = knob, 0
	switch build {
	case "bow":
		wear("sbw", d2.BodyRHand)
		q := wear("aqv", d2.BodyLHand)
		r.W.Stats[q.Addr] = d2.Stats{70: int32(qty)}
		r.T.SetAmmoPath("bow")
	case "javelin":
		j := wear("jav", d2.BodyRHand)
		r.W.Stats[j.Addr] = d2.Stats{70: int32(qty)}
		r.T.SetAmmoPath("javelin")
	}
	return r
}

func snapOf(t *testing.T, r *rig) *d2.Snapshot {
	s, err := r.W.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Knob 0 is today: no need is ever reported. Knob 1: at or under the Amazon reserve the helper reports the restock price,
// Empty only at 0 rounds; above the reserve, and for the Sorceress control, nothing.
func TestAmmoFirstNeed(t *testing.T) {
	for _, c := range []struct {
		name      string
		class     d2.Class
		build     string
		qty, knob int
		wantPrice bool
		wantEmpty bool
	}{
		{"bow 0 off", d2.Amazon, "bow", 0, 0, false, false},
		{"bow 0 on", d2.Amazon, "bow", 0, 1, true, true},
		{"bow 50 on", d2.Amazon, "bow", 50, 1, true, false},
		{"bow 100 on", d2.Amazon, "bow", 100, 1, false, false},
		{"javelin 0 on", d2.Amazon, "javelin", 0, 1, true, true},
		{"javelin 40 on", d2.Amazon, "javelin", 40, 1, false, false},
		{"sorceress on", d2.Sorceress, "", 0, 1, false, false},
	} {
		r := ammoHero(t, c.class, c.build, c.qty, 100, c.knob)
		n := r.T.AmmoFirst(snapOf(t, r), 1)
		if c.wantPrice && c.build == "bow" && n.Gold != 81 {
			// Arrows: cost 256 x 350 / 1024 = 87 base, Charsi 960/1024: 81 gold for the full stack (V, SXA26685 bot log "Arrows" price 81)
			t.Errorf("%s: arrow restock %d gold, want 81 (350 arrows at 0.25 each x Charsi 960/1024)", c.name, n.Gold)
		}
		if (n.Gold > 0) != c.wantPrice || n.Empty != (c.wantEmpty && c.wantPrice) {
			t.Errorf("%s: need %+v, want price %v empty %v", c.name, n, c.wantPrice, c.wantEmpty)
		}
	}
}

// The Amazon arm stall: a potion-only visit with an empty quiver. Knob 0 spends the purse on potions as today; knob 1
// runs the ammo chore first and buys the Arrows at 300 and 600 gold (the fake vendor charges 256 for a stack, the game.exe price in AmmoNeed is 81); at 40 gold neither buys arrows. The Sorceress control
// has no launcher and buys no ammo whatever the knob.
func TestAmmoFirstPotionVisit(t *testing.T) {
	for _, c := range []struct {
		name       string
		class      d2.Class
		build      string
		gold, knob int
		wantAmmo   bool
	}{
		{"bow 40 off", d2.Amazon, "bow", 40, 0, false},
		{"bow 40 on", d2.Amazon, "bow", 40, 1, false},
		{"bow 300 off", d2.Amazon, "bow", 300, 0, false},
		{"bow 300 on", d2.Amazon, "bow", 300, 1, true},
		{"bow 600 on", d2.Amazon, "bow", 600, 1, true},
		{"javelin 600 on", d2.Amazon, "javelin", 600, 1, true},
		{"sorceress 600 on", d2.Sorceress, "", 600, 1, false},
	} {
		r := ammoHero(t, c.class, c.build, 0, c.gold, c.knob)
		rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true})
		if err != nil {
			t.Fatal(err)
		}
		got := boughtLike(rep, "Arrows")+boughtLike(rep, "Javelin") > 0
		if got != c.wantAmmo {
			t.Errorf("%s: bought %v, ammo bought %v want %v", c.name, rep.Bought, got, c.wantAmmo)
		}
	}
}
