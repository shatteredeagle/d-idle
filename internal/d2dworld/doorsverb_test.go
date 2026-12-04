package d2dworld

import (
	"bufio"
	"compress/gzip"
	"context"
	"os"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2map"
)

// doorStub is a Verbs that also answers the fork's "debug doors" with a recorded reply.
type doorStub struct {
	*stub
	doors *d2dctl.Doors
	err   error
	asked int
}

func (s *doorStub) Doors(context.Context, int) (*d2dctl.Doors, error) {
	s.asked++
	return s.doors, s.err
}

// cathedral is level 33 of seed 204 as d2d answered at arrival (grid of testdata/inference/204) with the doors verb's recorded
// reply (the same map on seeds 207 and 238, testdata of d2dctl), after = the room of the Inner Cloister's door is up.
func cathedral(t *testing.T, seed string, after bool) *doorStub {
	t.Helper()
	f, err := os.Open("testdata/inference/204/L33-grid-arrival.txt.gz")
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
		if l := sc.Text(); strings.Trim(l, ".#") == "" {
			rows = append(rows, l)
		}
	}
	file, cmd := "../d2dctl/testdata/doors/cathedral-seed"+seed+".txt", "debug doors"
	if after {
		cmd = "debug doors" // the second reply of the transcript is the full list beside the edge
	}
	n := 0
	if after {
		n = 1
	}
	b, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	var reply d2dctl.Reply
	seen := -1
	bs := bufio.NewScanner(b)
	for bs.Scan() {
		line := bs.Text()
		switch {
		case line == "> "+cmd:
			if seen < n+1000 {
				seen++
			}
			if seen == n {
				reply = d2dctl.Reply{}
			}
		case strings.HasPrefix(line, "> "), strings.HasPrefix(line, "#"):
			if seen == n {
				seen = n + 1000 // the next command: the reply is complete
			}
		case seen == n && strings.HasPrefix(line, "ok"):
			reply.Rest = strings.TrimSpace(strings.TrimPrefix(line, "ok"))
		case seen == n:
			reply.Lines = append(reply.Lines, line)
		}
	}
	doc, err := d2dctl.ParseDoors(&reply)
	if err != nil || len(doc.Rows) == 0 {
		t.Fatalf("%v %+v", err, doc)
	}
	s := newStub()
	s.level = "33 13.80 16.80 28 34 3996 966"
	s.rows, s.warps, s.presets, s.npc = rows, nil, nil, nil
	return &doorStub{stub: s, doors: doc}
}

func neighbourDoor(lm *d2map.LevelMap, owner, class int) (d2map.Door, bool) {
	for _, d := range lm.Doors {
		if d.Owner == owner && d.Class == class {
			return d, true
		}
	}
	return d2map.Door{}, false
}

// The Inner Cloister's door to the Cathedral is in the Inner Cloister's object list, so no preset of the Cathedral names it and
// the bot read the shared edge as plain wall for 12 s before it called it a far-side door. With the verb the world has the door
// itself, with its owner, footprint and mode, and says at once which neighbour owns a shut door against this level. Two seeds.
func TestDoorsVerbNamesTheNeighboursDoor(t *testing.T) {
	for _, seed := range []string{"207", "238"} {
		for _, after := range []bool{false, true} {
			s := cathedral(t, seed, after)
			w := New(s, Options{LayoutRead: func() bool { return true }})
			if _, err := w.Update(); err != nil {
				t.Fatal(err)
			}
			lm := w.Current()
			d, ok := neighbourDoor(lm, 32, 25)
			if !ok || !d.Verb || d.W != 9 || d.H != 1 || d.Pos != (d2map.Point{X: 71, Y: 170}) || !d.Shut() || len(d.Pair) != 1 || d.Pair[0] != 33 {
				t.Fatalf("seed %s after %v: the Inner Cloister's door: %+v (all %+v)", seed, after, d, lm.Doors)
			}
			if !lm.FarSideDoor[32] || lm.FarSideDoor[33] || len(lm.FarSideDoor) != 1 {
				t.Fatalf("seed %s after %v: far-side %v", seed, after, lm.FarSideDoor)
			}
			own := 0
			for _, d := range lm.Doors {
				if d.Owner == 0 {
					own++
				}
			}
			if own != 3 || len(lm.Doors) != 6 {
				t.Fatalf("seed %s: %d own of %d doors", seed, own, len(lm.Doors))
			}
		}
	}
}

