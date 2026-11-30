package vaultkeep

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2dctl"
)

// Dupe/loss analysis: filing the old copy of a lost-reply swap is right only if the old item left the hero. If its bytes
// are still on the hero (pack) a record would double it, so the order stays open (no dupe, no loss). Orders that no pass
// can judge (New == "" or another item in the slot) also stay open: nothing ends or destroys an item silently. The
// give-up rules of review 14 M2 and M3 are held (decision A, 2026-11-30).
func TestFix14cOldItemStillOnHero(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			d := directRig(t, class)
			unit, old := d.wearReal("head", "cap", "oldhead")
			id := d.add(1, "cap", "new")
			d.df.DropReply = true
			d.df.After = func([]d2dctl.DirectResult) { // new one worn, the old one went to the pack by hand
				delete(d.h.body, unit)
				d.mirror()
				d.ch.dead = true
			}
			d.k.EquipEnqueue(context.Background(), id, "", false)
			d.ch.reset()
			d.k.repairDirect(context.Background())
			if n := d.liveBytes(old); n != 0 {
				t.Fatalf("the old item is on the hero and was filed too: %d records", n)
			}
		})
	}
}
