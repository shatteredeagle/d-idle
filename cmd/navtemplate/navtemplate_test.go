package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// collFromRows builds a template collision from subtile rows ('#' blocked, '.' open, 'd' door tile).
func collFromRows(rows ...string) *coll {
	c := &coll{W: len(rows[0]), H: len(rows)}
	c.Worst = make([]bool, c.W*c.H)
	c.Best = make([]bool, c.W*c.H)
	for y, r := range rows {
		for x, ch := range r {
			c.Worst[y*c.W+x] = ch == '#'
			c.Best[y*c.W+x] = ch == '#'
		}
	}
	return c
}

// box is an n x n tile room (n+1 tiles with the shared edge) with walls all round and openings on the given sides,
// as subtile rows.
func box(n int, sides string, shiftE int) []string {
	w := (n + 1) * 5
	rows := make([][]byte, w)
	for y := range rows {
		rows[y] = []byte(strings.Repeat(".", w))
		for x := range rows[y] {
			if x < 5 || x >= w-5 || y < 5 || y >= w-5 {
				rows[y][x] = '#'
			}
		}
	}
	mid := w/2 - 2
	for _, s := range sides {
		for k := 0; k < 5; k++ {
			for j := 0; j < 5; j++ {
				switch s {
				case 'W':
					rows[mid+k][j] = '.'
				case 'E':
					rows[mid+k+shiftE][w-5+j] = '.'
					rows[mid+k+shiftE][w-10+j] = '.'
				case 'N':
					rows[j][mid+k] = '.'
				case 'S':
					rows[w-5+j][mid+k] = '.'
				}
			}
		}
	}
	out := make([]string, w)
	for i, r := range rows {
		out[i] = string(r)
	}
	return out
}

func tmplOf(def int, mask int, rows []string) *tmpl {
	c := collFromRows(rows...)
	t := &tmpl{Def: def, Mask: mask, C: c, Runs: map[int][]run{}}
	g := c.grid(vWorstOpen)
	for _, s := range []int{1, 2, 4, 8} {
		t.Runs[s] = runsOn(g, edgeLine(c, s))
	}
	return t
}

func TestTemplateWalkPassesAndFindsAPocket(t *testing.T) {
	a := tmplOf(1, 3, box(4, "WE", 0))
	if r, d := classify(a.C, a.targets(0), false); r != reasonPass {
		t.Fatalf("an open W-E room: %q %s", r, d)
	}
	rows := box(4, "WE", 0)
	for y := range rows { // a wall across the middle splits W from E
		b := []byte(rows[y])
		b[12] = '#'
		rows[y] = string(b)
	}
	s := tmplOf(2, 3, rows)
	if r, _ := classify(s.C, s.targets(0), false); r != reasonSplit {
		t.Fatalf("a walled-off room is a split room for a maze, got %q", r)
	}
	if r, _ := classify(s.C, s.targets(0), true); r != reasonPocket {
		t.Fatalf("a walled-off preset is a pocket, got %q", r)
	}
	s.C.Doors = []tilePos{{X: 2, Y: 2}} // the wall's middle tile becomes a door: shut it blocks, open it joins
	for y := 10; y < 15; y++ {
		s.C.Worst[y*s.C.W+12], s.C.Best[y*s.C.W+12] = false, false
	}
	if r, _ := classify(s.C, s.targets(0), false); r != reasonDoor {
		t.Fatalf("a room joined only through a door: %q", r)
	}
}

func TestSealedWarpIsAPocket(t *testing.T) {
	rows := box(8, "W", 0)
	for y := range rows { // a wall at x 25 shuts off the east part of the room
		b := []byte(rows[y])
		b[25] = '#'
		rows[y] = string(b)
	}
	tp := tmplOf(3, 1, rows)
	tp.C.Warps = []tilePos{{X: 6, Y: 4}} // stairs in the shut-off part
	if r, d := classify(tp.C, tp.targets(0), false); r != reasonPocket || !strings.Contains(d, "warp0") {
		t.Fatalf("stairs no opening reaches: %q %s", r, d)
	}
	tp.C.Warps = []tilePos{{X: 2, Y: 4}}
	if r, d := classify(tp.C, tp.targets(0), false); r != reasonPass {
		t.Fatalf("stairs beside the W opening: %q %s", r, d)
	}
}

