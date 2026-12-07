// Command navtable generates the Act 2 to 5 transition tables (internal/nav/transitions/act2.json .. act5.json) and the
// link list the CI test checks them against (internal/nav/testdata/transition-links.json), from the game data:
//
//	navtable -levels levels.txt -raw RAW_DIR [-out internal/nav/transitions] [-links internal/nav/testdata/transition-links.json]
//
// levels.txt is the extracted game table (Vis columns: the dungeon entrances of a level). RAW_DIR is the `navinfer
// collect` output (one subdir per seed; the engine's own warps, the true level borders that were linked, the door objects).
// A pair of levels gets a row when levels.txt lists it (Vis) or when it is a tile exit / a linked true border in at least
// half of the seeds that recorded the level. Rows built from those tables are tagged V; the gated and quest-only
// transitions of the special list below are written by hand into the generator, with the reason, tagged S (inferred).
// Act 1 (act1.json) is not touched. Stdlib only.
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

	"d2lod-bot/internal/plandata"
)

type areaInfo struct {
	Name string
	Act  int
	Town bool
}

type rec struct {
	Level int
	Err   string
	Bot   struct {
		Exits []struct {
			Dest int
			Pos  struct{ X, Y int }
		}
	}
	Edges []struct {
		N, Side, Lo, Hi, Line int
		LinkedAt              string
		In, Out               []bool
	}
	DoorsPost []struct{ Kind, Name string }
}

// levelStat is what the recorded seeds say about one level.
type levelStat struct {
	seeds int
	exits map[int]int // dest -> seeds with a tile exit to it
	edges map[int]int // neighbour -> seeds with a linked true border to it
	doors int         // seeds with at least one door object
	// pockets: seeds in which the open ground nearest the exit or border middle is an isolated pocket (component under
	// pocketMax cells while the level's largest is at least ten times it); sizes are the pocket sizes seen
	pocket map[int]int
	sizes  map[int][]int
}

const pocketMax = 400

type link struct {
	From  int    `json:"from"`
	To    int    `json:"to"`
	Src   string `json:"src"`   // vis | exit | edge: where the pair comes from
	Seeds int    `json:"seeds"` // seeds that saw it (exit or linked border); 0 = levels.txt only
	Of    int    `json:"of"`    // seeds that recorded the from level
	// Pocket is the seeds in which the exit sits in an isolated pocket of open ground (the row's kind is then bridge)
	Pocket int `json:"pocket,omitempty"`
}

type row struct {
	From, To  int
	Kind      string
	Obstacle  string
	Opener    string
	Tag, Note string
}

