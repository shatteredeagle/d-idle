package nav

import (
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
)

// Paladin seed 104 (card navsweep, docs/probes/nav-sweep-2026-12-03.md): Jail Level 2 holds the stairs down behind a chain
// of doors. After the first door (70,140) the character stood in a pocket whose only way on is the door (85,150) in the
// wall to the next pocket; the door at (115,160) leads out of THAT pocket. doorBetween took (115,160) (its nearest cell on
// the character's side is 12.6 subtiles away, inside gateDoorReach), the walk to it failed twice, the door ran out of tries
// and the step parked with cause=cut_off. nav-30-to31.json.gz is the known map of the level at the failure (D2BOT_NAV_DUMP).
func seed104(t *testing.T) (*Navigator, *d2map.LevelMap, *NavDump) {
	t.Helper()
	d, lm, err := LoadNavDump(filepath.Join("..", "d2dworld", "testdata", "seed104", "nav-30-to31.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	n := New(&env.Env{})
	n.doorFn = func(class int) bool { return class >= 13 && class <= 16 }
	return n, lm, d
}

func openDumpDoor(lm *d2map.LevelMap, p input.Point) {
	box := d2map.Rect{X: p.X - 2, Y: p.Y - 2, W: 5, H: 5}
	lm.Grid.SetBlock(box, make([]uint16, 25))
}

func unusedDoors(lm *d2map.LevelMap) []input.Point {
	var out []input.Point
	for _, p := range lm.Presets {
		if p.Kind == d2map.PresetObject && p.ID >= 13 && p.ID <= 16 && !doorAlreadyOpen(lm, p.Pos.X, p.Pos.Y) {
			out = append(out, input.Point{X: p.Pos.X, Y: p.Pos.Y})
		}
	}
	return out
}

func TestSeed104DoorChainOpensTheWallBetweenThePockets(t *testing.T) {
	n, lm, d := seed104(t)
	o := &obs{lm: lm, pos: input.Point{X: 112, Y: 148}, level: 30, snap: &d2.Snapshot{}}
	cands := n.gateCands(o, 31)
	if len(cands) == 0 {
		t.Fatal("no gate to level 31 in the dump")
	}
	at, ok := n.pickDoor(o, cands, unusedDoors(lm))
	if !ok || at != (input.Point{X: 85, Y: 150}) {
		t.Fatalf("next door %v %v, want (85,150): the wall between this pocket and the one with the door (115,160); dump err %q", at, ok, d.Err)
	}
}

// The whole chain: each pick is reachable from where the character stands once the earlier doors are open, and the gate is
// reachable at the end.
func TestSeed104DoorChainReachesTheGate(t *testing.T) {
	_, lm, _ := seed104(t)
	var n *Navigator
	pos := input.Point{X: 112, Y: 148}
	for i := 0; i < 12; i++ {
		n, _, _ = seed104(t) // fresh planner state; lm below is the shared, door-opened map
		o := &obs{lm: lm, pos: pos, level: 30, snap: &d2.Snapshot{}}
		cands := n.gateCands(o, 31)
		if _, found := n.findGate(o, 31); found {
			return
		}

		at, ok := n.pickDoor(o, cands, unusedDoors(lm))
		if !ok {
			t.Fatalf("step %d: no door to open from %v", i, pos)
		}
		// the character can walk next to the door before using it
		if _, err := n.plan(lm, pos, at, 4, nil, 0); err != nil {
			t.Fatalf("step %d: door %v is not reachable from %v: %v", i, at, pos, err)
		}
		t.Logf("step %d: from %v open %v", i, pos, at)
		openDumpDoor(lm, at)
		pos = at
	}
	t.Fatal("the gate is still cut off after 12 doors")
}

// The old rule (doorBetween alone) picked the unreachable door: kept as the regression's witness.
func TestSeed104LooseRuleAloneWouldPickTheWrongDoor(t *testing.T) {
	n, lm, _ := seed104(t)
	o := &obs{lm: lm, pos: input.Point{X: 112, Y: 148}, level: 30, snap: &d2.Snapshot{}}
	at, ok := n.doorBetween(o, n.gateCands(o, 31), unusedDoors(lm))
	if !ok || at != (input.Point{X: 115, Y: 160}) {
		t.Fatalf("the loose rule picked %v %v; the witness expects (115,160)", at, ok)
	}
}
