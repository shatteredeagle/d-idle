package d2dworld

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2map"
)

// seed207Level27 is the Outer Cloister of exploratory sweep seed 207 as d2d answered at arrival (FIXTURE capture on a
// throwaway slot, internal/d2dworld/testdata/seed207): its grid, and the door presets of "debug levelmonsters". The door
// at cell (40.1,28.1) belongs to a room that is not built: its cells read OPEN in the grid and close when the room
// comes up (docs/probes/nav-inference-measurement-2026-12-04.md).
func seed207Level27(t *testing.T) *stub {
	t.Helper()
	dir := filepath.Join("testdata", "seed207")
	f, err := os.Open(filepath.Join(dir, "L27-debug_grid_5.txt.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	sc := bufio.NewScanner(zr)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if l := sc.Text(); l != "ok" && strings.Trim(l, ".#") == "" {
			rows = append(rows, l)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "L27-levelmonsters-objpresets.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lm d2dctl.LevelMonsters
	if err := json.Unmarshal(b, &lm); err != nil {
		t.Fatal(err)
	}
	lm.Level = 27
	s := newStub()
	s.level = "27 28.00 20.00 56 40 3000 960"
	s.rows, s.warps, s.presets, s.npc = rows, nil, nil, nil
	s.mons = &lm
	return s
}

func doorAt(lm *d2map.LevelMap, x, y int) (d2map.Door, bool) {
	for _, d := range lm.Doors {
		if d.Class == 23 && d.Pos == (d2map.Point{X: x, Y: y}) {
			return d, true
		}
	}
	return d2map.Door{}, false
}

// The door list keeps the engine's `built` and `room`: the planner needs to know which doors will appear on approach.
func TestDoorsKeepBuiltAndRoom(t *testing.T) {
	w := New(seed207Level27(t), Options{LayoutRead: func() bool { return true }})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	lm := w.Current()
	for _, c := range []struct {
		x, y, room int
		built      bool
	}{{200, 140, 26, false}, {80, 140, 23, true}, {0, 140, 21, false}} {
		d, ok := doorAt(lm, c.x, c.y)
		if !ok {
			t.Fatalf("no door at (%d,%d): %+v", c.x, c.y, lm.Doors)
		}
		if d.Built != c.built || d.Room != c.room {
			t.Fatalf("door (%d,%d): built %v room %d, want built %v room %d", c.x, c.y, d.Built, d.Room, c.built, c.room)
		}
	}
}

// A door of a room that is not up has no collision yet (its cells read open until the hero is near): the map the planner
// gets shows it closed, like it will be on approach. A built door keeps what the engine's grid says.
func TestUnbuiltDoorCellsReadClosed(t *testing.T) {
	s := seed207Level27(t)
	w := New(s, Options{LayoutRead: func() bool { return true }})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	g := w.Current().Grid
	raw := s.rows
	for _, door := range [][2]int{{200, 140}, {0, 140}} {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				x, y := door[0]+dx, door[1]+dy
				if x < 0 || y < 0 {
					continue
				}
				if g.Walkable(x, y) {
					t.Fatalf("cell (%d,%d) of the unbuilt door %v reads open", x, y, door)
				}
			}
		}
	}
	// the built door keeps the engine's cells: the gap in the arrival wall is whatever the grid says
	x, y := 80, 140
	want := raw[y][x] == '.'
	if g.Walkable(x, y) != want {
		t.Fatalf("built door cell (%d,%d): planner %v, engine %v", x, y, g.Walkable(x, y), want)
	}
	// a refetch with the same engine grid keeps the same Grid object (nav keys its planner field on it)
	before := g
	w.Refetch()
	if _, err := w.Refresh(); err != nil {
		t.Fatal(err)
	}
	if w.Current().Grid != before {
		t.Fatal("a refetch of an unchanged level replaced the grid")
	}
}

var _ = context.Background

// When the room comes up (the door is built) the stamp goes away and the engine's own cells count again; the planner
// grid never keeps a prediction the engine has replaced.
func TestDoorStampGoesWhenTheRoomIsBuilt(t *testing.T) {
	s := seed207Level27(t)
	w := New(s, Options{LayoutRead: func() bool { return true }})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	if w.Current().Grid.Walkable(200, 140) {
		t.Fatal("the unbuilt door's cell reads open")
	}
	for i := range s.mons.ObjPresets {
		if o := &s.mons.ObjPresets[i]; o.Class == 23 {
			o.Built = true
		}
	}
	if _, err := w.Refresh(); err != nil {
		t.Fatal(err)
	}
	if !w.Current().Grid.Walkable(200, 140) { // the recorded engine grid has the gap open there
		t.Fatal("the stamp of a built door stayed in the planner grid")
	}
}