// special rows: what the tables cannot say by themselves. Tag S unless the note names the table that shows it.
// key is from,to; a row here replaces the generated row of the pair or adds one.
var special = []row{
	// Act 2
	{From: 40, To: 46, Kind: "waypoint", Obstacle: "none", Tag: "S", Note: "Canyon of the Magi has no walkable neighbour (levels.txt Vis lists only the seven tombs; no linked border in any seed): it opens by the red portal the Summoner's journal makes, then by its waypoint (act2hints.go, V live 2026-11-23). Route layer takes it."},
	{From: 46, To: 40, Kind: "waypoint", Obstacle: "none", Tag: "S", Note: "return by waypoint or town portal; not a walk"},
	{From: 54, To: 74, Kind: "portal", Obstacle: "none", Tag: "V", Note: "Arcane Sanctuary is entered by the portal object of Palace Cellar 3 (a portal object in 24 of 24 recorded seeds, levels.txt Vis of 74 is empty). The teleporter pads inside the Sanctuary are objects of one level, not a crossing: no row."},
	{From: 74, To: 54, Kind: "portal", Obstacle: "none", Tag: "S", Note: "no tile exit in any seed; back by the portal or a town portal"},
	{From: 66, To: 73, Kind: "portal", Obstacle: "none", Tag: "S", Note: "Duriel's Lair has no Vis and no warp in any seed: its stairs appear in the TRUE tomb after the staff is set in the orifice. The true tomb differs per seed, so all seven tombs carry the row (66 to 72)."},
	{From: 67, To: 73, Kind: "portal", Obstacle: "none", Tag: "S", Note: "see 66 to 73"},
	{From: 68, To: 73, Kind: "portal", Obstacle: "none", Tag: "S", Note: "see 66 to 73"},
	{From: 69, To: 73, Kind: "portal", Obstacle: "none", Tag: "S", Note: "see 66 to 73"},
	{From: 70, To: 73, Kind: "portal", Obstacle: "none", Tag: "S", Note: "see 66 to 73"},
	{From: 71, To: 73, Kind: "portal", Obstacle: "none", Tag: "S", Note: "see 66 to 73"},
	{From: 72, To: 73, Kind: "portal", Obstacle: "none", Tag: "S", Note: "see 66 to 73"},
	{From: 73, To: 75, Kind: "portal", Obstacle: "none", Tag: "S", Note: "act change: Tyrael's portal after Duriel, then the boat; a level change of the route layer, not a walk"},
	{From: 40, To: 50, Kind: "tile", Obstacle: "none", Tag: "V", Note: "Harem Level 1 entrance (levels.txt Vis of 40 lists 50; warp in 26 of 26 seeds). S: the guards of the palace and Jerhyn's permission gate it by quest, not by an object"},
	// Act 3
	{From: 92, To: 93, Kind: "tile", Obstacle: "door", Opener: "use", Tag: "S", Note: "Kurast Sewers Level 1: the 'sewer lever' and 'sewer stairs' objects (one each in 24 of 24 seeds) shut the way down; the lever is an object to use, the stairs follow"},
	{From: 83, To: 100, Kind: "tile", Obstacle: "breakable", Opener: "break", Tag: "S", Note: "Travincal to Durance of Hate 1: the stairs sit under the Compelling Orb ('compellingorb' object, 24 of 24 seeds); it is smashed with Khalim's Will, a quest item nav does not own. The warp is in every seed (V), the orb is S"},
	{From: 102, To: 103, Kind: "portal", Obstacle: "none", Tag: "S", Note: "Durance of Hate 3 to the Pandemonium Fortress: the red portal after Mephisto (a 'portal' object in 24 of 24 seeds); act change"},
	// Act 4
	{From: 107, To: 108, Kind: "walk", Obstacle: "none", Tag: "V", Note: "River of Flame to the Chaos Sanctuary: linked true border in every seed. S: the five seals are objects inside level 108 (120 in 24 seeds) that spawn Diablo; they gate the fight, not the crossing, and have no row"},
	{From: 108, To: 109, Kind: "portal", Obstacle: "none", Tag: "S", Note: "act change: the portal after Diablo, then Tyrael"},
	// Act 5
	{From: 109, To: 110, Kind: "gate", Obstacle: "door", Opener: "use", Tag: "S", Note: "Harrogath west gate. V: the border is walkable on the arrival grid (23 of 23 pairs) and sealed once the town's rooms are built (0 of 23): 29 cells change at the west border. S: the cause is the 'gate' object (class 449) at (4.7, 18.9), opened by use"},
	{From: 110, To: 109, Kind: "gate", Obstacle: "door", Opener: "use", Tag: "S", Note: "see 109 to 110"},
	{From: 109, To: 121, Kind: "portal", Obstacle: "none", Tag: "S", Note: "Nihlathak's Temple has no tile exit or border from any level (levels.txt Vis lists only 122): entered by the red portal Anya opens in Harrogath"},
	{From: 121, To: 109, Kind: "portal", Obstacle: "none", Tag: "S", Note: "back by the portal or a town portal"},
	{From: 132, To: 131, Kind: "portal", Obstacle: "none", Tag: "S", Note: "the Worldstone Chamber has no warp in any seed; the way back is a town portal"},
	{From: 131, To: 132, Kind: "portal", Obstacle: "none", Tag: "V", Note: "Throne of Destruction to the Worldstone Chamber: the 'The Worldstone Chamber' object (24 of 24 seeds); it opens after the last wave. levels.txt Vis lists 132 but no warp exists in any seed"},
}

func main() {
	levels := flag.String("levels", "", "extracted levels.txt")
	raw := flag.String("raw", "", "navinfer collect raw dir")
	out := flag.String("out", "internal/nav/transitions", "directory of the act tables")
	links := flag.String("links", "internal/nav/testdata/transition-links.json", "link list for the CI test")
	flag.Parse()
	if *levels == "" || *raw == "" {
		fmt.Fprintln(os.Stderr, "need -levels and -raw")
		os.Exit(2)
	}
	if err := run(*levels, *raw, *out, *links); err != nil {
		fmt.Fprintln(os.Stderr, "navtable:", err)
		os.Exit(1)
	}
}

