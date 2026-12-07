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
)

// connectedAll reports whether all targets fall into one group on grid g (targets sharing a component join).
func connectedAll(g *bgrid, ts []target) (bool, []int) {
	if len(ts) < 2 {
		return true, nil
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
	var alone []int
	root := u.find(0)
	for i := range ts {
		if u.find(int32(i)) != root {
			alone = append(alone, i)
		}
	}
	return len(alone) == 0, alone
}

// classify walks the targets under the three collision variants: pass when they join with doors shut on the worst
// variant; door needed when only open doors join them; collision differs when only the best tile variant does; else a
// sealed pocket.
func classify(c *coll, ts []target) (string, string) {
	ok, alone := connectedAll(c.grid(vWorstShut), ts)
	if ok {
		return reasonPass, ""
	}
	detail := func(idx []int) string {
		var n []string
		for _, i := range idx {
			n = append(n, ts[i].Name)
		}
		return "apart: " + strings.Join(n, ",")
	}
	if ok, _ := connectedAll(c.grid(vWorstOpen), ts); ok {
		return reasonDoor, detail(alone)
	}
	if ok, _ := connectedAll(c.grid(vBestOpen), ts); ok {
		return reasonCollision, detail(alone)
	}
	_, alone = connectedAll(c.grid(vBestOpen), ts)
	return reasonPocket, detail(alone)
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
			ts = append(ts, target{Name: fmt.Sprintf("%s%d", sideNames[s], k), Cells: runCells(line, r)})
		}
	}
	for k, w := range t.C.Warps {
		ts = append(ts, target{Name: fmt.Sprintf("warp%d", k), Cells: warpCells(t.C, w)})
	}
	return ts
}
