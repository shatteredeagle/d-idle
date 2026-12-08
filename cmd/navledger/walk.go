package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"d2lod-bot/internal/nav"
)

// wrec is the part of a navinfer record the walk rate needs (cmd/navinfer Rec, same JSON).
type wrec struct {
	Level   int
	Err     string
	UpLevel int
	L       struct{ HX, HY float64 }
	Edges   []struct {
		N, Side, Lo, Hi, Line int
		LinkedAt              string
		In, Out               []bool
	}
	DoorsPre  []wdoor
	DoorsPost []wdoor
	Bot       struct {
		Exits []struct {
			Dest int
			Pos  struct{ X, Y int }
		}
	}
}

type wdoor struct {
	Kind string
	X, Y float64
}

// grid is the open/closed subtile grid with its connected components (8-connected, no corner cutting, the same rule
// as navinfer's reach).
type grid struct {
	rows  []string
	w, h  int
	label []int32
}

func newGrid(rows []string) *grid {
	g := &grid{rows: rows, h: len(rows)}
	for _, r := range rows {
		g.w = max(g.w, len(r))
	}
	g.label = make([]int32, g.w*g.h)
	var next int32
	var q []int
	for i := range g.label {
		x, y := i%g.w, i/g.w
		if g.label[i] != 0 || !g.open(x, y) {
			continue
		}
		next++
		g.label[i] = next
		q = append(q[:0], i)
		for len(q) > 0 {
			c := q[len(q)-1]
			q = q[:len(q)-1]
			cx, cy := c%g.w, c/g.w
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := cx+dx, cy+dy
					if (dx == 0 && dy == 0) || !g.open(nx, ny) || g.label[ny*g.w+nx] != 0 {
						continue
					}
					if dx != 0 && dy != 0 && (!g.open(cx+dx, cy) || !g.open(cx, cy+dy)) {
						continue
					}
					g.label[ny*g.w+nx] = next
					q = append(q, ny*g.w+nx)
				}
			}
		}
	}
	return g
}

func (g *grid) open(x, y int) bool {
	return y >= 0 && y < g.h && x >= 0 && x < len(g.rows[y]) && g.rows[y][x] == '.'
}

// comp is the component of the open cell nearest to (x,y) within r (0 when none).
func (g *grid) comp(x, y, r int) int32 {
	best, bd := int32(0), 1<<30
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if g.open(x+dx, y+dy) && dx*dx+dy*dy < bd {
				best, bd = g.label[(y+dy)*g.w+x+dx], dx*dx+dy*dy
			}
		}
	}
	return best
}

// snapR is how far from a target the nearest open cell may be: tile exits sit inside the wall line (the hero walks to
// the nearest open ground and clicks), borders are on open ground.
func snapR(p point) int {
	if p.Kind == "tile exit" {
		return 25
	}
	return 6
}

// reaches reports whether any open cell within r of (x,y) is in component c: the hero walks to open ground near an exit and
// clicks it (S: the nearest cell alone can be a one-cell speck or a pocket the stairs stand in).
func (g *grid) reaches(x, y, r int, c int32) bool {
	if c == 0 {
		return false
	}
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r && g.open(x+dx, y+dy) && g.label[(y+dy)*g.w+x+dx] == c {
				return true
			}
		}
	}
	return false
}

// actTally is the per-act result of the walk with the transition table: arr is walkable at arrival, up after rooms up
// (the ledger's measure), tab the pairs the table makes walkable (a row with a door obstacle opens the level's doors), reach
// the same with any open cell near the exit counting as its approach.
type actTally struct {
	pairs, arr, up, tab, reach, notWalk int
	seeds                               map[string]bool
	levels                              map[int]bool
	visits                              int
}

type point struct {
	Label string
	Kind  string // "arrival", "tile exit", "open border", "closed border"
	X, Y  int
	N     int
}

