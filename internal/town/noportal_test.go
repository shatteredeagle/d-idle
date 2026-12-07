package town_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// noExitMover: the level has no waypoint of its own and no border exit from the town (Catacombs level 4, id 37); the
// chain walk (nav.Navigator.ToArea, which hops over the waypoint of Catacombs level 2) is the only way.
type noExitMover struct {
	*chainMover
}

func (m *noExitMover) ExitTo(_ context.Context, level int) error {
	m.Calls = append(m.Calls, fmt.Sprintf("exitto %d", level))
	return errors.New("nav: no exit to that level")
}

// A chicken by save-and-exit closes the town portal (slice A/B 2026-12-07: "town: no way back to level 37"). With no
// portal in the unit table the trip back goes to the level chain, for every class.
func TestBackToFieldNoPortalWalksChainToLevelWithoutWaypoint(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		r := newRig(t)
		r.W.Player.Class = class
		r.W.Player.Area = 1 // town, no portal object
		cm := &noExitMover{&chainMover{Mover: r.Mv}}
		r.T = town.New(r.Env, cm)
		r.T.UseSource(town.Source{Snapshot: r.W.Snapshot, Items: r.W.AllItems, Owner: r.W.Owner, Stats: r.W.UnitStats})
		if err := r.T.BackToField(context.Background(), 37); err != nil {
			t.Fatalf("class %v: %v (calls %v)", class, err, r.Mv.Calls)
		}
		if r.W.Player.Area != 37 || len(cm.toArea) != 1 || cm.toArea[0] != 37 {
			t.Errorf("class %v: in %d, ToArea calls %v", class, r.W.Player.Area, cm.toArea)
		}
	}
}
