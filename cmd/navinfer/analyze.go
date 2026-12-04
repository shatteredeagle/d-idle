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
	"strconv"
	"strings"

	"d2lod-bot/internal/d2map"
)

var townLevels = map[int]bool{1: true, 40: true, 75: true, 103: true, 109: true}

// Tally counts one table row.
type Tally struct {
	Levels, Pairs, TrueEdges, Linked                                        int
	PlaceWrong, PlaceSpurious, PlaceMissing                                 int
	ContactCells, ContactWrongCells, RunsOpen, RunsMissed, RunsUnprovenOnly int
	FarSide                                                                 int // linked, true edge, every cell closed
	UnprovenLevels, UnprovenStrips                                          int
	CellsChanged, CellsNewlyBlocked, CellsNewlyOpen, PathCellsClosed        int
	TargetsSealed, TargetsChecked                                           int
	DoorsUnbuilt, DoorsClosedByRoomsUp, DoorsStillOpen, DoorsAlreadyShut    int
	NeverLinked                                                             int
	StampCells, StampStayOpen, Shut5x5                                      int // 3x3 cells the stamp closes, how many of them the engine leaves open, doors shut within 5x5
	Examples                                                                []string
}

func (t *Tally) add(o *Tally) {
	t.Levels += o.Levels
	t.Pairs += o.Pairs
	t.TrueEdges += o.TrueEdges
	t.Linked += o.Linked
	t.PlaceWrong += o.PlaceWrong
	t.PlaceSpurious += o.PlaceSpurious
	t.PlaceMissing += o.PlaceMissing
	t.ContactCells += o.ContactCells
	t.ContactWrongCells += o.ContactWrongCells
	t.RunsOpen += o.RunsOpen
	t.RunsMissed += o.RunsMissed
	t.RunsUnprovenOnly += o.RunsUnprovenOnly
	t.FarSide += o.FarSide
	t.UnprovenLevels += o.UnprovenLevels
	t.UnprovenStrips += o.UnprovenStrips
	t.CellsChanged += o.CellsChanged
	t.CellsNewlyBlocked += o.CellsNewlyBlocked
	t.CellsNewlyOpen += o.CellsNewlyOpen
	t.PathCellsClosed += o.PathCellsClosed
	t.TargetsSealed += o.TargetsSealed
	t.TargetsChecked += o.TargetsChecked
	t.DoorsUnbuilt += o.DoorsUnbuilt
	t.DoorsClosedByRoomsUp += o.DoorsClosedByRoomsUp
	t.DoorsStillOpen += o.DoorsStillOpen
	t.DoorsAlreadyShut += o.DoorsAlreadyShut
	t.NeverLinked += o.NeverLinked
	t.StampCells += o.StampCells
	t.StampStayOpen += o.StampStayOpen
	t.Shut5x5 += o.Shut5x5
	for _, e := range o.Examples {
		if len(t.Examples) < 6 {
			t.Examples = append(t.Examples, e)
		}
	}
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

func open(rows []string, x, y int) bool {
	return y >= 0 && y < len(rows) && x >= 0 && x < len(rows[y]) && rows[y][x] == '.'
}

// reach floods the open cells from (sx,sy), 8-connected without cutting a blocked corner, and returns the parent map.
func reach(rows []string, sx, sy int) map[[2]int][2]int {
	if !open(rows, sx, sy) {
		found := false
		for r := 1; r < 12 && !found; r++ {
			for dy := -r; dy <= r && !found; dy++ {
				for dx := -r; dx <= r; dx++ {
					if open(rows, sx+dx, sy+dy) {
						sx, sy, found = sx+dx, sy+dy, true
						break
					}
				}
			}
		}
		if !found {
			return nil
		}
	}
	par := map[[2]int][2]int{{sx, sy}: {sx, sy}}
	q := [][2]int{{sx, sy}}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if dx == 0 && dy == 0 {
					continue
				}
				n := [2]int{c[0] + dx, c[1] + dy}
				if !open(rows, n[0], n[1]) {
					continue
				}
				if dx != 0 && dy != 0 && (!open(rows, c[0]+dx, c[1]) || !open(rows, c[0], c[1]+dy)) {
					continue
				}
				if _, ok := par[n]; !ok {
					par[n] = c
					q = append(q, n)
				}
			}
		}
	}
	return par
}

