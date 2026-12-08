package town

import (
	"context"
	"errors"
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town/belt"
)

// PACKBUFFER (docs/research/pack-buffer-2026-12-05.md): spare potions in the pack on top of a full belt and the kit
// minimum. The kit is bought first (buyPotions); the spares come last in the visit, one at a time, only while the purse
// keeps resource.packBufferGold afterwards and the pack keeps resource.packBufferKeepCells free. A class that needs none
// (the plan carries BufHealing and BufMana 0) is unchanged.

// bufferWant is the spare potions still to buy: per kind, target minus what belt and pack carry, capped by the free cells.
// Empty when the plan asks no buffer, the visit is a recovery or poverty visit, or the gold is not above the floor.
func (t *Town) bufferWant(s *d2.Snapshot, plan ChorePlan) map[belt.Kind]int {
	r := t.e.Tune.Resource
	out := map[belt.Kind]int{}
	if plan.BufHealing+plan.BufMana <= 0 || plan.PotionFloor > 0 || t.potionCap > 0 || s == nil || s.Player == nil || s.Inventory == nil {
		return out
	}
	if s.Player.Gold-r.PackBufferGold < r.KitPotionGold {
		return out // not even one cheap potion above the floor
	}
	band, c := t.plan(s.Player), t.supplyCount(s)
	slots := belt.Slots(t.e.Data, s.Inventory)
	free := 1 << 20
	if lay, err := t.layout(s); err == nil {
		free = t.h.Occupancy(s.Inventory, d2.ContInventory, lay.Inventory).FreeCells() - r.PackBufferKeepCells
	}
	for _, k := range []struct {
		kind         belt.Kind
		buf, min, hv int
	}{
		{belt.HP, plan.BufHealing, max(plan.KitHealing, band.Capacity(belt.HP, slots)), c.Healing()},
		{belt.MP, plan.BufMana, max(plan.KitMana, band.Capacity(belt.MP, slots)), c.Mana()},
	} {
		if k.buf <= 0 || band.Capacity(k.kind, slots) == 0 {
			continue // a build with no column of this kind does not buy spares of it either
		}
		if n := min(k.min+k.buf-k.hv, free); n > 0 {
			out[k.kind] = n
			free -= n
		}
	}
	return out
}

// buyBuffer buys the spare potions of bufferWant, healing first, each only while the gold stays above the floor.
func (t *Town) buyBuffer(ctx context.Context, npc d2.Unit, plan ChorePlan, rep *ChoreReport) error {
	s, err := t.current()
	if err != nil {
		return err
	}
	want := t.bufferWant(s, plan)
	if len(want) == 0 {
		return nil
	}
	lay, err := t.layout(s)
	if err != nil {
		return err
	}
	stock, err := t.Stock(npc)
	if err != nil {
		return err
	}
	band, floor := t.plan(s.Player), t.e.Tune.Resource.PackBufferGold
	bought := map[belt.Kind]int{}
	for _, k := range []belt.Kind{belt.HP, belt.MP} {
		for ; want[k] > 0; want[k]-- {
			cur, err := t.current()
			if err != nil {
				return err
			}
			if k == belt.MP && t.mpCapped(cur.Player) && boughtMana(rep.Bought) >= t.tune().MPCapEarly {
				break
			}
			it, ok := t.pickPotion(stock, k, band.MaxTier(k), cur.Player.Gold-floor)
			if !ok || t.budgetHit(rep) {
				break
			}
			price, err := t.buyUnit(ctx, lay, it)
			if errors.Is(err, ErrNoMoney) {
				break
			}
			if err != nil {
				return err
			}
			rep.Spent += price
			rep.Bought[t.nameOf(it)]++
			bought[k]++
		}
	}
	if bought[belt.HP]+bought[belt.MP] > 0 {
		t.e.Log.Info(fmt.Sprintf("town: pack buffer bought %d healing, %d mana", bought[belt.HP], bought[belt.MP]), "gold", t.goldNow())
	}
	return nil
}

func (t *Town) goldNow() int {
	if s, err := t.current(); err == nil && s.Player != nil {
		return s.Player.Gold
	}
	return -1
}
