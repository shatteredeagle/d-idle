package vaultcube

import (
	"errors"
	"testing"

	"d2lod-bot/internal/vault"
)

// Card cubewire: between the answer and the consume the inputs stay held, so no other path (here a player Discard)
// can take one; the consume then ends the hold in one batch. Two heroes: the desk has no build-specific rule.
func TestInputsStayHeldUntilConsumed(t *testing.T) {
	for _, hero := range []string{"sorceress", "paladin"} {
		r := newRig(t, hero)
		ids := r.put("gcs", 3, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
		r.recipe([]string{"gcs", "gcs", "gcs"}, rec("gfs", 2))
		d := r.desk()
		d.Observe(true)
		d.crash = func(s string) bool { return s == "made" }
		if _, err := d.Combine(ctx, Request{IDs: ids, Key: "h"}); !errors.Is(err, ErrPending) {
			t.Fatalf("%s: crash answered %v", hero, err)
		}
		if err := r.st.Discard(ids[0], "player"); !errors.Is(err, vault.ErrHeld) {
			t.Fatalf("%s: a held input was discarded by another path: %v", hero, err)
		}
		d.crash = nil
		if !d.Pending() {
			t.Fatalf("%s: the open order is not pending", hero)
		}
		if o := d.Resume(ctx); o == nil || o.State != Done {
			t.Fatalf("%s: resume %+v", hero, o)
		}
		if d.Pending() {
			t.Fatalf("%s: pending after the order finished", hero)
		}
		if r.live("gcs") != 0 || r.live("gfs") != 1 {
			t.Fatalf("%s: chipped %d flawed %d", hero, r.live("gcs"), r.live("gfs"))
		}
		r.noHolds()
	}
}