// targets are the places a hero enters or leaves a level through: the hero's arrival cell, the tile exits and the
// middle of the longest open run of every linked true edge.
func targets(rec *wrec) (arrival point, pts []point, closed []point) {
	arrival = point{Label: "arrival", Kind: "arrival", X: int(rec.L.HX * 5), Y: int(rec.L.HY * 5)}
	nexit := map[int]int{}
	for _, e := range rec.Bot.Exits {
		nexit[e.Dest]++
		lab := fmt.Sprintf("exit>%d", e.Dest)
		if nexit[e.Dest] > 1 {
			lab += "#" + itoa(nexit[e.Dest])
		}
		pts = append(pts, point{Label: lab, Kind: "tile exit", X: e.Pos.X, Y: e.Pos.Y, N: e.Dest})
	}
	for _, e := range rec.Edges {
		if e.LinkedAt == "no" {
			continue
		}
		bestLo, bestLen, start := 0, 0, -1
		for i := 0; i <= len(e.In); i++ {
			o := i < len(e.In) && !e.In[i] && !e.Out[i]
			if o && start < 0 {
				start = i
			}
			if !o && start >= 0 {
				if i-start > bestLen {
					bestLo, bestLen = start, i-start
				}
				start = -1
			}
		}
		p := point{Label: fmt.Sprintf("border>%d", e.N), Kind: "open border", N: e.N}
		if bestLen < 3 {
			p.Kind = "closed border"
			closed = append(closed, p)
			continue
		}
		a := e.Lo + bestLo + bestLen/2
		if e.Side == 0 || e.Side == 2 {
			p.X, p.Y = a, e.Line
		} else {
			p.X, p.Y = e.Line, a
		}
		pts = append(pts, p)
	}
	return
}

type walkKey struct{ Class, Act string }

type walkTally struct {
	Pairs, Arr, Up, Doors, Snap int
}

// withDoors returns rows with the 5x5 cells around every door preset opened (what a hero that can open doors sees).
func withDoors(rows []string, doors ...[]wdoor) []string {
	out := make([][]byte, len(rows))
	for i, r := range rows {
		out[i] = []byte(r)
	}
	for _, ds := range doors {
		for _, d := range ds {
			if d.Kind != "door" {
				continue
			}
			x, y := int(5*d.X), int(5*d.Y)
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if yy, xx := y+dy, x+dx; yy >= 0 && yy < len(out) && xx >= 0 && xx < len(out[yy]) {
						out[yy][xx] = '.'
					}
				}
			}
		}
	}
	rs := make([]string, len(out))
	for i, b := range out {
		rs[i] = string(b)
	}
	return rs
}

type unwalk struct {
	Level       int
	Entry, To   string
	Seeds, Seen int
	Arr         bool // walkable at arrival (so the rooms-up grid is what seals it)
	Doors       int  // seeds where opening the level's doors connects it
}

func readGz(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	return json.NewDecoder(zr).Decode(v)
}

func readRows(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil
	}
	var out []string
	sc := bufio.NewScanner(zr)
	sc.Buffer(nil, 1<<22)
	for sc.Scan() {
		if l := sc.Text(); l != "" && l != "ok" && strings.Trim(l, ".#") == "" {
			out = append(out, l)
		}
	}
	return out
}

func levelClass(rec *wrec) string {
	switch {
	case areaByID[rec.Level].Town:
		return "town"
	case len(rec.Edges) > 0:
		return "walk-link level"
	}
	return "tile-exit level"
}

