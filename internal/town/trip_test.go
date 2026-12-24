package town_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// portalstale: the boss stage trip enters an open portal without ToTown, so portalFrom stays at an older trip. NotePortalFrom
// fixes the source; WalkToField is the one logged walk when the portal is stale anyway. Two acts (levels 2 and 37).
func TestStalePortalNotePortalFromAndWalk(t *testing.T) {
	for _, level := range []int{2, 37} {
		r := newRig(t)
		r.W.Player.Area, r.W.PortalLevel = level, 1
		r.W.Add("tsc", d2.ContInventory, 0, 0)
		r.W.Add("tsc", d2.ContInventory, 1, 0) // a spare: level 37 has no walk home without one
		ctx := context.Background()
		if err := r.T.ToTown(ctx); err != nil {
			t.Fatal(err)
		}
		r.W.PortalLevel = level
		r.T.NotePortalFrom(level) // the bypass entry: the source is noted by hand
		if err := r.T.BackToField(ctx, level); err != nil || r.W.Player.Area != level {
			t.Fatalf("level %d: noted source, err %v area %d", level, err, r.W.Player.Area)
		}
		r.W.Player.Area = 1
		r.T.NotePortalFrom(level + 1) // stale
		if err := r.T.BackToField(ctx, level); !errors.Is(err, town.ErrPortalStale) {
			t.Fatalf("level %d: err %v, want ErrPortalStale", level, err)
		}
		cm := &noExitMover{&chainMover{Mover: r.Mv}}
		r.T = town.New(r.Env, cm)
		r.T.UseSource(town.Source{Snapshot: r.W.Snapshot, Items: r.W.AllItems, Owner: r.W.Owner, Stats: r.W.UnitStats})
		r.T.NotePortalFrom(level + 1)
		if err := r.T.WalkToField(ctx, level); err != nil || r.W.Player.Area != level {
			t.Fatalf("level %d: walk err %v area %d", level, err, r.W.Player.Area)
		}
		r.W.Player.Area = 1
		if err := r.T.WalkToField(ctx, 9999); err == nil || !strings.Contains(err.Error(), "9999") {
			t.Fatalf("unknown level: err %v", err)
		}
	}
}
