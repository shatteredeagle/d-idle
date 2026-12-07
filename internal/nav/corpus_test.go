package nav

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// The recorded-world harness (card navexec, offline proof 1): a sim built from the `navinfer collect` raw dumps (one dir per
// seed: truth.json with every level's frame in tiles, L<n>.json.gz with the bot's own view of the level, L<n>-grid-up.txt.gz
// the engine's whole grid after `debug rooms up`). The levels are placed in one frame (tile origin x 5), the door objects of
// the record stand in the snapshot, a used door opens a 5x5 box around it (U: the real footprint is not recorded; the same
// rule as `navledger walk`), a used barrel a 3x3 box (U), and a click into a tile exit's trigger area takes the warp once the
// hero stands within warpReach of it (U: the engine's own rule is the Reach list; close enough for "does the executor get
// there"). Every level is fully known and every neighbour linked, so the unproven-strip and pending machinery of a live
// d2dworld is NOT exercised (U).

type corpusFrame struct {
	ID         int
	W, H       int
	OX, OY     int
	HX, HY     float64
	gridLoaded bool
}

type corpusObj struct {
	Class int
	Name  string
	Kind  string
	X, Y  float64
}

type corpusRec struct {
	Level   int
	Err     string
	UpLevel int
	Bot     struct {
		Exits    []d2map.Exit
		Presets  []d2map.Preset
		Adjacent []d2map.Adjacent
		Unproven []d2map.Adjacent
		Pending  int
	}
	DoorsPost []corpusObj
}

// corpusSeed is one seed, a dir or a packed sample (`<seed>.tar.gz`, docs/nav-corpus.md); levels load lazily and are cached.
// A file is read plain or gzipped: collect writes `.gz` files, a pack holds them plain.
type corpusSeed struct {
	dir    string
	name   string
	frames map[int]corpusFrame
	packed map[string][]byte // the files of a packed seed by base name; nil for a dir
	mu     sync.Mutex
	recs   map[int]*corpusRec
	rows   map[int][]string
}

// open returns the named file of the seed, plain or gzipped (name without .gz), or nil.
func (s *corpusSeed) open(name string) io.ReadCloser {
	if s.packed != nil {
		if b, ok := s.packed[name]; ok {
			return io.NopCloser(bytes.NewReader(b))
		}
		if b, ok := s.packed[name+".gz"]; ok {
			if zr, err := gzip.NewReader(bytes.NewReader(b)); err == nil {
				return zr
			}
		}
		return nil
	}
	if f, err := os.Open(filepath.Join(s.dir, name)); err == nil {
		return f
	}
	f, err := os.Open(filepath.Join(s.dir, name+".gz"))
	if err != nil {
		return nil
	}
	zr, err := gzip.NewReader(f)
	if err != nil {
		f.Close()
		return nil
	}
	return struct {
		io.Reader
		io.Closer
	}{zr, f}
}

func newCorpusSeed(dir, name string, packed map[string][]byte) (*corpusSeed, error) {
	s := &corpusSeed{dir: dir, name: name, packed: packed, frames: map[int]corpusFrame{}, recs: map[int]*corpusRec{}, rows: map[int][]string{}}
	r := s.open("truth.json")
	if r == nil {
		return nil, fmt.Errorf("%s: no truth.json", name)
	}
	defer r.Close()
	raw := map[string]corpusFrame{}
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, err
	}
	for k, f := range raw {
		id, err := strconv.Atoi(k)
		if err == nil {
			s.frames[id] = f
		}
	}
	return s, nil
}

func loadCorpusSeed(dir string) (*corpusSeed, error) {
	return newCorpusSeed(dir, filepath.Base(dir), nil)
}

// loadPackedSeed reads a `<seed>.tar.gz` (one top dir named after the seed, plain or gzipped files) into memory.
func loadPackedSeed(path string) (*corpusSeed, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files[filepath.Base(h.Name)] = b
	}
	return newCorpusSeed(path, strings.TrimSuffix(filepath.Base(path), ".tar.gz"), files)
}

