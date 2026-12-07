package main

import (
	"fmt"
	"os"
)

// calibTally compares the renderer with drlg-dump's room collision, subtile by subtile (BlockWalk only).
type calibTally struct {
	Rooms, Cells       int
	Inside             int // dump between best and worst: best blocked => dump blocked => worst blocked
	MissBlock, ExtraBl int // dump blocked where worst is open; dump open where best is blocked
	EdgeMiss, EdgeXtra int // the same on the room's shared edge tiles (row and column 0)
	NoTemplate         int
}

func (t *calibTally) add(o calibTally) {
	t.Rooms += o.Rooms
	t.Cells += o.Cells
	t.Inside += o.Inside
	t.MissBlock += o.MissBlock
	t.ExtraBl += o.ExtraBl
	t.EdgeMiss += o.EdgeMiss
	t.EdgeXtra += o.EdgeXtra
	t.NoTemplate += o.NoTemplate
}

// calibLevel compares every templated room of the dumped seeds with the renderer.
func calibLevel(l *lib, dls []*dumpLevel, verbose bool) calibTally {
	var t calibTally
	for _, dl := range dls {
		for _, r := range dl.Rooms {
			if !r.HasDef || r.Coll == nil {
				continue
			}
			c, _, err := l.template(r.Def, r.File)
			if err != nil {
				t.NoTemplate++
				continue
			}
			t.Rooms++
			ox, oy := (r.X-r.AtX)*5, (r.Y-r.AtY)*5
			var miss, extra int
			for y := 0; y < r.CollH; y++ {
				for x := 0; x < r.CollW; x++ {
					d := r.Coll[y*r.CollW+x]&blockWalk != 0
					tx, ty := ox+x, oy+y
					if tx >= c.W || ty >= c.H {
						continue
					}
					w, b := c.blocked(tx, ty, true), c.blocked(tx, ty, false)
					edge := x < 5 || y < 5
					t.Cells++
					switch {
					case d && !w:
						if edge {
							t.EdgeMiss++
						} else {
							t.MissBlock++
							miss++
						}
					case !d && b:
						if edge {
							t.EdgeXtra++
						} else {
							t.ExtraBl++
							extra++
						}
					default:
						t.Inside++
					}
				}
			}
			if show := os.Getenv("NT_SHOW"); show != "" && (miss > 0 || extra > 0) && show == fmt.Sprintf("%d,%d", r.X, r.Y) && dl.Seed == 1 {
				for y := 0; y < r.CollH; y++ {
					var a, b []byte
					for x := 0; x < r.CollW; x++ {
						a = append(a, fmt.Sprintf("%02x", r.Coll[y*r.CollW+x])...)
						ch := byte('.')
						if c.blocked(ox+x, oy+y, true) {
							ch = '#'
						}
						b = append(b, ch)
					}
					fmt.Fprintf(os.Stderr, "%s  %s\n", a, b)
				}
				fmt.Fprintf(os.Stderr, "missing keys %v doors %v warps %v\n", sortedKeys(c.Missing), c.Doors, c.Warps)
			}
			if verbose && (miss > 0 || extra > 0) {
				fmt.Fprintf(os.Stderr, "calib L%d seed %d room %d,%d def %d file %d: dump-blocked-render-open %d, dump-open-render-blocked %d\n", dl.Level, dl.Seed, r.X, r.Y, r.Def, r.File, miss, extra)
			}
		}
	}
	return t
}
