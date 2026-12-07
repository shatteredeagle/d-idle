package main

import (
	"fmt"
	"sort"
	"strings"
)

// Sides as the maze link mask numbers them: 1 W, 2 E, 4 S, 8 N.
var sideNames = map[int]string{1: "W", 2: "E", 4: "S", 8: "N"}

const minRun = 3 // shortest open run on an edge line that counts as an opening (cmd/navledger: shorter is closed)

// edgeLine is the cells on the middle subtile line of a template's edge tile row or column (the edge a neighbour room
// shares), in order along the edge.
func edgeLine(c *coll, side int) []int {
	var out []int
	switch side {
	case 1, 2:
		x := 2
		if side == 2 {
			x = c.W - 3
		}
		for y := 0; y < c.H; y++ {
			out = append(out, y*c.W+x)
		}
	case 4, 8:
		y := 2
		if side == 4 {
			y = c.H - 3
		}
		for x := 0; x < c.W; x++ {
			out = append(out, y*c.W+x)
		}
	}
	return out
}

// run is an opening on an edge: offset and length in subtiles along the edge line.
type run struct{ Off, Len int }

func runsOn(g *bgrid, line []int) []run {
	var out []run
	start := -1
	for i := 0; i <= len(line); i++ {
		o := i < len(line) && g.open[line[i]]
		if o && start < 0 {
			start = i
		}
		if !o && start >= 0 {
			if i-start >= minRun {
				out = append(out, run{start, i - start})
			}
			start = -1
		}
	}
	return out
}

func runCells(line []int, r run) []int { return line[r.Off : r.Off+r.Len] }

// warpCells is the warp tile and the ring of tiles around it: the hero clicks stairs from the ground next to them.
func warpCells(c *coll, w tilePos) []int {
	var out []int
	for y := w.Y*5 - 5; y < w.Y*5+10; y++ {
		for x := w.X*5 - 5; x < w.X*5+10; x++ {
			if x >= 0 && y >= 0 && x < c.W && y < c.H {
				out = append(out, y*c.W+x)
			}
		}
	}
	return out
}

// Reason codes of a failing template or pair.
const (
	reasonPass      = ""
	reasonDoor      = "door needed"
	reasonCollision = "collision differs"
	reasonPocket    = "sealed pocket"
	reasonBridge    = "sealed pocket needs bridge row"
	reasonMissing   = "opening missing"
	reasonMisalign  = "opening misaligned"
	reasonSplit     = "split room" // openings join only through neighbours: not a failure by itself, see the generator check
)

// connectedAll reports whether one group of joined targets (targets sharing a component join) reaches every key: at
// least one opening run of each side and every warp. A second run of a side that only joins through the neighbour
// (a corridor stub on the shared edge) is not required. It returns the keys the best group misses.
func connectedAll(g *bgrid, ts []target) (bool, []string, []string) {
	keys := map[string]bool{}
	for _, t := range ts {
		keys[t.Key] = true
	}
	if len(keys) < 2 {
		return true, nil, nil
	}
	lab := labels(g)
	sets := make([]map[int32]bool, len(ts))
	for i, t := range ts {
		sets[i] = labelSet(lab, t.Cells)
	}
	u := newUF(len(ts))
	for i := range ts {
		for j := i + 1; j < len(ts); j++ {
			if meets(sets[i], sets[j]) {
				u.union(int32(i), int32(j))
			}
		}
	}
	cover := map[int32]map[string]bool{}
	for i, t := range ts {
		if len(sets[i]) == 0 {
			continue
		}
		r := u.find(int32(i))
		if cover[r] == nil {
			cover[r] = map[string]bool{}
		}
		cover[r][t.Key] = true
	}
	var best map[string]bool
	for _, c := range cover {
		if len(c) > len(best) {
			best = c
		}
	}
	var miss []string
	for k := range keys {
		if !best[k] {
			miss = append(miss, k)
		}
	}
	sort.Strings(miss)
	// A warp is sealed when its group holds no opening (or, with no openings at all, when it is not in the best group).
	var sealed []string
	for i, t := range ts {
		if !strings.HasPrefix(t.Key, "warp") {
			continue
		}
		cv := map[string]bool{}
		if len(sets[i]) > 0 {
			cv = cover[u.find(int32(i))]
		}
		open := false
		for k := range cv {
			if !strings.HasPrefix(k, "warp") {
				open = true
			}
		}
		if !open && (len(sideKeys(keys)) > 0 || !best[t.Key]) {
			sealed = append(sealed, t.Key)
		}
	}
	return len(miss) == 0, miss, sealed
}