// corpusSeeds loads every seed under root: dirs with a truth.json and packed `<seed>.tar.gz` files, sorted by name.
func corpusSeeds(root string) []*corpusSeed {
	dirs, _ := filepath.Glob(filepath.Join(root, "*", "truth.json"))
	packs, _ := filepath.Glob(filepath.Join(root, "*.tar.gz"))
	var out []*corpusSeed
	for _, d := range dirs {
		if s, err := loadCorpusSeed(filepath.Dir(d)); err == nil {
			out = append(out, s)
		}
	}
	for _, p := range packs {
		if s, err := loadPackedSeed(p); err == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

func (s *corpusSeed) rec(level int) *corpusRec {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.recs[level]; ok {
		return r
	}
	var r *corpusRec
	if f := s.open(fmt.Sprintf("L%d.json", level)); f != nil {
		var rr corpusRec
		if json.NewDecoder(f).Decode(&rr) == nil && rr.Err == "" {
			r = &rr
		}
		f.Close()
	}
	s.recs[level] = r
	return r
}

func (s *corpusSeed) grid(level int) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.rows[level]; ok {
		return r
	}
	var out []string
	if f := s.open(fmt.Sprintf("L%d-grid-up.txt", level)); f != nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<22)
		for sc.Scan() {
			if l := sc.Text(); l != "" && l != "ok" && strings.Trim(l, ".#") == "" {
				out = append(out, l)
			}
		}
		f.Close()
	}
	s.rows[level] = out
	return out
}

// rect is the level's rectangle in the shared subtile frame.
func (s *corpusSeed) rect(level int) (d2map.Rect, bool) {
	f, ok := s.frames[level]
	if !ok || f.W == 0 {
		return d2map.Rect{}, false
	}
	return d2map.Rect{X: f.OX * 5, Y: f.OY * 5, W: f.W * 5, H: f.H * 5}, true
}

func (s *corpusSeed) origin(level int) input.Point {
	r, _ := s.rect(level)
	return input.Point{X: r.X, Y: r.Y}
}

// corpusWorld is one built sim for a crossing from -> to with the levels it needs.
type corpusWorld struct {
	s      *sim
	from   int
	levels map[int]*simLevel
	exits  map[int][]d2map.Exit // per level, shared frame
	warps  []corpusWarp
	doors  map[uint32]d2map.Rect
	org    map[int]input.Point // per level: the origin in the sim's frame
	objs   map[int][]d2Obj     // per level: the snapshot lists the objects of the hero's own level only
}

type d2Obj struct{ Unit d2.Unit }

// setObjects puts the objects of the hero's level (still standing) into the snapshot: a door of the neighbour is in its
// own level's object list and cannot be operated from here (docs/probes/doors-verb-2026-12-04.md).
func (w *corpusWorld) setObjects() {
	cur := w.s.cur().no
	w.s.objects = w.s.objects[:0]
	for _, o := range w.objs[cur] {
		if _, standing := w.doors[o.Unit.ID]; standing {
			w.s.objects = append(w.s.objects, o.Unit)
		}
	}
}

type corpusWarp struct {
	exit  d2map.Exit
	level int
}

// warpReach is how near (subtiles) the hero must stand to a tile exit whose trigger area was clicked for the warp to fire.
const warpReach = 6.0

func offsetExit(e d2map.Exit, o input.Point) d2map.Exit {
	e.Pos = d2map.Point{X: e.Pos.X + o.X, Y: e.Pos.Y + o.Y}
	e.Click = d2map.Point{X: e.Click.X + o.X, Y: e.Click.Y + o.Y}
	e.HasExact = false
	if e.Trigger != nil {
		t := &d2map.Trigger{Truncated: e.Trigger.Truncated}
		for _, r := range e.Trigger.Click {
			t.Click = append(t.Click, d2map.TriggerRun{Y: r.Y + o.Y, X0: r.X0 + o.X, X1: r.X1 + o.X})
		}
		for _, r := range e.Trigger.Reach {
			t.Reach = append(t.Reach, d2map.TriggerRun{Y: r.Y + o.Y, X0: r.X0 + o.X, X1: r.X1 + o.X})
		}
		e.Trigger = t
	}
	return e
}

// actOfLevel is the act of a level id (levels.txt ranges).
func actOfLevel(l int) int {
	switch {
	case l <= 39:
		return 1
	case l <= 74:
		return 2
	case l <= 102:
		return 3
	case l <= 108:
		return 4
	}
	return 5
}

