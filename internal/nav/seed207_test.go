package nav

import (
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
)

// Paladin seed 207 (card navsweep2, docs/probes/nav-sweep-2-2026-12-04.md): the way from the Outer Cloister to the Barracks is a
// "Door" object in the west wall (objects.txt class 23, preset at subtile (0,140), V live `debug levelmonsters` objpresets).
// While its room is not built the grid reads the gap open; once the hero stands by it the door closes the two edge columns
// (rows 138..141 read wall), the contact d2d proved (x 0, rows 140..141) has no gate left, and the old rules opened the
// door (141,82) in another wall, then (141,3), and gave up with "no exit to that level". nav-27-to28-edge-closed.json.gz is the
// map the bot held at that moment (D2BOT_NAV_DUMP).
func seed207(t *testing.T) (*Navigator, *d2map.LevelMap) {
	t.Helper()
	_, lm, err := LoadNavDump(filepath.Join("..", "d2dworld", "testdata", "seed207", "nav-27-to28-edge-closed.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	n := New(&env.Env{})
	n.doorFn = func(class int) bool { return class >= 13 && class <= 16 || class == 23 || class == 24 || class == 27 }
	return n, lm
}

func TestSeed207GapDoorIsTheContactDoor(t *testing.T) {
	n, lm := seed207(t)
	o := &obs{lm: lm, pos: input.Point{X: 2, Y: 141}, level: 27, snap: &d2.Snapshot{}}
	at, ok := n.contactDoor(o, 28)
	if !ok || at != (input.Point{X: 0, Y: 140}) {
		t.Fatalf("contact door %v %v, want the door in the gap (0,140)", at, ok)
	}
	if _, ok := n.contactDoor(o, 26); ok {
		t.Fatal("a door was offered for a level that does not touch here")
	}
	// the door was used twice: no more tries
	n.doorTried = map[d2map.Point]int{{X: 0, Y: 140}: maxDoorTries}
	if at, ok := n.contactDoor(o, 28); ok {
		t.Fatalf("a spent door was offered again: %v", at)
	}
}

// The open gap needs no door: opened cells in the contact end the offer (the door is not used a second time and shut again).
func TestSeed207OpenContactOffersNoDoor(t *testing.T) {
	n, lm := seed207(t)
	openDumpDoor(lm, input.Point{X: 1, Y: 141})
	o := &obs{lm: lm, pos: input.Point{X: 2, Y: 141}, level: 27, snap: &d2.Snapshot{}}
	if at, ok := n.contactDoor(o, 28); ok {
		t.Fatalf("door %v offered for an open contact", at)
	}
}

// The old rule (the loose pick of a door between the pockets) takes a door in another wall: the witness of the bug.
func TestSeed207OldRulePicksAnotherWall(t *testing.T) {
	n, lm := seed207(t)
	o := &obs{lm: lm, pos: input.Point{X: 2, Y: 141}, level: 27, snap: &d2.Snapshot{}}
	var doors []input.Point
	for _, p := range lm.Presets {
		if p.Kind == d2map.PresetObject && n.isDoorClass(p.ID) && !doorAlreadyOpen(lm, p.Pos.X, p.Pos.Y) {
			doors = append(doors, input.Point{X: p.Pos.X, Y: p.Pos.Y})
		}
	}
	if len(n.gateCands(o, 28)) != 0 {
		t.Fatal("the closed contact still offers a gate; the witness is stale")
	}
	if at, ok := n.pickDoor(o, n.gateCands(o, 28), doors); ok && at == (input.Point{X: 0, Y: 140}) {
		t.Fatalf("the old rule found the gap door by itself (%v): this test and contactDoor are not needed", at)
	}
}