func nearestIn(par map[[2]int][2]int, x, y, r int) ([2]int, bool) {
	best, bd := [2]int{}, 1<<30
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			c := [2]int{x + dx, y + dy}
			if _, ok := par[c]; ok && dx*dx+dy*dy < bd {
				best, bd = c, dx*dx+dy*dy
			}
		}
	}
	return best, bd < 1<<30
}

func analyzeRec(rec *Rec, truth map[int]Lvl, dir string) *Tally {
	t := &Tally{Levels: 1}
	ex := func(f string, a ...any) {
		if len(t.Examples) < 6 {
			t.Examples = append(t.Examples, fmt.Sprintf("seed %d L%d: ", rec.Seed, rec.Level)+fmt.Sprintf(f, a...))
		}
	}
	L := rec.L
	edgeOf := map[int]*Edge{}
	for i := range rec.Edges {
		edgeOf[rec.Edges[i].N] = &rec.Edges[i]
	}
	botAdj := map[int][]d2map.Adjacent{}
	for _, a := range rec.Bot.Adjacent {
		botAdj[a.LevelNo] = append(botAdj[a.LevelNo], a)
	}
	botUn := map[int]bool{}
	for _, a := range rec.Bot.Unproven {
		botUn[a.LevelNo] = true
	}
	t.UnprovenStrips = len(rec.Bot.Unproven)
	if len(rec.Bot.Unproven) > 0 {
		t.UnprovenLevels = 1
	}
	seen := map[int]bool{}
	for n := range edgeOf {
		seen[n] = true
	}
	for n := range botAdj {
		seen[n] = true
	}
	for n := range botUn {
		seen[n] = true
	}
	for n := range seen {
		t.Pairs++
		e := edgeOf[n]
		adj, has := botAdj[n]
		if e == nil {
			if has || botUn[n] {
				t.PlaceSpurious++
				ex("the bot places level %d but it does not touch it (spurious placement)", n)
			}
			continue
		}
		t.TrueEdges++
		if e.LinkedAt == "no" {
			t.NeverLinked++
			continue
		}
		t.Linked++
		var openRuns [][2]int // [lo,hi) subtiles along the edge where inside and across are both open
		start := -1
		for i := 0; i <= len(e.In); i++ {
			o := i < len(e.In) && !e.In[i] && !e.Out[i]
			if o && start < 0 {
				start = i
			}
			if !o && start >= 0 {
				if i-start >= 3 {
					openRuns = append(openRuns, [2]int{e.Lo + start, e.Lo + i})
				}
				start = -1
			}
		}
		if len(openRuns) == 0 {
			t.FarSide++
			ex("to level %d: linked, true edge side %d closed on all %d cells (far-side door class); bot proven %d, unproven %v", n, e.Side, len(e.In), len(adj), botUn[n])
		}
		t.RunsOpen += len(openRuns)
		if !has && !botUn[n] {
			t.PlaceMissing++
			t.RunsMissed += len(openRuns)
			ex("touches level %d (true edge side %d) but the bot has no entry", n, e.Side)
			continue
		}
		nt := truth[n]
		tr := d2map.Rect{X: 5 * (nt.OX - L.OX), Y: 5 * (nt.OY - L.OY), W: 5 * (nt.W - e.Margin), H: 5 * (nt.H - e.Margin)}
		if has {
			if b := adj[0].Rect; b.X != tr.X || b.Y != tr.Y {
				t.PlaceWrong++
				ex("to level %d: bot rect %+v, engine rect %+v", n, b, tr)
			}
		}
		var contact []d2map.Point
		for _, a := range adj {
			for y := a.Contact.Y; y < a.Contact.Bottom(); y++ {
				for x := a.Contact.X; x < a.Contact.Right(); x++ {
					contact = append(contact, d2map.Point{X: x, Y: y})
				}
			}
		}
		along := func(p d2map.Point) (a, perp int) {
			if e.Side == 0 || e.Side == 2 {
				return p.X, p.Y
			}
			return p.Y, p.X
		}
		inRun := func(a, slack int) bool {
			for _, r := range openRuns {
				if a >= r[0]-slack && a < r[1]+slack {
					return true
				}
			}
			return false
		}
		for _, p := range contact {
			t.ContactCells++
			if a, perp := along(p); perp < e.Line-1 || perp > e.Line+1 || !inRun(a, 2) {
				t.ContactWrongCells++
			}
		}
		for _, r := range openRuns {
			hit := false
			for _, p := range contact {
				if a, _ := along(p); a >= r[0]-3 && a < r[1]+3 {
					hit = true
					break
				}
			}
			if !hit {
				if botUn[n] {
					t.RunsUnprovenOnly++
				} else {
					t.RunsMissed++
				}
				ex("to level %d: open run %v on side %d, the bot has no proven contact there", n, r, e.Side)
			}
		}
	}
	arr := readRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-arrival.txt.gz", rec.Level)))
	up := readRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-up.txt.gz", rec.Level)))
	if len(arr) == 0 || len(up) != len(arr) || rec.UpLevel != rec.Level && len(rec.Edges) > 0 {
		return t // the grid after rooms up was cut short (the collector retries; an old record may still have it)
	}
	for y := range arr {
		for x := range arr[y] {
			a, u := open(arr, x, y), open(up, x, y)
			if a != u {
				t.CellsChanged++
				if a {
					t.CellsNewlyBlocked++
				} else {
					t.CellsNewlyOpen++
				}
			}
		}
	}
	hx, hy := int(L.HX*5), int(L.HY*5)
	parA, parU := reach(arr, hx, hy), reach(up, hx, hy)
	var targets [][2]int
	for _, e := range rec.Bot.Exits {
		targets = append(targets, [2]int{e.Pos.X, e.Pos.Y})
	}
	for _, a := range rec.Bot.Adjacent {
		targets = append(targets, [2]int{a.Contact.X, a.Contact.Y})
	}
	for _, tg := range targets {
		if parA == nil {
			break
		}
		c, ok := nearestIn(parA, tg[0], tg[1], 6)
		if !ok {
			continue
		}
		t.TargetsChecked++
		if _, ok := nearestIn(parU, c[0], c[1], 0); !ok {
			t.TargetsSealed++
			ex("target %v reachable at arrival, sealed after rooms up (door or object)", tg)
			continue
		}
		for p := c; ; {
			if !open(up, p[0], p[1]) {
				t.PathCellsClosed++
			}
			q := parA[p]
			if q == p {
				break
			}
			p = q
		}
	}
	for _, d := range rec.DoorsPre {
		if d.Kind != "door" || d.Built {
			continue
		}
		t.DoorsUnbuilt++
		x, y := int(5*d.X), int(5*d.Y)
		wasOpen, nowShut := false, false
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if open(arr, x+dx, y+dy) {
					wasOpen = true
					t.StampCells++
					if !open(up, x+dx, y+dy) {
						nowShut = true
					} else {
						t.StampStayOpen++
					}
				}
			}
		}
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if open(arr, x+dx, y+dy) && !open(up, x+dx, y+dy) {
					t.Shut5x5++
					dy, dx = 3, 3
				}
			}
		}
		switch {
		case !wasOpen:
			t.DoorsAlreadyShut++
		case nowShut:
			t.DoorsClosedByRoomsUp++
		default:
			t.DoorsStillOpen++
			ex("unbuilt door (%d,%d) room %d did not shut its cells after rooms up", x, y, d.Room)
		}
	}
	return t
}

func analyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	in := fs.String("in", "", "raw dir (one subdir per seed)")
	fs.Parse(args)
	if *in == "" {
		return fmt.Errorf("need -in")
	}
	seeds, _ := filepath.Glob(filepath.Join(*in, "*", "truth.json"))
	byClass := map[string]*Tally{}
	byLevel := map[int]*Tally{}
	total := &Tally{}
	nseed := 0
	var towns []string
	for _, tj := range seeds {
		dir := filepath.Dir(tj)
		seed, _ := strconv.Atoi(filepath.Base(dir))
		var truth map[int]Lvl
		b, err := os.ReadFile(tj)
		if err != nil || json.Unmarshal(b, &truth) != nil {
			continue
		}
		recs, _ := filepath.Glob(filepath.Join(dir, "L*.json.gz"))
		if len(recs) == 0 {
			continue
		}
		nseed++
		for _, rp := range recs {
			var rec Rec
			if err := readGz(rp, &rec); err != nil || rec.Err != "" {
				continue
			}
			rec.Seed = seed
			t := analyzeRec(&rec, truth, dir)
			class := "tile exits only"
			switch {
			case townLevels[rec.Level]:
				class = "town"
			case len(rec.Edges) > 0:
				class = "walk links"
			}
			if byClass[class] == nil {
				byClass[class] = &Tally{}
			}
			byClass[class].add(t)
			if byLevel[rec.Level] == nil {
				byLevel[rec.Level] = &Tally{}
			}
			byLevel[rec.Level].add(t)
			total.add(t)
			if townLevels[rec.Level] && len(towns) < 12 {
				var npc []string
				for _, p := range rec.MonPresets {
					npc = append(npc, fmt.Sprintf("%s#%d@%.0f,%.0f room %d up=%v", p.Kind, p.ID, p.X, p.Y, p.Room, p.Up))
				}
				towns = append(towns, fmt.Sprintf("seed %d L%d: %d monster-type presets %v", seed, rec.Level, len(rec.MonPresets), npc))
			}
		}
	}
	fmt.Printf("seeds analysed: %d\n\n", nseed)
	fmt.Println("| class | level visits | pairs | true edges | linked | wrong placement | spurious | bot has none | contact cells | wrong contact cells | open runs | runs missed | runs unproven only | far-side closed |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|")
	row := func(name string, t *Tally) {
		fmt.Printf("| %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", name, t.Levels, t.Pairs, t.TrueEdges, t.Linked, t.PlaceWrong, t.PlaceSpurious, t.PlaceMissing, t.ContactCells, t.ContactWrongCells, t.RunsOpen, t.RunsMissed, t.RunsUnprovenOnly, t.FarSide)
	}
	var names []string
	for k := range byClass {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		row(k, byClass[k])
	}
	row("TOTAL", total)
	fmt.Println("\n| class | cells changed by rooms up | newly blocked | newly open | closed cells on a path to a target | targets checked | targets sealed | unbuilt doors | shut by rooms up | still open | already shut | unproven strips | levels with unproven | never linked |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|")
	r2 := func(name string, t *Tally) {
		fmt.Printf("| %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", name, t.CellsChanged, t.CellsNewlyBlocked, t.CellsNewlyOpen, t.PathCellsClosed, t.TargetsChecked, t.TargetsSealed, t.DoorsUnbuilt, t.DoorsClosedByRoomsUp, t.DoorsStillOpen, t.DoorsAlreadyShut, t.UnprovenStrips, t.UnprovenLevels, t.NeverLinked)
	}
	for _, k := range names {
		r2(k, byClass[k])
	}
	r2("TOTAL", total)
	fmt.Printf("\nDoor stamp (3x3 around an unbuilt door): %d cells would be closed, %d of them stay open in the engine's grid after rooms up (%.1f%%); doors that shut something within 5x5: %d of %d\n", total.StampCells, total.StampStayOpen, 100*float64(total.StampStayOpen)/float64(max(total.StampCells, 1)), total.Shut5x5, total.DoorsUnbuilt)
	fmt.Println("\nExamples:")
	for _, k := range names {
		for _, e := range byClass[k].Examples {
			fmt.Println("-", k+":", e)
		}
	}
	fmt.Println("\nTown monster-type presets:")
	for _, s := range towns {
		fmt.Println("-", s)
	}
	var lv []int
	for k := range byLevel {
		lv = append(lv, k)
	}
	sort.Ints(lv)
	fmt.Println("\nPer level (visits, wrong placement, spurious, none, wrong contact cells, runs missed, far-side, targets sealed, cells changed):")
	for _, k := range lv {
		t := byLevel[k]
		if t.PlaceWrong+t.PlaceSpurious+t.PlaceMissing+t.ContactWrongCells+t.RunsMissed+t.FarSide+t.TargetsSealed+t.CellsChanged == 0 {
			continue
		}
		fmt.Printf("- L%d: %d, %d, %d, %d, %d, %d, %d, %d, %d\n", k, t.Levels, t.PlaceWrong, t.PlaceSpurious, t.PlaceMissing, t.ContactWrongCells, t.RunsMissed, t.FarSide, t.TargetsSealed, t.CellsChanged)
	}
	return nil
}