// buildWorld lays out from, its walk neighbours of the same act and the destinations of its tile exits. It reports false
// when the from level has no record or grid, or a destination overlaps it in the shared frame.
func (s *corpusSeed) buildWorld(from int) (*corpusWorld, bool) {
	fr := s.rec(from)
	frect, ok := s.rect(from)
	if fr == nil || !ok || len(s.grid(from)) != frect.H {
		return nil, false
	}
	include := []int{from}
	seen := map[int]bool{from: true}
	for id := range s.frames {
		if seen[id] || actOfLevel(id) != actOfLevel(from) {
			continue
		}
		r, ok := s.rect(id)
		if !ok || contact(frect, r).Empty() || len(s.grid(id)) != r.H {
			continue
		}
		include, seen[id] = append(include, id), true
	}
	for _, e := range fr.Bot.Exits {
		if seen[e.Dest] {
			continue
		}
		r, ok := s.rect(e.Dest)
		if !ok || len(s.grid(e.Dest)) != r.H {
			continue
		}
		if overlaps(r, frect) {
			return nil, false
		}
		include, seen[e.Dest] = append(include, e.Dest), true
	}
	sort.Ints(include[1:])
	truth := d2map.NewGrid()
	w := &corpusWorld{from: from, levels: map[int]*simLevel{}, exits: map[int][]d2map.Exit{}, doors: map[uint32]d2map.Rect{}, org: map[int]input.Point{}}
	// the levels a walk touches keep their frame; a tile destination lies anywhere in the act's frame (the grid would grow past
	// its cap), so it is moved next to the others, which a warp does not notice
	right := frect.Right()
	for _, id := range include {
		r, _ := s.rect(id)
		if id == from || !contact(frect, r).Empty() {
			w.org[id] = input.Point{X: r.X, Y: r.Y}
			right = max(right, r.Right())
		}
	}
	for _, id := range include {
		if _, ok := w.org[id]; ok {
			continue
		}
		r, _ := s.rect(id)
		w.org[id] = input.Point{X: right + 60, Y: frect.Y}
		right += 60 + r.W
	}
	var lvls []*simLevel
	for _, id := range include {
		r, _ := s.rect(id)
		r.X, r.Y = w.org[id].X, w.org[id].Y
		cells := make([]uint16, r.W*r.H)
		for y, row := range s.grid(id) {
			for x := 0; x < r.W && x < len(row); x++ {
				if row[x] != '.' {
					cells[y*r.W+x] = d2map.BlockWalk
				}
			}
			for x := len(row); x < r.W; x++ {
				cells[y*r.W+x] = d2map.BlockWalk
			}
		}
		truth.SetBlock(r, cells)
		l := &simLevel{no: id, rect: r}
		lvls = append(lvls, l)
		w.levels[id] = l
	}
	start := input.Point{X: frect.X + frect.W/2, Y: frect.Y + frect.H/2}
	sm := newSim(truth, start, lvls...)
	b := truth.Bounds()
	sm.reveal = max(b.W, b.H) + 80
	sm.px, sm.py = float64(b.X+b.W/2), float64(b.Y+b.H/2)
	sm.revealRooms()
	sm.reveal = 0
	var uid uint32 = 1000
	objs := map[int][]d2Obj{}
	for _, id := range include {
		rec := s.rec(id)
		if rec == nil {
			continue
		}
		o := w.org[id]
		l := w.levels[id]
		for _, p := range rec.Bot.Presets {
			p.Pos = d2map.Point{X: p.Pos.X + o.X, Y: p.Pos.Y + o.Y}
			l.lm.Presets = append(l.lm.Presets, p)
		}
		for _, e := range rec.Bot.Exits {
			ge := offsetExit(e, o)
			w.exits[id] = append(w.exits[id], ge)
		}
		l.lm.Exits = w.exits[id]
		// the bot's own view at arrival: the proven contacts, the unproven strips and the pending count; a neighbour in neither
		// list keeps the sim's whole-edge contact (d2dworld links it later)
		off := func(a d2map.Adjacent) d2map.Adjacent {
			a.Rect.X, a.Rect.Y = a.Rect.X+o.X, a.Rect.Y+o.Y
			a.Contact.X, a.Contact.Y = a.Contact.X+o.X, a.Contact.Y+o.Y
			return a
		}
		listed := map[int]bool{}
		var adj, unp []d2map.Adjacent
		for _, a := range rec.Bot.Adjacent {
			if w.levels[a.LevelNo] != nil {
				adj, listed[a.LevelNo] = append(adj, off(a)), true
			}
		}
		for _, a := range rec.Bot.Unproven {
			if w.levels[a.LevelNo] != nil {
				unp, listed[a.LevelNo] = append(unp, off(a)), true
			}
		}
		for _, a := range l.lm.Adjacent {
			if !listed[a.LevelNo] {
				adj = append(adj, a)
			}
		}
		l.lm.Adjacent, l.lm.Unproven = adj, unp
		if len(unp) > 0 {
			l.lm.Pending = rec.Bot.Pending
		}
		for _, d := range rec.DoorsPost {
			x, y := o.X+int(5*d.X), o.Y+int(5*d.Y)
			switch {
			case d.Kind == "door":
				uid++
				objs[id] = append(objs[id], d2Obj{d2Unit(uid, d.Class, x, y)})
				w.doors[uid] = d2map.Rect{X: x - 2, Y: y - 2, W: 5, H: 5}
			case strings.Contains(strings.ToLower(d.Name), "barrel"):
				uid++
				objs[id] = append(objs[id], d2Obj{d2Unit(uid, d.Class, x, y)})
				w.doors[uid] = d2map.Rect{X: x - 1, Y: y - 1, W: 3, H: 3}
			case d.Kind == "object" && strings.EqualFold(d.Name, "gate"): // the Act 5 town gate: 1x7, opened by use like a door
				uid++
				objs[id] = append(objs[id], d2Obj{d2Unit(uid, d.Class, x, y)})
				w.doors[uid] = d2map.Rect{X: x - 2, Y: y - 3, W: 5, H: 7}
			}
		}
	}
	// What d2dworld reports for a linked neighbour whose cells across every abutting edge read closed (ClosedAcross), and
	// FarSideDoor when the neighbour owns a door within 3 subtiles of the shared edge (the engine's "debug doors").
	for _, l := range lvls {
		contacts := map[int][]d2map.Rect{}
		for _, a := range append(append([]d2map.Adjacent(nil), l.lm.Adjacent...), l.lm.Unproven...) {
			contacts[a.LevelNo] = append(contacts[a.LevelNo], a.Contact)
		}
		for no, cs := range contacts {
			nb := w.levels[no]
			if nb == nil {
				continue
			}
			open := false
			ours := 0
			for _, c := range cellsOf(cs) {
				if !l.rect.Contains(c.X, c.Y) || !truth.Walkable(c.X, c.Y) {
					continue
				}
				ours++
				for _, dd := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
					if x, y := c.X+dd[0], c.Y+dd[1]; nb.rect.Contains(x, y) && truth.Walkable(x, y) {
						open = true
					}
				}
			}
			if open || ours == 0 {
				continue
			}
			if l.lm.ClosedAcross == nil {
				l.lm.ClosedAcross, l.lm.FarSideDoor = map[int]bool{}, map[int]bool{}
			}
			l.lm.ClosedAcross[no] = true
			for _, o := range objs[no] {
				for _, c := range cs {
					if u := o.Unit; nb.rect.Contains(u.X, u.Y) && strings.EqualFold(objName(s, no, u.Class), "door") && rectDist(c, u.X, u.Y) <= 3 {
						l.lm.FarSideDoor[no] = true
					}
				}
			}
		}
	}
	for id, es := range w.exits {
		for _, e := range es {
			w.warps = append(w.warps, corpusWarp{exit: e, level: id})
		}
	}
	w.s = sm
	var pendingWarp *corpusWarp
	sm.onInteract = func(sm *sim, t input.Target) error {
		if t.ID == 0 { // a click on the object's position: the standing object of this level there
			for _, o := range w.objs[sm.cur().no] {
				if _, ok := w.doors[o.Unit.ID]; ok && dist(input.Point{X: o.Unit.X, Y: o.Unit.Y}, t.Pos) <= 2 {
					t.ID = o.Unit.ID
				}
			}
		}
		if !w.ownsObject(sm.cur().no, t.ID) {
			return nil
		}
		box, ok := w.doors[t.ID]
		if !ok || dist(sm.pos(), input.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}) > doorUseReach+2 {
			return nil
		}
		openBox(sm, box)
		delete(w.doors, t.ID)
		return nil
	}
	sm.onClickWorld = func(sm *sim, p input.Point) {
		cur := sm.cur().no
		pendingWarp = nil
		for i := range w.warps {
			wp := &w.warps[i]
			if wp.level != cur {
				continue
			}
			hit := dist(p, input.Point{X: wp.exit.Pos.X, Y: wp.exit.Pos.Y}) <= 2
			if wp.exit.HasClick && dist(p, input.Point{X: wp.exit.Click.X, Y: wp.exit.Click.Y}) <= 2 {
				hit = true
			}
			if wp.exit.Trigger != nil && wp.exit.Trigger.ClickNear(p.X, p.Y, 0) {
				hit = true
			}
			if hit {
				pendingWarp = wp
				return
			}
		}
	}
	w.objs = objs
	w.setObjects()
	sm.onStep = func(sm *sim) {
		w.setObjects()
		if pendingWarp == nil || sm.cur().no != pendingWarp.level {
			return
		}
		if dist(sm.pos(), input.Point{X: pendingWarp.exit.Pos.X, Y: pendingWarp.exit.Pos.Y}) > warpReach {
			return
		}
		dest := pendingWarp.exit.Dest
		pendingWarp = nil
		if p, ok := w.arrivalIn(s, dest, w.from); ok {
			sm.px, sm.py = float64(p.X)+0.5, float64(p.Y)+0.5
			sm.target = nil
		}
	}
	return w, true
}