func TestSeamJoinsAlignedAndMisaligned(t *testing.T) {
	a := tmplOf(1, 2, box(4, "E", 0))
	b := tmplOf(2, 1, box(4, "W", 0))
	pc := newPairCache()
	if r := checkPair(pc, a, b, 2, 1); r.Reason != "" || !r.Aligned {
		t.Fatalf("aligned E-W pair: %+v", r)
	}
	moved := tmplOf(3, 2, box(4, "E", -8))
	if r := checkPair(pc, moved, b, 2, 1); r.Aligned || r.Reason != "" {
		t.Fatalf("an E opening 8 subtiles off still meets the floor behind the W opening: %+v", r)
	}
	corner := tmplOf(6, 2, box(4, "E", -10))
	if r := checkPair(pc, corner, b, 2, 1); r.Aligned || r.Reason != reasonMisalign || !r.OneOrd {
		t.Fatalf("an E opening in the corner meets B only with B's seam tile: %+v", r)
	}
	n := tmplOf(4, 4, box(4, "S", 0))
	s := tmplOf(5, 8, box(4, "N", 0))
	if r := checkPair(pc, n, s, 4, 8); r.Reason != "" || r.Axis != "SN" {
		t.Fatalf("aligned S-N pair: %+v", r)
	}
	if r := checkPair(pc, a, a, 2, 1); r.Reason == "" {
		// a room with only an E opening paired with itself as the W room has no W opening: it must not join
		t.Fatalf("E-only room as its own W neighbour joined: %+v", r)
	}
}

func TestMaskAndBase(t *testing.T) {
	for name, want := range map[string]int{"Act 1 - Cave NSEW": 15, "Act 1 - Cave Prev W": 1, "Act 2 - Sewer E ": 2, "Act 1 - Cave Treasure 1": 0} {
		m, _ := maskOf(strings.TrimSpace(name))
		if m != want {
			t.Errorf("%q: mask %d, want %d", name, m, want)
		}
	}
	if b := defBase("Act 1 - Cave Den Of Evil W"); b != "Act 1 - Cave Den Of Evil" {
		t.Errorf("base %q", b)
	}
}

// TestDS1DT1Render builds a 1x1-tile DS1 (2x2 cells with the edge) and a DT1 whose floor tile blocks one subtile,
// and checks the subtile order (rows stored bottom-up) and the word fields.
func TestDS1DT1Render(t *testing.T) {
	le := binary.LittleEndian
	var ds []byte
	put := func(v uint32) { ds = le.AppendUint32(ds, v) }
	put(18) // version
	put(1)  // width-1
	put(1)  // height-1
	put(0)  // act
	put(0)  // substitution type
	put(0)  // no file names
	put(1)  // walls
	put(1)  // floors
	floor := uint32(1) | 3<<8 | 5<<20
	for i := 0; i < 4; i++ { // wall layer: nothing
		put(0)
	}
	for i := 0; i < 4; i++ { // its orientations
		put(0)
	}
	put(floor) // floor (0,0) only
	put(0)
	put(0)
	put(0)
	d, err := parseDS1(ds)
	if err != nil {
		t.Fatal(err)
	}
	if d.W != 2 || d.H != 2 || wordStyle(d.Floors[0][0]) != 5 || wordSeq(d.Floors[0][0]) != 3 {
		t.Fatalf("ds1: %+v", d)
	}
	dt := make([]byte, 276+96)
	le.PutUint32(dt, 7)
	le.PutUint32(dt[4:], 6)
	le.PutUint32(dt[268:], 1)
	le.PutUint32(dt[272:], 276)
	h := dt[276:]
	le.PutUint32(h[20:], 0)
	le.PutUint32(h[24:], 5)
	le.PutUint32(h[28:], 3)
	le.PutUint32(h[32:], 1)
	h[40+0] = blockWalk // flags index 0 = subtile (0, 4): the bottom-left subtile
	tiles, err := parseDT1(dt, "t.dt1")
	if err != nil {
		t.Fatal(err)
	}
	ts := &tileSet{byKey: map[tileKey][]*dt1Tile{}}
	ts.byKey[tiles[0].Key] = []*dt1Tile{&tiles[0]}
	c := render(d, ts, renderOpts{})
	if !c.blocked(0, 4, true) || c.blocked(0, 0, true) || c.blocked(4, 4, true) {
		t.Fatalf("subtile order: (0,4) %v (0,0) %v (4,4) %v", c.blocked(0, 4, true), c.blocked(0, 0, true), c.blocked(4, 4, true))
	}
	if !c.blocked(5, 0, true) {
		t.Fatal("a cell without a floor must be blocked")
	}
}