func sideKeys(keys map[string]bool) []string {
	var out []string
	for k := range keys {
		if !strings.HasPrefix(k, "warp") {
			out = append(out, k)
		}
	}
	return out
}

// classify walks the targets under the three collision variants: pass when they join with doors shut on the worst
// variant; door needed when only open doors join them; collision differs when only the best tile variant does. Past
// that, a warp no opening reaches is a sealed pocket; openings that fall into separate groups make a split room, which
// joins only through its neighbours (maze rooms) and is a pocket for a preset level (split counts as one).
func classify(c *coll, ts []target, splitIsPocket bool) (string, string) {
	ok, miss, _ := connectedAll(c.grid(vWorstShut), ts)
	if ok {
		return reasonPass, ""
	}
	apart := "apart: " + strings.Join(miss, ",")
	if ok, _, _ := connectedAll(c.grid(vWorstOpen), ts); ok {
		return reasonDoor, apart
	}
	ok, miss, sealed := connectedAll(c.grid(vBestOpen), ts)
	if ok {
		return reasonCollision, apart
	}
	switch {
	case len(sealed) > 0:
		return reasonPocket, "sealed: " + strings.Join(sealed, ",")
	case splitIsPocket:
		return reasonPocket, "apart: " + strings.Join(miss, ",")
	}
	return reasonSplit, "apart: " + strings.Join(miss, ",")
}

// family is one maze tileset: the defs that join each other on a grid.
type family struct {
	Base   string
	Act    int
	Levels []int
	Defs   []int
	Size   [2]int
}

// defBase is a maze def's name without its mask word.
func defBase(name string) string {
	name = strings.TrimSpace(name)
	if i := strings.LastIndexByte(name, ' '); i > 0 {
		return name[:i]
	}
	return name
}

// mazeFamilies groups the maze defs: each maze level's base is the shortest base among the defs drlg-dump saw it
// use; a family holds every masked def (LevelId 0) whose base is that base or starts with it.
func mazeFamilies(l *lib, levelDefs map[int]map[int]bool) []*family {
	byBase := map[string]*family{}
	for lv, defs := range levelDefs {
		base := ""
		for d := range defs {
			p := l.tb.prestDef[d]
			if p == nil || p.LevelID != 0 {
				continue
			}
			if _, ok := maskOf(p.Name); !ok {
				continue
			}
			b := defBase(p.Name)
			if base == "" || len(b) < len(base) {
				base = b
			}
		}
		if base == "" {
			continue
		}
		f := byBase[base]
		if f == nil {
			f = &family{Base: base, Act: nameAct(base), Size: l.tb.mazeSize[lv]}
			byBase[base] = f
		}
		f.Levels = append(f.Levels, lv)
	}
	var out []*family
	for base, f := range byBase {
		for _, p := range l.tb.prest {
			if p.LevelID != 0 {
				continue
			}
			if _, ok := maskOf(p.Name); !ok {
				continue
			}
			b := defBase(p.Name)
			if b == base || strings.HasPrefix(b, base+" ") {
				f.Defs = append(f.Defs, p.Def)
			}
		}
		sort.Ints(f.Levels)
		sort.Ints(f.Defs)
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Levels[0] < out[j].Levels[0] })
	return out
}

// tmpl is one rendered maze template (def x file) with its openings.
type tmpl struct {
	Def, File int
	Name      string
	Mask      int
	C         *coll
	Runs      map[int][]run // side -> openings on the worst grid with doors open (the shape the seam check compares)
}

func (t *tmpl) id() string { return fmt.Sprintf("%d/%d", t.Def, t.File) }

// targets lists the template's openings on its linked sides and its warps.
func (t *tmpl) targets(skipSide int) []target {
	var ts []target
	for _, s := range []int{1, 2, 4, 8} {
		if t.Mask&s == 0 || s == skipSide {
			continue
		}
		line := edgeLine(t.C, s)
		for k, r := range t.Runs[s] {
			ts = append(ts, target{Name: fmt.Sprintf("%s%d", sideNames[s], k), Key: sideNames[s], Cells: runCells(line, r)})
		}
	}
	for k, w := range t.C.Warps {
		ts = append(ts, target{Name: fmt.Sprintf("warp%d", k), Key: fmt.Sprintf("warp%d", k), Cells: warpCells(t.C, w)})
	}
	return ts
}
