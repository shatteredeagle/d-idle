package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dworld"
	"d2lod-bot/internal/d2map"
)

// Frame: every rectangle is level-relative subtiles (the level's own rectangle starts at 0,0), the frame of the bot's
// d2dworld with OriginNone. The engine's own placements come from "debug level" (act-tile origin, size in cells).

// Lvl is what "debug level" says about a level.
type Lvl struct {
	ID, W, H, OX, OY int
	HX, HY           float64 // hero cell at arrival
}

// BotView is what the bot's own World holds after its Update (and link wait) at arrival.
type BotView struct {
	Adjacent   []d2map.Adjacent
	Unproven   []d2map.Adjacent
	Pending    int
	Note       string
	LastLinked []int
	Rect       d2map.Rect
	Exits      []d2map.Exit
	Presets    []d2map.Preset
	LinkEnd    string
	LinkPolls  int
	Err        string
}

// Edge is the engine's answer along the TRUE shared edge with one neighbour: for subtile i of [Lo,Hi) the cell inside
// and the cell across, as "debug blocked" says (the hero stood where the link existed).
type Edge struct {
	N        int
	Side     int // 0 below, 1 left, 2 above, 3 right (the DRLG's directions, as d2dworld)
	Lo, Hi   int // along the edge, level-relative subtiles
	Line     int // the inside line: the row (sides 0,2) or column (1,3) of the last cell inside
	Margin   int // 1: the level rectangle is "debug level" minus one tile (the d2d grid is a tile larger), 0: as it says
	LinkedAt string
	Warped   bool
	In, Out  []bool // blocked inside, blocked across; len Hi-Lo
}

// Rec is one visit of a level.
type Rec struct {
	Seed       int
	Level      int
	Err        string
	L          Lvl
	NearbyRaw  string
	LayoutRaw  string
	WarpsRaw   string
	Bot        BotView
	Edges      []Edge
	MonPresets []d2dctl.MonsterPreset // monster-type preset units at arrival (town NPCs among them)
	DoorsPre   []d2dctl.ObjectPreset  // objpresets at arrival
	DoorsPost  []d2dctl.ObjectPreset  // after rooms up
	ObjList    []string               // debug objectlist, raw, after rooms up
	NearbyUp   string                 // nearby after the rooms were up
	LMErr      string                 // why debug levelmonsters gave nothing at arrival
	UpLevel    int                    // the level debug level named when the grid after rooms up was read (must be Level)
	Secs       float64
}