// A door that stands open is no far-side door.
func TestDoorsVerbOpenDoorIsNotFarSide(t *testing.T) {
	s := cathedral(t, "238", true)
	for i := range s.doors.Rows {
		if s.doors.Rows[i].Class == 25 {
			s.doors.Rows[i].Mode = "ON"
		}
	}
	w := New(s, Options{LayoutRead: func() bool { return true }})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	if fs := w.Current().FarSideDoor; len(fs) != 0 {
		t.Fatalf("far-side %v for an open door", fs)
	}
}

// An unbuilt door closes its footprint in the planner grid, not only the 3 x 3 square. The recorded 9 x 1 door of class 25 is
// moved (SYNTHETIC position, the row is the recorded one) into an open stretch of the Cathedral grid, (100, 86): its footprint
// reaches x 96..104, the square only 99..101.
func TestDoorsVerbStampsTheFootprint(t *testing.T) {
	s := cathedral(t, "238", false)
	for i := range s.doors.Rows {
		if r := &s.doors.Rows[i]; r.Class == 25 {
			r.SX, r.SY, r.Owner, r.Near = 100, 86, 33, false
		}
	}
	raw := s.rows
	for _, x := range []int{96, 104} {
		if raw[86][x] != '.' {
			t.Fatalf("fixture: cell (%d,86) is not open in the engine's grid", x)
		}
	}
	w := New(s, Options{LayoutRead: func() bool { return true }})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	g := w.Current().Grid
	for _, x := range []int{96, 99, 100, 104} {
		if g.Walkable(x, 86) {
			t.Fatalf("cell (%d,86) of the 9 x 1 door's footprint reads open", x)
		}
	}
	if !g.Walkable(95, 86) || !g.Walkable(105, 86) {
		t.Fatal("the stamp is wider than the footprint")
	}
	// without the verb the 3 x 3 square of the preset leaves the ends open: the old behaviour stays the fallback
	old := cathedral(t, "238", false)
	plain := &doorStub{stub: old.stub, err: &d2dctl.CmdError{Msg: "unknown debug verb"}}
	plain.stub.mons = &d2dctl.LevelMonsters{Level: 33, ObjPresets: []d2dctl.ObjectPreset{{Class: 25, Kind: "door", X: 20.1, Y: 17.3, Room: 1, Npc: -1}}}
	w2 := New(plain, Options{LayoutRead: func() bool { return true }})
	if _, err := w2.Update(); err != nil {
		t.Fatal(err)
	}
	g2 := w2.Current().Grid
	if g2.Walkable(100, 86) || !g2.Walkable(96, 86) || !g2.Walkable(104, 86) {
		t.Fatal("fallback: the 3 x 3 square is not what the old stamp does")
	}
	if d := w2.Current().Doors; len(d) != 1 || d[0].Verb || d[0].Owner != 0 {
		t.Fatalf("fallback doors %+v", d)
	}
}

// An engine without the verb is asked once; a reply the engine cut is not used.
func TestDoorsVerbMissingOrTruncated(t *testing.T) {
	s := cathedral(t, "238", false)
	s.err, s.doors = &d2dctl.CmdError{Msg: "unknown debug verb"}, nil
	w := New(s, Options{LayoutRead: func() bool { return true }})
	for i := 0; i < 3; i++ {
		w.Refetch()
		if _, err := w.Refresh(); err != nil {
			t.Fatal(err)
		}
	}
	if s.asked != 1 {
		t.Fatalf("asked %d times", s.asked)
	}
	if lm := w.Current(); lm.FarSideDoor != nil || len(lm.Doors) != 0 {
		t.Fatalf("%+v", lm.Doors)
	}
	tr := cathedral(t, "238", false)
	tr.doors.Truncated = true
	w = New(tr, Options{LayoutRead: func() bool { return true }})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	if lm := w.Current(); lm.FarSideDoor != nil {
		t.Fatalf("a truncated list was used: %v", lm.FarSideDoor)
	}
	off := cathedral(t, "238", false)
	w = New(off, Options{})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	if off.asked != 0 {
		t.Fatal("asked with the layout read knob off")
	}
}
