package vaultcube

import (
	"testing"

	"d2lod-bot/internal/vault"
)

// OnDone (card vaultrecipes) sees the order and the records the cube took, only for a finished order, once per call.
func TestOnDoneSeesTakenRecords(t *testing.T) {
	r := newRig(t, "sorceress")
	ids := r.put("gcs", 3, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
	r.recipe([]string{"gcs", "gcs", "gcs"}, rec("gfs", 2))
	d := r.desk()
	d.Observe(true)
	var codes []string
	var out []string
	calls := 0
	d.OnDone = func(o *Order, taken []vault.Rec) {
		calls++
		for _, x := range taken {
			codes = append(codes, x.Code)
		}
		for _, it := range o.Out {
			out = append(out, it.Code)
		}
	}
	if _, err := d.Combine(ctx, Request{IDs: ids, Key: "k"}); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || len(codes) != 3 || codes[0] != "gcs" || len(out) != 1 || out[0] != "gfs" {
		t.Errorf("calls %d taken %v out %v", calls, codes, out)
	}
	// A refused order (nothing happens) never reaches the hook.
	ids2 := r.put("r01", 2, vault.At{Tab: vault.MainTab, X: 1, Y: 0, W: 1, H: 1})
	if _, err := d.Combine(ctx, Request{IDs: ids2, Key: "k2"}); err == nil {
		t.Fatal("no recipe: want a refusal")
	}
	if calls != 1 {
		t.Errorf("a failed order called OnDone: %d", calls)
	}
}
