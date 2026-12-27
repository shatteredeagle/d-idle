package town_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"d2lod-bot/internal/town"
	"d2lod-bot/internal/town/sim"
)

// farSideMover is a navigator whose level chain ends at a shut far-side door and whose waypoints work only where the
// hero stands on an area listed in wp (the activated ones).
type farSideMover struct {
	*sim.Mover
	wp      map[int]bool
	toAreas []int
}

func (f *farSideMover) TakeWaypoint(_ context.Context, level int) error {
	f.Calls = append(f.Calls, fmt.Sprintf("waypoint %d", level))
	if !f.wp[f.W.Player.Area] {
		return errors.New("nav: waypoint unavailable")
	}
	f.W.Player.Area = level
	return nil
}

func (f *farSideMover) ToArea(_ context.Context, level int) error {
	f.toAreas = append(f.toAreas, level)
	return errors.New("nav: no exit to that level: cause=door_far_side")
}

// Doorbench chicken-high-7501 (2026-12-26): no scroll in the Barracks, the walk back to the Outer Cloister is a far-side
// door. The hero now walks on to Jail Level 1 and takes its waypoint home (Blood Moor, Stony Field style hop), for the
// Barracks. The rule is class-free (an area hop table, no class or build data), so one hero covers it.
func TestToTownFromTheBarracksTakesTheJailWaypoint(t *testing.T) {
	r := newRig(t)
	fm := &farSideMover{Mover: r.Mv, wp: map[int]bool{29: true}}
	r.T = town.New(r.Env, fm)
	r.T.UseSource(town.Source{Snapshot: r.W.Snapshot, Items: r.W.AllItems, Owner: r.W.Owner, Stats: r.W.UnitStats})
	r.W.Player.Area = 28
	if err := r.T.ToTown(context.Background()); err != nil {
		t.Fatalf("%v (calls %v)", err, r.Mv.Calls)
	}
	if r.W.Player.Area != 1 || len(fm.toAreas) != 0 {
		t.Errorf("arrived in %d, chain walks %v, calls %v", r.W.Player.Area, fm.toAreas, r.Mv.Calls)
	}
}

// Jail Level 1 whose waypoint cannot be used (nav.TakeWaypoint failed; an unactivated waypoint is fine, the walk opens and activates it): still ErrNoPortal-class failure (no worse than before), no loop.
func TestToTownFromTheBarracksWithoutTheJailWaypointFails(t *testing.T) {
	r := newRig(t)
	fm := &farSideMover{Mover: r.Mv, wp: map[int]bool{}}
	r.T = town.New(r.Env, fm)
	r.T.UseSource(town.Source{Snapshot: r.W.Snapshot, Items: r.W.AllItems, Owner: r.W.Owner, Stats: r.W.UnitStats})
	r.W.Player.Area = 28
	if err := r.T.ToTown(context.Background()); !errors.Is(err, town.ErrNoPortal) {
		t.Fatalf("%v, want ErrNoPortal", err)
	}
}
