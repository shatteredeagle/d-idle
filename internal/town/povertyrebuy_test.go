package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
)

// Live seed 2601, 2026-12-06: a clvl 15 Paladin died, the corpse was abandoned and the poverty rebuy ran on a budget of 0
// (pack gold minus a 2000 floor nothing kept) with 21683 gold in the stash; the hero fought bare-handed. The rebuy now tops
// the pack up from the stash and spends the whole purse. Two classes.
func TestPovertyRebuyWithdrawsFromStashAndBuysAWeapon(t *testing.T) {
	for _, cls := range []d2.Class{d2.Paladin, d2.Barbarian} {
		r, c := withdrawRig(t, 190, 21683, 15, true)
		r.W.Player.Class = cls
		r.W.Player.Strength, r.W.Player.Dexterity = 90, 90
		r.W.Stock(r.Charsi, "ssd", "hax", "bsd", "scm", "mac")
		rep, err := r.T.PovertyRebuy(context.Background(), 2000)
		if err != nil {
			t.Fatalf("%v: %v", cls, err)
		}
		if len(c.moves) != 1 || c.moves[0] >= 0 {
			t.Fatalf("%v: moves %v, want one withdrawal", cls, c.moves)
		}
		s, _ := r.W.Snapshot()
		if s.Inventory.Equipped(d2.BodyRHand) == nil {
			t.Fatalf("%v: still weaponless after the poverty rebuy: %+v", cls, rep)
		}
	}
}