func cellsOf(rs []d2map.Rect) []d2map.Point {
	var out []d2map.Point
	for _, r := range rs {
		for y := r.Y; y < r.Bottom(); y++ {
			for x := r.X; x < r.Right(); x++ {
				out = append(out, d2map.Point{X: x, Y: y})
			}
		}
	}
	return out
}

func overlaps(a, b d2map.Rect) bool {
	return a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}

// openBox opens the cells of box in the truth and in every level grid it overlaps (a door on a border opens both sides).
func openBox(sm *sim, box d2map.Rect) {
	sm.truth.SetBlock(box, make([]uint16, box.W*box.H))
	for _, l := range sm.levels {
		for y := box.Y; y < box.Bottom(); y++ {
			for x := box.X; x < box.Right(); x++ {
				if l.rect.Contains(x, y) {
					l.known.SetBlock(d2map.Rect{X: x, Y: y, W: 1, H: 1}, []uint16{0})
				}
			}
		}
	}
}

func (w *corpusWorld) ownsObject(level int, id uint32) bool {
	for _, o := range w.objs[level] {
		if o.Unit.ID == id {
			return true
		}
	}
	return false
}

func objName(s *corpusSeed, level, class int) string {
	if r := s.rec(level); r != nil {
		for _, d := range r.DoorsPost {
			if d.Class == class {
				return d.Kind
			}
		}
	}
	return ""
}