func walkCmd(args []string) error {
	fs := flag.NewFlagSet("walk", flag.ExitOnError)
	in := fs.String("in", "", "raw dir (one subdir per seed, navinfer collect output)")
	top := fs.Int("top", 60, "rows of the unwalkable list")
	fs.Parse(args)
	if *in == "" {
		return fmt.Errorf("need -in")
	}
	dirs, _ := filepath.Glob(filepath.Join(*in, "*", "truth.json"))
	byClass := map[walkKey]*walkTally{}
	unw := map[string]*unwalk{}
	var seeds, visits, skipped, closedBorders, borders, noEntry int
	rows := map[[2]int]nav.Transition{}
	for _, r := range nav.TransitionRows() {
		rows[[2]int{r.From, r.To}] = r
	}
	byAct := map[int]*actTally{}
	var noRow = map[[2]int]int{}
	for _, tj := range dirs {
		dir := filepath.Dir(tj)
		recs, _ := filepath.Glob(filepath.Join(dir, "L*.json.gz"))
		seeds++
		for _, rp := range recs {
			var rec wrec
			if readGz(rp, &rec) != nil || rec.Err != "" {
				skipped++
				continue
			}
			arr := readRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-arrival.txt.gz", rec.Level)))
			up := readRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-up.txt.gz", rec.Level)))
			if len(arr) == 0 || len(up) != len(arr) || rec.UpLevel != rec.Level && len(rec.Edges) > 0 {
				skipped++
				continue
			}
			visits++
			ga, gu := newGrid(arr), newGrid(up)
			gd := newGrid(withDoors(up, rec.DoorsPre, rec.DoorsPost))
			arrival, pts, closed := targets(&rec)
			borders += len(pts) + len(closed)
			closedBorders += len(closed)
			entries := append([]point{arrival}, pts...)
			cls := levelClass(&rec)
			act := "act " + itoa(actOf(rec.Level))
			at := byAct[actOf(rec.Level)]
			if at == nil {
				at = &actTally{seeds: map[string]bool{}, levels: map[int]bool{}}
				byAct[actOf(rec.Level)] = at
			}
			at.seeds[filepath.Base(dir)] = true
			at.levels[rec.Level] = true
			at.visits++
			for _, e := range entries {
				ea, eu, ed := ga.comp(e.X, e.Y, 12), gu.comp(e.X, e.Y, 12), gd.comp(e.X, e.Y, 12)
				for _, t := range pts {
					if t.Label == e.Label {
						continue
					}
					k := walkKey{cls + ", to " + t.Kind, act}
					wt := byClass[k]
					if wt == nil {
						wt = &walkTally{}
						byClass[k] = wt
					}
					wt.Pairs++
					okA := ea != 0 && ea == ga.comp(t.X, t.Y, snapR(t))
					okU := eu != 0 && eu == gu.comp(t.X, t.Y, snapR(t))
					okD := ed != 0 && ed == gd.comp(t.X, t.Y, snapR(t))
					if ea == 0 || eu == 0 || gu.comp(t.X, t.Y, snapR(t)) == 0 {
						noEntry++
						wt.Snap++
					}
					if okD {
						wt.Doors++
					}
					if okA {
						wt.Arr++
					}
					if okU {
						wt.Up++
					}
					doorRow, walks := false, true
					if r, ok := rows[[2]int{rec.Level, t.N}]; ok {
						doorRow = r.Obstacle.Kind == nav.ObsDoor || r.Obstacle.Kind == nav.ObsDoorOrBreakable || r.Obstacle.Kind == nav.ObsFarSideDoor
						walks = r.Kind != nav.KindPortal && r.Kind != nav.KindWaypoint
					} else if t.N != 0 {
						noRow[[2]int{rec.Level, t.N}]++
					}
					if !walks {
						at.notWalk++
					} else {
						at.pairs++
						g := gu
						ed2 := eu
						if doorRow {
							g, ed2 = gd, ed
						}
						at.arr += b2i(okA)
						at.up += b2i(okU)
						okT := okU || doorRow && okD
						at.tab += b2i(okT)
						tc := g.comp(t.X, t.Y, snapR(t))
						at.reach += b2i(okT || ed2 != 0 && g.reaches(t.X, t.Y, snapR(t), ed2) || tc != 0 && tc == ed2)
					}
					uk := fmt.Sprintf("%d|%s|%s", rec.Level, e.Label, t.Label)
					u := unw[uk]
					if u == nil {
						u = &unwalk{Level: rec.Level, Entry: e.Label, To: t.Label}
						unw[uk] = u
					}
					u.Seen++
					if !okU {
						if okD {
							u.Doors++
						}
						u.Seeds++
						u.Arr = u.Arr || okA
					}
				}
			}
		}
	}
	fmt.Printf("seeds: %d, level visits used: %d (skipped, no grid or error: %d), exits+borders seen: %d, borders with no open cell (far-side closed, excluded from pairs): %d, pair rows whose entry could not be placed on open ground: %d\n\n", seeds, visits, skipped, borders, closedBorders, noEntry)
	fmt.Println("| transition class | act | entry-exit pairs | walkable at arrival | walkable after rooms up | share up | walkable with doors opened | of pairs, an end not on open ground |\n|---|---|---|---|---|---|---|---|")
	var keys []walkKey
	for k := range byClass {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Class != keys[j].Class {
			return keys[i].Class < keys[j].Class
		}
		return keys[i].Act < keys[j].Act
	})
	tot := &walkTally{}
	for _, k := range keys {
		t := byClass[k]
		fmt.Printf("| %s | %s | %d | %d | %d | %.1f%% | %d | %d |\n", k.Class, k.Act, t.Pairs, t.Arr, t.Up, 100*float64(t.Up)/float64(max(t.Pairs, 1)), t.Doors, t.Snap)
		tot.Doors += t.Doors
		tot.Snap += t.Snap
		tot.Pairs += t.Pairs
		tot.Arr += t.Arr
		tot.Up += t.Up
	}
	fmt.Printf("| TOTAL | | %d | %d | %d | %.1f%% | %d | %d |\n", tot.Pairs, tot.Arr, tot.Up, 100*float64(tot.Up)/float64(max(tot.Pairs, 1)), tot.Doors, tot.Snap)
	fmt.Print("\nPer act, with the transition table (rows of internal/nav/transitions; a pair whose row is a portal or waypoint is not a walk and is left out):\n\n")
	fmt.Println("| act | seeds | levels | level visits | pairs | walkable at arrival | after rooms up (before) | with the table (door rows open the level's doors) | table, any open cell near the exit | pairs of non-walk rows |\n|---|---|---|---|---|---|---|---|---|---|")
	var acts []int
	for a := range byAct {
		acts = append(acts, a)
	}
	sort.Ints(acts)
	pct := func(n, d int) string { return fmt.Sprintf("%d (%.1f%%)", n, 100*float64(n)/float64(max(d, 1))) }
	for _, a := range acts {
		x := byAct[a]
		fmt.Printf("| act %d | %d | %d | %d | %d | %s | %s | %s | %s | %d |\n", a, len(x.seeds), len(x.levels), x.visits, x.pairs, pct(x.arr, x.pairs), pct(x.up, x.pairs), pct(x.tab, x.pairs), pct(x.reach, x.pairs), x.notWalk)
	}
	var nr [][2]int
	for k := range noRow {
		nr = append(nr, k)
	}
	sort.Slice(nr, func(i, j int) bool { return nr[i][0] < nr[j][0] || nr[i][0] == nr[j][0] && nr[i][1] < nr[j][1] })
	var nrs []string
	for _, k := range nr {
		nrs = append(nrs, fmt.Sprintf("%d>%d", k[0], k[1]))
	}
	fmt.Printf("\nExits and borders seen in the maps with no table row (default row): %d: %s\n", len(nr), strings.Join(nrs, " "))
	var list []*unwalk
	for _, u := range unw {
		if u.Seeds > 0 {
			list = append(list, u)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Seeds != list[j].Seeds {
			return list[i].Seeds > list[j].Seeds
		}
		return list[i].Level < list[j].Level
	})
	fmt.Printf("\nUnwalkable after rooms up: %d distinct (level, entry, exit) rows; those with seeds unwalkable out of seeds seen, top %d:\n\n", len(list), *top)
	fmt.Println("| level | name | entry | exit | unwalkable seeds | of | walkable at arrival | opens with doors (seeds) |\n|---|---|---|---|---|---|---|---|")
	for i, u := range list {
		if i >= *top {
			break
		}
		fmt.Printf("| %d | %s | %s | %s | %d | %d | %v | %d |\n", u.Level, areaLabel(u.Level), u.Entry, u.To, u.Seeds, u.Seen, u.Arr, u.Doors)
	}
	return nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