func loadAreas() (map[int]areaInfo, error) {
	var f struct {
		Areas []struct {
			ID   int
			Name string
			Act  int
			Town bool
		}
	}
	b, err := plandata.FS.ReadFile("areas.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	m := map[int]areaInfo{}
	for _, a := range f.Areas {
		m[a.ID] = areaInfo{a.Name, a.Act, a.Town}
	}
	return m, nil
}

// readVis returns level id -> Vis neighbours (non-zero, not the level itself) from levels.txt.
func readVis(path string) (map[int][]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	var head []string
	vis := map[int][]int{}
	for sc.Scan() {
		cols := strings.Split(sc.Text(), "\t")
		if head == nil {
			head = cols
			continue
		}
		idx := map[string]int{}
		for i, h := range head {
			idx[h] = i
		}
		get := func(n string) string {
			if i, ok := idx[n]; ok && i < len(cols) {
				return cols[i]
			}
			return ""
		}
		id, err := strconv.Atoi(get("Id"))
		if err != nil || get("Name") == "Expansion" {
			continue
		}
		seen := map[int]bool{}
		for k := 0; k < 8; k++ {
			v, _ := strconv.Atoi(get("Vis" + strconv.Itoa(k)))
			if v > 0 && v != id && !seen[v] {
				seen[v] = true
				vis[id] = append(vis[id], v)
			}
		}
	}
	return vis, sc.Err()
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

// grid is the open/closed subtile grid of a level (grid after `debug rooms up`) with its connected components (8-connected,
// no corner cutting, as navinfer and navledger flood it).
type grid struct {
	rows  []string
	label [][]int32
	size  map[int32]int
	big   int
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

func newGrid(rows []string) *grid {
	g := &grid{rows: rows, size: map[int32]int{}}
	g.label = make([][]int32, len(rows))
	for y := range rows {
		g.label[y] = make([]int32, len(rows[y]))
	}
	var next int32
	var q [][2]int
	for y := range rows {
		for x := range rows[y] {
			if g.label[y][x] != 0 || !g.open(x, y) {
				continue
			}
			next++
			g.label[y][x] = next
			q = append(q[:0], [2]int{x, y})
			for len(q) > 0 {
				c := q[len(q)-1]
				q = q[:len(q)-1]
				g.size[next]++
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						nx, ny := c[0]+dx, c[1]+dy
						if (dx == 0 && dy == 0) || !g.open(nx, ny) || g.label[ny][nx] != 0 {
							continue
						}
						if dx != 0 && dy != 0 && (!g.open(c[0]+dx, c[1]) || !g.open(c[0], c[1]+dy)) {
							continue
						}
						g.label[ny][nx] = next
						q = append(q, [2]int{nx, ny})
					}
				}
			}
			g.big = max(g.big, g.size[next])
		}
	}
	return g
}

func (g *grid) open(x, y int) bool {
	return y >= 0 && y < len(g.rows) && x >= 0 && x < len(g.rows[y]) && g.rows[y][x] == '.'
}

// pocketAt is the size of the component of the open cell nearest (x,y) within r, and whether that is a pocket; ok is false
// when no open cell lies within r.
func (g *grid) pocketAt(x, y, r int) (size int, pocket, ok bool) {
	best, bd := int32(0), 1<<30
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if g.open(x+dx, y+dy) && dx*dx+dy*dy < bd {
				best, bd = g.label[y+dy][x+dx], dx*dx+dy*dy
			}
		}
	}
	if best == 0 {
		return 0, false, false
	}
	size = g.size[best]
	return size, size < pocketMax && g.big >= 10*size, true
}