func TestCheckFailsOnANewFailure(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.json")
	if err := writeFailing(base, []string{"tmpl:1/0:door needed", "pair:EW:1/0>2/0:sealed pocket"}); err != nil {
		t.Fatal(err)
	}
	cur := filepath.Join(dir, "cur.json")
	writeFailing(cur, []string{"tmpl:1/0:door needed"})
	if err := checkCmd([]string{"-current", cur, "-baseline", base}); err != nil {
		t.Fatalf("a fixed failure is not an error: %v", err)
	}
	writeFailing(cur, []string{"tmpl:1/0:door needed", "tmpl:9/1:sealed pocket"})
	if err := checkCmd([]string{"-current", cur, "-baseline", base}); err == nil {
		t.Fatal("a new failure must fail the check")
	}
	if err := checkCmd([]string{"-baseline", base}); err != nil {
		t.Fatalf("baseline only: %v", err)
	}
}

// TestCommittedBaselineParses keeps data/navtemplate/failing.json readable and ids-only.
func TestCommittedBaselineParses(t *testing.T) {
	ids, err := readFailing(filepath.Join("..", "..", "data", "navtemplate", "failing.json"))
	if os.IsNotExist(err) {
		t.Skip("no committed baseline")
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		f := strings.SplitN(id, ":", 2)
		if len(f) != 2 || f[0] != "preset" && f[0] != "tmpl" && f[0] != "pair" {
			t.Fatalf("not an id: %q", id)
		}
	}
}

func TestTileListOrderMatchesTheGame(t *testing.T) {
	k := tileKey{1, 5, 0}
	open, wall := dt1Tile{Key: k}, dt1Tile{Key: k}
	wall.Flags[0] = blockWalk
	fb := dt1Tile{Key: tileKey{10, 0, 0}}
	cache := map[string][]dt1Tile{"a.dt1": {open, wall}, "b.dt1": {fb}}
	ts, err := newTileSet(nil, cache, []string{"a.dt1", "b.dt1"})
	if err != nil {
		t.Fatal(err)
	}
	// No rarity: the game places the first candidate, which is the file's LAST tile of the key.
	if vs := ts.pickable(k); len(vs) != 1 || vs[0].Flags[0] != blockWalk {
		t.Fatalf("no-rarity pick should be the file's last tile of the key: %+v", vs)
	}
	// A key with no tile falls back to orientation 10 style 0 sequence 0 of the list (the appended files count).
	if vs := ts.pickable(tileKey{1, 49, 0}); len(vs) != 1 || vs[0].Key != fb.Key {
		t.Fatalf("fallback: %+v", vs)
	}
	tb := &tables{types: map[int][]string{7: {"x.dt1", "y.dt1"}}}
	if got := tb.dt1Files(7, 2); len(got) != 1+len(alwaysDT1) || got[0] != "y.dt1" || got[1] != alwaysDT1[0] {
		t.Fatalf("dt1Files: %v", got)
	}
}

func TestWarpOnlyLevelHasNoEdgeTargets(t *testing.T) {
	if !(levelRow{VisTo: []int{118, 128}}).warpOnly() || (levelRow{VisTo: []int{31, 33}, WalkTo: []int{33}}).warpOnly() || (levelRow{}).warpOnly() {
		t.Fatal("warpOnly: Vis all by warp only")
	}
	tp := tmplOf(3, 1, box(8, "WE", 0))
	tp.C.Warps = []tilePos{{X: 3, Y: 3}}
	if n := len(presetTargets(tp.C, true)); n != 3 {
		t.Fatalf("edges on: %d targets, want W, E and the warp", n)
	}
	ts := presetTargets(tp.C, false)
	if len(ts) != 1 || ts[0].Key != "warp0" {
		t.Fatalf("edges off: %+v", ts)
	}
}
