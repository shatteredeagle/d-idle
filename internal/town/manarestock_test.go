package town_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// restockVisit runs a potion visit for a class with one healing potion in the belt and no mana potion.
func restockVisit(t *testing.T, class d2.Class, gold, clvl int) (town.ChoreReport, string) {
	t.Helper()
	r := audit(t, gold, clvl, false)
	r.Env.Tune.Town.TPTomeMinGold = 1 << 30 // no tome is bought first (keeps the potions-first order): this test is about the caster mana restock, the tome order is sleconportal_test.go
	r.W.Player.Class = class
	r.Env.Tune.Resource.KitPotionGold, r.Env.Tune.Resource.KitTPGold = 30, 100
	r.W.Add("hp1", d2.ContBelt, 0, 0)
	r.W.Add("tsc", d2.ContInventory, 9, 3)
	var buf bytes.Buffer
	r.Env.Log = slog.New(slog.NewTextHandler(&buf, nil))
	rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true})
	if err != nil {
		t.Fatal(err)
	}
	return rep, buf.String()
}

// TASK-A: with gold for the plan the caster ends with the first mana potions and the healing plan filled (the rig's
// 4-slot belt holds 2 healing + 2 mana; its vendor prices are higher than the game's), and logs the restock.
func TestCasterBuysFirstManaBeforeHealingFill(t *testing.T) {
	rep, log := restockVisit(t, d2.Sorceress, 500, 6)
	if mp, hp := boughtLike(rep, "Mana"), boughtLike(rep, "Healing"); mp < 2 || hp < 1 {
		t.Fatalf("500 gold bought %v, want 2 mana and the missing healing potion", rep.Bought)
	}
	if !strings.Contains(log, "town: restocked mana potions") {
		t.Errorf("no restock line in %q", log)
	}
}

// With 20 gold nothing is affordable: no mana bought, and the no-mana line comes once per gold value.
func TestCasterPoorBuysNoManaAndLogs(t *testing.T) {
	rep, log := restockVisit(t, d2.Sorceress, 20, 6)
	if boughtLike(rep, "Mana") != 0 {
		t.Fatalf("20 gold bought mana: %v", rep.Bought)
	}
	if !strings.Contains(log, "caster: no mana, gold 20") {
		t.Errorf("no caster line in %q", log)
	}
}

// A second build: the Barbarian has no mana column, so the visit is the old healing fill and logs nothing about mana.
func TestMeleeBuildUnchangedByManaRestock(t *testing.T) {
	rep, log := restockVisit(t, d2.Barbarian, 300, 6)
	if boughtLike(rep, "Mana") != 0 || boughtLike(rep, "Healing") < 2 { // 3 before the potion spend cap (town.potionSpendPct 70) kept 30 percent of 300 gold
		t.Fatalf("barbarian bought %v", rep.Bought)
	}
	if strings.Contains(log, "mana") && strings.Contains(log, "restocked") || strings.Contains(log, "caster:") {
		t.Errorf("melee build logged a mana line: %q", log)
	}
}

// The mana trip follows the SoloLeveling rule (town.beltTrigger): no mana potion left in belt and pack, clvl 3, a purse
// above 500 and a tome. One mana potion left, the old 60 gold clause and the "fewer than 2" count raise no trip. A
// Paladin (mana need 0, so the old MPFirst raise never applied) trips only on zero, as before; a Barbarian (no mana
// column) never trips on mana.
func TestManaTripIsTheEmptyBeltRule(t *testing.T) {
	for _, tc := range []struct {
		name  string
		class d2.Class
		gold  int
		lvl   int // 0 = 12
		mp    int // mana potions in the belt
		tome  bool
		want  bool
	}{
		{"sorceress empty, rich, tome", d2.Sorceress, 600, 0, 0, true, true},
		{"sorceress one potion left", d2.Sorceress, 600, 0, 1, true, false},
		{"sorceress 500 is not above", d2.Sorceress, 500, 0, 0, true, false},
		{"sorceress 300 gold", d2.Sorceress, 300, 0, 0, true, false},
		{"sorceress no tome", d2.Sorceress, 600, 0, 0, false, false},
		{"paladin empty trips as before", d2.Paladin, 600, 0, 0, true, true},
		{"paladin one potion, no raise (need 0)", d2.Paladin, 600, 0, 1, true, false},
		{"barbarian empty trips (manaNeed 1 at clvl 12, barbmana2)", d2.Barbarian, 600, 0, 0, true, true},
		{"barbarian below manaFromClvl (need 0) never trips", d2.Barbarian, 600, 5, 0, true, false},
	} {
		lvl := 12
		if tc.lvl > 0 {
			lvl = tc.lvl
		}
		r := audit(t, tc.gold, lvl, false)
		r.Env.Tune.Town.BeltTrigger = 1
		r.W.Player.Class = tc.class
		r.W.Add("hp1", d2.ContBelt, 0, 0)
		r.W.Add("hp1", d2.ContBelt, 1, 0)
		r.W.Add("hp1", d2.ContBelt, 3, 0)
		if tc.mp > 0 {
			r.W.Add("mp1", d2.ContBelt, 2, 0)
		}
		if tc.tome {
			r.W.Add("tbk", d2.ContInventory, 9, 3)
		} else {
			r.W.Add("tsc", d2.ContInventory, 9, 3)
		}
		s, _ := r.W.Snapshot()
		got, why := r.T.NeedsTrip(s)
		if got2 := got && strings.Contains(why, "no mana potion"); got2 != tc.want {
			t.Errorf("%s: NeedsTrip = %v (%s), want mana trip %v", tc.name, got, why, tc.want)
		}
	}
}