func readStats(raw string) (map[int]*levelStat, int, error) {
	truth, _ := filepath.Glob(filepath.Join(raw, "*", "truth.json"))
	st := map[int]*levelStat{}
	for _, tj := range truth {
		recs, _ := filepath.Glob(filepath.Join(filepath.Dir(tj), "L*.json.gz"))
		for _, rp := range recs {
			var r rec
			if readGz(rp, &r) != nil || r.Err != "" {
				continue
			}
			s := st[r.Level]
			if s == nil {
				s = &levelStat{exits: map[int]int{}, edges: map[int]int{}, pocket: map[int]int{}, sizes: map[int][]int{}}
				st[r.Level] = s
			}
			s.seeds++
			ex, ed := map[int]bool{}, map[int]bool{}
			for _, e := range r.Bot.Exits {
				ex[e.Dest] = true
			}
			for _, e := range r.Edges {
				if e.LinkedAt == "yes" {
					ed[e.N] = true
				}
			}
			for d := range ex {
				s.exits[d]++
			}
			for d := range ed {
				s.edges[d]++
			}
			if rows := readRows(filepath.Join(filepath.Dir(rp), fmt.Sprintf("L%d-grid-up.txt.gz", r.Level))); len(rows) > 0 {
				g := newGrid(rows)
				seen := map[int]bool{}
				for _, e := range r.Bot.Exits {
					if sz, pk, _ := g.pocketAt(e.Pos.X, e.Pos.Y, 25); pk && !seen[e.Dest] {
						seen[e.Dest] = true
						s.pocket[e.Dest]++
						s.sizes[e.Dest] = append(s.sizes[e.Dest], sz)
					}
				}
				for _, e := range r.Edges {
					if e.LinkedAt != "yes" || seen[e.N] {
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
					if bestLen < 3 {
						continue
					}
					a := e.Lo + bestLo + bestLen/2
					x, y := e.Line, a
					if e.Side == 0 || e.Side == 2 {
						x, y = a, e.Line
					}
					if sz, pk, _ := g.pocketAt(x, y, 6); pk {
						seen[e.N] = true
						s.pocket[e.N]++
						s.sizes[e.N] = append(s.sizes[e.N], sz)
					}
				}
			}
			for _, d := range r.DoorsPost {
				if d.Kind == "door" || strings.EqualFold(d.Name, "door") {
					s.doors++
					break
				}
			}
		}
	}
	return st, len(truth), nil
}

func majority(k, n int) bool { return n > 0 && 2*k >= n }

func run(levelsPath, raw, outDir, linksPath string) error {
	areas, err := loadAreas()
	if err != nil {
		return err
	}
	vis, err := readVis(levelsPath)
	if err != nil {
		return err
	}
	st, nseeds, err := readStats(raw)
	if err != nil {
		return err
	}
	inRange := func(id int) bool { a, ok := areas[id]; return ok && a.Act >= 2 }
	type key [2]int
	pairs := map[key]*link{}
	add := func(a, b int, src string, seeds int) {
		if a == b || !inRange(a) || !inRange(b) || areas[a].Act != areas[b].Act && src != "vis" {
			return
		}
		k := key{a, b}
		s := st[a]
		of := 0
		if s != nil {
			of = s.seeds
		}
		if old := pairs[k]; old != nil {
			if seeds > old.Seeds {
				old.Seeds, old.Src = seeds, src
			}
			return
		}
		pairs[k] = &link{From: a, To: b, Src: src, Seeds: seeds, Of: of}
	}
	for a, vs := range vis {
		for _, b := range vs {
			add(a, b, "vis", 0)
			add(b, a, "vis", 0)
		}
	}
	for a, s := range st {
		for b, k := range s.exits {
			if majority(k, s.seeds) {
				add(a, b, "exit", k)
			}
		}
		for b, k := range s.edges {
			if majority(k, s.seeds) {
				add(a, b, "edge", k)
				if sb := st[b]; sb != nil {
					add(b, a, "edge", sb.edges[a])
				}
			}
		}
	}
	// the Vis pairs the recorded seeds confirm: take the seed count of the exit or linked border
	for k, l := range pairs {
		if s := st[k[0]]; s != nil && l.Seeds == 0 {
			if n := s.exits[k[1]]; n > 0 {
				l.Src, l.Seeds = "exit", n
			} else if n := s.edges[k[1]]; n > 0 {
				l.Src, l.Seeds = "edge", n
			}
		}
	}

	rows := map[key]row{}
	for k, l := range pairs {
		a, b := k[0], k[1]
		r := row{From: a, To: b, Kind: "walk", Obstacle: "none", Tag: "V"}
		switch l.Src {
		case "vis", "exit":
			r.Kind = "tile"
		}
		var how string
		switch {
		case l.Src == "vis" && l.Seeds == 0:
			r.Tag = "S"
			how = "levels.txt Vis only; no recorded seed shows the link"
		case l.Src == "exit":
			how = fmt.Sprintf("levels.txt Vis and the engine's warp in %d of %d seeds", l.Seeds, l.Of)
		default:
			how = fmt.Sprintf("linked true border in %d of %d seeds", l.Seeds, l.Of)
		}
		r.Note = how
		if s := st[a]; s != nil && majority(s.pocket[b], s.seeds) && r.Tag == "V" {
			sz := append([]int(nil), s.sizes[b]...)
			sort.Ints(sz)
			r.Kind = "bridge"
			r.Note += fmt.Sprintf("; V: the open ground nearest the exit is an isolated pocket (median %d cells, the level's main area is at least ten times that) in %d of %d seeds; cause U (a bridge, an object state or a grid artefact), the hero stops beside the pocket", sz[len(sz)/2], s.pocket[b], s.seeds)
			l.Pocket = s.pocket[b]
		}
		if s := st[a]; s != nil && majority(s.doors, s.seeds) {
			r.Obstacle, r.Opener = "door", "use"
			r.Note += fmt.Sprintf("; door objects on the level (%d of %d seeds), the executor opens the first one the plan meets", s.doors, s.seeds)
		}
		if l.Src == "edge" && l.Seeds < l.Of {
			r.Note += " (seed-dependent layout)"
		}
		rows[k] = r
	}
	for _, sp := range special {
		rows[key{sp.From, sp.To}] = sp
		if _, ok := pairs[key{sp.From, sp.To}]; !ok {
			switch sp.Kind {
			case "portal", "waypoint":
			default:
				pairs[key{sp.From, sp.To}] = &link{From: sp.From, To: sp.To, Src: "special"}
			}
		}
	}
	// files per act
	byAct := map[int][]row{}
	for k, r := range rows {
		byAct[areas[k[0]].Act] = append(byAct[areas[k[0]].Act], r)
	}
	for act := 2; act <= 5; act++ {
		rs := byAct[act]
		sort.Slice(rs, func(i, j int) bool {
			if rs[i].From != rs[j].From {
				return rs[i].From < rs[j].From
			}
			return rs[i].To < rs[j].To
		})
		var sb strings.Builder
		fmt.Fprintf(&sb, "{\"schema\": \"nav transition table v1: one row per directed crossing; docs/nav-transitions.md. Generated by cmd/navtable from levels.txt and %d recorded seeds; tag V = from the game tables, S = inferred\", \"act\": %d, \"rows\": [\n", nseeds, act)
		for i, r := range rs {
			units := `["presets", "snapshot"]`
			opener := r.Opener
			if opener == "" {
				opener = "none"
			}
			if r.Obstacle == "none" {
				units = "[]"
			}
			note, _ := json.Marshal(r.Note)
			sep := ","
			if i == len(rs)-1 {
				sep = ""
			}
			fmt.Fprintf(&sb, "  {\"from\": %d, \"to\": %d, \"kind\": %q, \"obstacle\": {\"kind\": %q, \"opener\": %q, \"units\": %s}, \"arrive\": %d, \"elsewhere\": \"replan\", \"tag\": %q, \"note\": %s}%s\n",
				r.From, r.To, r.Kind, r.Obstacle, opener, units, r.To, r.Tag, note, sep)
		}
		sb.WriteString("]}\n")
		if err := os.WriteFile(filepath.Join(outDir, fmt.Sprintf("act%d.json", act)), []byte(sb.String()), 0o644); err != nil {
			return err
		}
	}
	var ls []link
	for _, l := range pairs {
		ls = append(ls, *l)
	}
	sort.Slice(ls, func(i, j int) bool {
		if ls[i].From != ls[j].From {
			return ls[i].From < ls[j].From
		}
		return ls[i].To < ls[j].To
	})
	b, _ := json.MarshalIndent(map[string]any{
		"schema": "pairs of Act 2 to 5 levels that levels.txt lists (src vis), the engine warps one level shows (exit) or a linked true border (edge) in at least half of the recorded seeds; generated by cmd/navtable, checked by internal/nav TestTransitionActs25",
		"seeds":  nseeds,
		"links":  ls,
	}, "", " ")
	return os.WriteFile(linksPath, append(b, '\n'), 0o644)
}
