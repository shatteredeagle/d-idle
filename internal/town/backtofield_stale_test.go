package town_test

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// backfieldhero: a standing town portal whose recorded source differs from the wanted level is never clicked, for every level
// (druidlev study SXDR6283: BackToField(9) took stale portal 805306369 to area 37, six times). The caller walks.
func TestBackToFieldRefusesStandingPortalFromOtherLevel(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Druid} {
		for _, wanted := range []int{9, 38} { // an ordinary level and the portal-only one
			r := newRig(t)
			w := r.W
			w.Player.Class = class
			w.Player.Area, w.PortalLevel = 2, 1
			w.Add("tsc", d2.ContInventory, 0, 0)
			ctx := context.Background()
			if err := r.T.ToTown(ctx); err != nil {
				t.Fatal(err)
			}
			w.PortalLevel = 2 // the standing portal (source area 2) is the only way the rig offers; the wanted level is another one
			w.PortalLevel = 37
			r.Mv.Calls = nil
			err := r.T.BackToField(ctx, wanted)
			if !errors.Is(err, town.ErrPortalStale) {
				t.Fatalf("class %v wanted %d: err %v, want ErrPortalStale", class, wanted, err)
			}
			if w.Player.Area == 37 || len(r.Mv.Calls) != 0 {
				t.Fatalf("class %v wanted %d: area %d calls %v: the stale portal was taken or a walk started", class, wanted, w.Player.Area, r.Mv.Calls)
			}
		}
	}
}

// The portal of this trip (source matches) still works.
func TestBackToFieldMatchingPortalStillTaken(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Druid} {
		r := newRig(t)
		w := r.W
		w.Player.Class = class
		w.Player.Area, w.PortalLevel = 2, 1
		w.Add("tsc", d2.ContInventory, 0, 0)
		ctx := context.Background()
		if err := r.T.ToTown(ctx); err != nil {
			t.Fatal(err)
		}
		w.PortalLevel = 2
		if err := r.T.BackToField(ctx, 2); err != nil || w.Player.Area != 2 {
			t.Fatalf("class %v: err %v area %d", class, err, w.Player.Area)
		}
	}
}