func rectDist(r d2map.Rect, x, y int) float64 {
	dx := math.Max(0, math.Max(float64(r.X-x), float64(x-(r.Right()-1))))
	dy := math.Max(0, math.Max(float64(r.Y-y), float64(y-(r.Bottom()-1))))
	return math.Hypot(dx, dy)
}

// arrivalIn is where a warp into dest from level puts the hero: the open cell nearest to dest's exit back to level, else
// the recorded arrival cell of dest.
func (w *corpusWorld) arrivalIn(s *corpusSeed, dest, from int) (input.Point, bool) {
	l := w.levels[dest]
	if l == nil {
		return input.Point{}, false
	}
	o := w.org[dest]
	if rec := s.rec(dest); rec != nil {
		for _, e := range rec.Bot.Exits {
			if e.Dest == from {
				if p, ok := nearestOpen(w.s.truth, l.rect, input.Point{X: e.Pos.X + o.X, Y: e.Pos.Y + o.Y}, 25); ok {
					return p, true
				}
			}
		}
	}
	f := s.frames[dest]
	return nearestOpen(w.s.truth, l.rect, input.Point{X: o.X + int(5*f.HX), Y: o.Y + int(5*f.HY)}, 25)
}

func nearestOpen(g *d2map.Grid, r d2map.Rect, p input.Point, rad int) (input.Point, bool) {
	best, bd := input.Point{}, math.MaxFloat64
	for dy := -rad; dy <= rad; dy++ {
		for dx := -rad; dx <= rad; dx++ {
			x, y := p.X+dx, p.Y+dy
			if !r.Contains(x, y) || !g.Walkable(x, y) {
				continue
			}
			// two open cells around it, or the hero stands on a lone cell of a wall
			if !g.Walkable(x+1, y) && !g.Walkable(x-1, y) || !g.Walkable(x, y+1) && !g.Walkable(x, y-1) {
				continue
			}
			if d := math.Hypot(float64(dx), float64(dy)); d < bd {
				best, bd = input.Point{X: x, Y: y}, d
			}
		}
	}
	return best, bd < math.MaxFloat64
}

