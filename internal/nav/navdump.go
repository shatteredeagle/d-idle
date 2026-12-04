package nav

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"d2lod-bot/internal/d2map"
)

// NavDumpEnv names a directory: when it is set, a failed ExitTo writes the map it failed on there (diagnostics only,
// read by LoadNavDump in tests; it changes nothing in the game or in the plan). Card navsweep.
const NavDumpEnv = "D2BOT_NAV_DUMP"

// NavDump is one failed exit: the known grid of the level (one char per subtile: '.' walkable, '#' blocked, ' ' unknown),
// the presets, exits and adjacent levels, and where the character stood.
type NavDump struct {
	Level, To int
	Err       string
	Pos       d2map.Point
	Rect      d2map.Rect
	Rows      []string
	Presets   []d2map.Preset
	Exits     []d2map.Exit
	Adjacent  []d2map.Adjacent
	DoorTried map[string]int
	Notes     string // the world's last border read, when it can say
	// Raw is d2d's own answer to read-only debug verbs at the moment of the failure (debug level, nearby, warps,
	// players, layout, a full grid, and blocked probes around the hero), when the world can ask (card navsweep2).
	Raw map[string]string `json:",omitempty"`
}

// LoadNavDump reads a dump (plain or .gz) and rebuilds the level map.
func LoadNavDump(path string) (*NavDump, *d2map.LevelMap, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	var d NavDump
	if strings.HasSuffix(path, ".gz") {
		zr, err := gzip.NewReader(f)
		if err != nil {
			return nil, nil, err
		}
		err = json.NewDecoder(zr).Decode(&d)
		if err != nil {
			return nil, nil, err
		}
	} else if err := json.NewDecoder(f).Decode(&d); err != nil {
		return nil, nil, err
	}
	g := d2map.NewGrid()
	for y, row := range d.Rows {
		for x := 0; x < len(row); x++ {
			c := row[x]
			if c == ' ' {
				continue
			}
			var fl uint16
			if c == '#' {
				fl = d2map.BlockWalk
			}
			g.SetBlock(d2map.Rect{X: d.Rect.X + x, Y: d.Rect.Y + y, W: 1, H: 1}, []uint16{fl})
		}
	}
	lm := &d2map.LevelMap{No: d.Level, Rect: d.Rect, Grid: g, Presets: d.Presets, Exits: d.Exits, Adjacent: d.Adjacent}
	return &d, lm, nil
}

var navDumps int

// dumpFailure writes the current map of the level when the env names a directory (at most 12 files per process).
func (n *Navigator) dumpFailure(levelNo int, cause error) {
	dir := os.Getenv(NavDumpEnv)
	if dir == "" || navDumps >= 12 || n.w == nil {
		return
	}
	lm := n.w.Current()
	if lm == nil || lm.Grid == nil {
		return
	}
	d := NavDump{Level: lm.No, To: levelNo, Err: cause.Error(), Rect: lm.Rect, Presets: lm.Presets, Exits: lm.Exits, Adjacent: lm.Adjacent, DoorTried: map[string]int{}}
	if o, err := n.observe(); err == nil {
		d.Pos = d2map.Point{X: o.pos.X, Y: o.pos.Y}
	}
	if nw, ok := n.w.(interface{ Notes() string }); ok {
		d.Notes = nw.Notes()
	}
	if rp, ok := n.w.(interface {
		RawProbe(ctx context.Context, px, py float64, span float64) map[string]string
	}); ok {
		// each verb has the client's own timeout; the probe is diagnostics and at most 12 dumps per process
		d.Raw = rp.RawProbe(context.Background(), float64(d.Pos.X-lm.Rect.X)/5, float64(d.Pos.Y-lm.Rect.Y)/5, 1.5)
	}
	for p, c := range n.doorTried {
		d.DoorTried[fmt.Sprintf("%d,%d", p.X, p.Y)] = c
	}
	for y := 0; y < lm.Rect.H; y++ {
		row := make([]byte, lm.Rect.W)
		for x := range row {
			switch fl, ok := lm.Grid.Flags(lm.Rect.X+x, lm.Rect.Y+y); {
			case !ok:
				row[x] = ' '
			case fl&d2map.BlockWalk != 0:
				row[x] = '#'
			default:
				row[x] = '.'
			}
		}
		d.Rows = append(d.Rows, string(row))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	navDumps++
	p := filepath.Join(dir, fmt.Sprintf("nav-%d-to%d-%d-%02d.json.gz", d.Level, levelNo, os.Getpid(), navDumps))
	f, err := os.Create(p)
	if err != nil {
		return
	}
	defer f.Close()
	zw := gzip.NewWriter(f)
	_ = json.NewEncoder(zw).Encode(&d)
	_ = zw.Close()
	n.log.Info("nav: failure map written", "file", p, "level", d.Level, "to", levelNo)
}