func collect(args []string) error {
	fs := flag.NewFlagSet("collect", flag.ExitOnError)
	engine := fs.String("engine", "", "lab engine binary")
	data := fs.String("data", "", "d2d data dir")
	out := fs.String("out", "", "output dir")
	seed := fs.Int("seed", 0, "map seed")
	from := fs.Int("from", 1, "first level")
	to := fs.Int("to", 132, "last level")
	linkWait := fs.Duration("linkwait", 20*time.Second, "bot link wait at arrival")
	lite := fs.Bool("lite", false, "corpus mode (docs/nav-corpus.md): no edge probes, so no warps beside edges; writes MANIFEST.json")
	fs.Parse(args)
	if *engine == "" || *data == "" || *out == "" || *seed == 0 {
		return fmt.Errorf("need -engine -data -out -seed")
	}
	dir := filepath.Join(*out, strconv.Itoa(*seed))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	home, err := os.MkdirTemp("", "navinfer_")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	os.MkdirAll(home+"/.config/d2d/save", 0o755)
	sock := home + "/d.sock"
	cmd := exec.Command("nice", "-n", "19", *engine, "--headless", "--seed", strconv.Itoa(*seed), "--data", *data, "--devctl", sock,
		"--start-name", "Ni", "--start-screen", "ingame", "--start-class", "3", "--lab-verbs")
	cmd.Env = append(os.Environ(), "HOME="+home)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() { syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM); cmd.Wait() }()
	ctx := context.Background()
	var c *d2dctl.Client
	for i := 0; i < 600; i++ {
		if _, e := os.Stat(sock); e == nil {
			if c, err = d2dctl.Dial(ctx, sock, d2dctl.Options{Timeout: 60 * time.Second}); err == nil {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	if c == nil {
		return fmt.Errorf("d2d socket did not come up: %v", err)
	}
	for i := 0; i < 300; i++ {
		if r, e := c.Do(ctx, "state"); e == nil && strings.Contains(r.Text(), "screen=ingame") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	time.Sleep(time.Second)

	// pass 1: where every level really is
	truth := map[int]Lvl{}
	for n := *from; n <= *to; n++ {
		if _, e := c.Do(ctx, fmt.Sprintf("debug goto %d", n)); e != nil {
			continue
		}
		time.Sleep(300 * time.Millisecond)
		li, e := c.Level(ctx)
		if e != nil || li.ID != n {
			continue
		}
		truth[n] = Lvl{ID: n, W: li.W, H: li.H, OX: li.OriginX, OY: li.OriginY, HX: li.X, HY: li.Y}
	}
	fmt.Printf("seed %d: %d levels exist\n", *seed, len(truth))
	tb, _ := json.Marshal(truth)
	os.WriteFile(filepath.Join(dir, "truth.json"), tb, 0o644)

	man := manifest{Seed: *seed, Mode: "full", Arrival: "setup-goto", Started: time.Now().UTC().Format(time.RFC3339)}
	if *lite {
		man.Mode = "lite"
	}
	man.Engine = fileSHA(*engine)
	// pass 2: the visit
	for n := *from; n <= *to; n++ {
		if _, ok := truth[n]; !ok {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("L%d.json.gz", n))); err == nil {
			a := len(readRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-arrival.txt.gz", n))))
			u := len(readRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-up.txt.gz", n))))
			var old Rec
			readGz(filepath.Join(dir, fmt.Sprintf("L%d.json.gz", n)), &old)
			if a > 0 && a == u && (len(old.Edges) == 0 || old.UpLevel == n) {
				continue // a resumed run; a record whose grid after rooms up was cut short is taken again
			}
		}
		t0 := time.Now()
		rec := visit(ctx, c, *seed, n, truth, *linkWait, dir, *lite)
		rec.Secs = time.Since(t0).Seconds()
		if err := writeGz(filepath.Join(dir, fmt.Sprintf("L%d.json.gz", n)), rec); err != nil {
			return err
		}
		fmt.Printf("seed %d level %d: %d edges, adj %d, unproven %d, %.0fs %s\n", *seed, n, len(rec.Edges), len(rec.Bot.Adjacent), len(rec.Bot.Unproven), rec.Secs, rec.Err)
	}
	man.Levels, man.Finished = len(truth), time.Now().UTC().Format(time.RFC3339)
	mb, _ := json.MarshalIndent(man, "", " ")
	return os.WriteFile(filepath.Join(dir, "MANIFEST.json"), append(mb, '\n'), 0o644)
}

// manifest marks a finished seed dir (the packer refuses a dir without it). Arrival "setup-goto": the arrival cell of each
// level is where `debug goto` put the hero, not a play entry, so the coverage gate never starts a crossing there.
type manifest struct {
	Seed     int
	Mode     string // full: edge probes with warps (navledger walk needs them); lite: no edge probes (the corpus)
	Engine   string // sha256 of the engine binary
	Arrival  string
	Levels   int
	Started  string
	Finished string
}

func fileSHA(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

func writeGz(path string, v any) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := gzip.NewWriter(f)
	if err := json.NewEncoder(zw).Encode(v); err != nil {
		return err
	}
	return zw.Close()
}

func writeRows(path string, rows []string) {
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	zw := gzip.NewWriter(f)
	w := bufio.NewWriter(zw)
	for _, r := range rows {
		w.WriteString(r + "\n")
	}
	w.Flush()
	zw.Close()
}

func visit(ctx context.Context, c *d2dctl.Client, seed, n int, truth map[int]Lvl, linkWait time.Duration, dir string, lite bool) *Rec {
	rec := &Rec{Seed: seed, Level: n, L: truth[n]}
	if _, err := c.Do(ctx, fmt.Sprintf("debug goto %d", n)); err != nil {
		rec.Err = "goto: " + err.Error()
		return rec
	}
	time.Sleep(500 * time.Millisecond)
	w := d2dworld.New(d2dworld.Client{Client: c}, d2dworld.Options{LinkWait: linkWait, LinkIdle: 4 * time.Second, Timeout: 30 * time.Second,
		LayoutRead: func() bool { return true }})
	if _, err := w.Update(); err != nil {
		rec.Bot.Err = err.Error()
	}
	if m := w.Current(); m != nil {
		rec.Bot.Adjacent, rec.Bot.Unproven, rec.Bot.Pending, rec.Bot.Note = m.Adjacent, m.Unproven, m.Pending, m.BorderNote
		rec.Bot.Rect, rec.Bot.Exits, rec.Bot.Presets = m.Rect, m.Exits, m.Presets
	}
	rec.Bot.LastLinked, rec.Bot.LinkEnd, rec.Bot.LinkPolls = w.LastLinked, w.LinkEnd, w.LinkPolls
	raw := func(line string) string {
		r, err := c.Do(ctx, line)
		if err != nil {
			return "err " + err.Error()
		}
		return strings.Join(r.Lines, "\n") + "\nok " + r.Rest
	}
	rec.NearbyRaw, rec.LayoutRaw, rec.WarpsRaw = raw("debug nearby"), raw("debug layout"), raw("debug warps")
	if li, err := c.Level(ctx); err == nil {
		rec.L.HX, rec.L.HY = li.X, li.Y
	}
	if rows, err := c.Grid(ctx, 5); err == nil {
		writeRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-arrival.txt.gz", n)), rows)
	}
	if lm, err := c.LevelMonsters(ctx); err == nil {
		rec.DoorsPre, rec.MonPresets = lm.ObjPresets, lm.Presets
	} else {
		rec.LMErr = err.Error()
	}
	linked := func() map[int]bool {
		m := map[int]bool{}
		if r, err := c.Debug(ctx, "nearby"); err == nil {
			for _, l := range r.Lines {
				if f := strings.Fields(l); len(f) >= 1 {
					if v, e := strconv.Atoi(f[0]); e == nil {
						m[v] = true
					}
				}
			}
		}
		return m
	}
	// the true edges to every neighbour, probed with the hero where the link exists (not in lite mode: the warps beside the
	// edges are what took most of the time and moved the hero to places no play path reaches)
	edges := trueEdges(rec.L, truth)
	if lite {
		edges = nil
	}
	for _, e := range edges {
		l := linked()
		if !l[e.N] {
			// the engine links a neighbour only near its edge: put the hero beside the middle of the edge (SETUP)
			if x, y, ok := besideEdge(rec.L, e); ok {
				if _, err := c.Do(ctx, fmt.Sprintf("debug warp %.2f %.2f", x, y)); err == nil {
					e.Warped = true
					for i := 0; i < 20 && !linked()[e.N]; i++ {
						time.Sleep(500 * time.Millisecond)
					}
				}
			}
		}
		e.LinkedAt = "no"
		if linked()[e.N] {
			e.LinkedAt = "yes"
			if e.Warped {
				e.LinkedAt = "after warp"
			}
		}
		probe(ctx, c, &e)
		rec.Edges = append(rec.Edges, e)
	}
	// rooms up: the cells that change when every room is built (SETUP verb, a writer). The warps beside the edges may have
	// carried the hero into the neighbour: stand in this level again first, and say which level the grids are of.
	c.Do(ctx, fmt.Sprintf("debug goto %d", n))
	time.Sleep(time.Second)
	c.Do(ctx, "debug rooms up")
	time.Sleep(2 * time.Second)
	if li, err := c.Level(ctx); err == nil {
		rec.UpLevel = li.ID
	}
	nArr := len(readRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-arrival.txt.gz", n))))
	for try := 0; try < 6; try++ {
		rows, err := c.Grid(ctx, 5)
		if err == nil && len(rows) >= nArr {
			writeRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-up.txt.gz", n)), rows)
			break
		}
		if err == nil && try == 5 {
			writeRows(filepath.Join(dir, fmt.Sprintf("L%d-grid-up.txt.gz", n)), rows)
		}
		time.Sleep(3 * time.Second)
	}
	if lm, err := c.LevelMonsters(ctx); err == nil {
		rec.DoorsPost = lm.ObjPresets
	}
	if r, err := c.Debug(ctx, "objectlist"); err == nil {
		rec.ObjList = r.Lines
	}
	rec.NearbyUp = raw("debug nearby")
	return rec
}

// trueEdges lists, for the level and every other level whose true rectangle touches it, the shared edge. A tile of
// margin: "debug level" says 57x41 for the 56x40 town, so both readings are tried and the first that touches wins.
func trueEdges(l Lvl, all map[int]Lvl) []Edge {
	var out []Edge
	for _, m := range all {
		if m.ID == l.ID || m.OX < 0 {
			continue
		}
		for margin := 1; margin >= 0; margin-- {
			lw, lh := l.W-margin, l.H-margin
			mw, mh := m.W-margin, m.H-margin
			xlo, xhi := max(l.OX, m.OX), min(l.OX+lw, m.OX+mw)
			ylo, yhi := max(l.OY, m.OY), min(l.OY+lh, m.OY+mh)
			var e Edge
			switch {
			case m.OY == l.OY+lh && xhi > xlo:
				e = Edge{Side: 0, Lo: 5 * (xlo - l.OX), Hi: 5 * (xhi - l.OX), Line: 5*lh - 1}
			case m.OX+mw == l.OX && yhi > ylo:
				e = Edge{Side: 1, Lo: 5 * (ylo - l.OY), Hi: 5 * (yhi - l.OY), Line: 0}
			case m.OY+mh == l.OY && xhi > xlo:
				e = Edge{Side: 2, Lo: 5 * (xlo - l.OX), Hi: 5 * (xhi - l.OX), Line: 0}
			case m.OX == l.OX+lw && yhi > ylo:
				e = Edge{Side: 3, Lo: 5 * (ylo - l.OY), Hi: 5 * (yhi - l.OY), Line: 5*lw - 1}
			default:
				continue
			}
			e.N, e.Margin = m.ID, margin
			out = append(out, e)
			break
		}
	}
	return out
}

func besideEdge(l Lvl, e Edge) (x, y float64, ok bool) {
	mid := (e.Lo + e.Hi) / 2
	in := 3
	switch e.Side {
	case 0:
		return (float64(mid) + 0.5) / 5, (float64(e.Line-in) + 0.5) / 5, true
	case 2:
		return (float64(mid) + 0.5) / 5, (float64(e.Line+in) + 0.5) / 5, true
	case 1:
		return (float64(e.Line+in) + 0.5) / 5, (float64(mid) + 0.5) / 5, true
	default:
		return (float64(e.Line-in) + 0.5) / 5, (float64(mid) + 0.5) / 5, true
	}
}

func probe(ctx context.Context, c *d2dctl.Client, e *Edge) {
	n := e.Hi - e.Lo
	e.In, e.Out = make([]bool, n), make([]bool, n)
	across := e.Line + 1
	if e.Side == 1 || e.Side == 2 {
		across = e.Line - 1
	}
	for i := 0; i < n; i++ {
		a := e.Lo + i
		var ix, iy, ox, oy int
		if e.Side == 0 || e.Side == 2 {
			ix, iy, ox, oy = a, e.Line, a, across
		} else {
			ix, iy, ox, oy = e.Line, a, across, a
		}
		bi, err1 := c.Blocked(ctx, (float64(ix)+0.5)/5, (float64(iy)+0.5)/5)
		bo, err2 := c.Blocked(ctx, (float64(ox)+0.5)/5, (float64(oy)+0.5)/5)
		e.In[i], e.Out[i] = bi || err1 != nil, bo || err2 != nil
	}
}