// corpusEntry is a place the hero stands in the from level when the crossing starts.
type corpusEntry struct {
	label string
	at    input.Point
}

// entries are the gates of from toward every neighbour (where a hero arriving from it stands) and the recorded arrival
// cell; a gate that cannot be placed on open ground is left out.
func (w *corpusWorld) entries(s *corpusSeed) []corpusEntry {
	l := w.levels[w.from]
	var out []corpusEntry
	f := s.frames[w.from]
	o := w.org[w.from]
	if p, ok := nearestOpen(w.s.truth, l.rect, input.Point{X: o.X + int(5*f.HX), Y: o.Y + int(5*f.HY)}, 12); ok {
		out = append(out, corpusEntry{"arrival", p})
	}
	for _, e := range w.exits[w.from] {
		if p, ok := nearestOpen(w.s.truth, l.rect, input.Point{X: e.Pos.X, Y: e.Pos.Y}, 25); ok {
			out = append(out, corpusEntry{fmt.Sprintf("tile>%d", e.Dest), p})
		}
	}
	// one entry per contact segment toward each neighbour (the approach side: a hero from that neighbour lands on that
	// segment), the middle of its open cells, three cells inside the level
	seg := map[int]int{}
	for _, a := range l.lm.Adjacent {
		var cells []d2map.Point
		for y := a.Contact.Y; y < a.Contact.Bottom(); y++ {
			for x := a.Contact.X; x < a.Contact.Right(); x++ {
				if l.rect.Contains(x, y) && w.s.truth.Walkable(x, y) {
					cells = append(cells, d2map.Point{X: x, Y: y})
				}
			}
		}
		if len(cells) < 3 {
			continue
		}
		mid := cells[len(cells)/2]
		in := input.Point{X: mid.X, Y: mid.Y}
		cx, cy := l.rect.X+l.rect.W/2, l.rect.Y+l.rect.H/2
		for k := 0; k < 3; k++ {
			nx, ny := in.X+sign(cx-in.X), in.Y+sign(cy-in.Y)
			if mid.X == l.rect.X || mid.X == l.rect.Right()-1 {
				ny = in.Y
			} else {
				nx = in.X
			}
			if !w.s.truth.Walkable(nx, ny) {
				break
			}
			in = input.Point{X: nx, Y: ny}
		}
		label := fmt.Sprintf("border>%d", a.LevelNo)
		if seg[a.LevelNo] > 0 {
			label += fmt.Sprintf("#%d", seg[a.LevelNo]+1)
		}
		seg[a.LevelNo]++
		out = append(out, corpusEntry{label, in})
	}
	return out
}

// corpusResult is one crossing attempt.
type corpusResult struct {
	seed      string
	from, to  int
	entry     string
	arrived   bool
	ended     int
	err       error
	gameSecs  float64
	skipped   bool
	reasonTag string
}

// runCrossing starts the hero at e and asks the navigator for the crossing; cross is ExitTo or the executor.
func (w *corpusWorld) runCrossing(ctx context.Context, to int, e corpusEntry, cross func(context.Context, *Navigator, int) error) corpusResult {
	sm := w.s
	sm.px, sm.py = float64(e.at.X)+0.5, float64(e.at.Y)+0.5
	sm.target = nil
	n := sm.navigator()
	n.w = fkSim{sm}
	isDoor := map[int]bool{}
	isBarrel := map[int]bool{}
	for _, os := range w.objs {
		for _, o := range os {
			box := w.doors[o.Unit.ID]
			if box.W == 5 {
				isDoor[o.Unit.Class] = true
			} else if box.W == 3 {
				isBarrel[o.Unit.Class] = true
			}
		}
	}
	n.doorFn = func(c int) bool { return isDoor[c] }
	n.breakFn = func(c int) bool { return isBarrel[c] && !isDoor[c] }
	n.exploreFn = func(context.Context, func() bool, *input.Point) error { return ErrExplored }
	t0 := sm.Now()
	err := cross(ctx, n, to)
	return corpusResult{from: w.from, to: to, entry: e.label, arrived: sm.cur().no == to, ended: sm.cur().no, err: err, gameSecs: sm.Now().Sub(t0).Seconds()}
}
