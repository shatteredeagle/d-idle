package main

import (
	"fmt"
	"sort"
)

const blockWalk = 0x01 // DT1 subtile flag and collision bit 0x1 (d2map.BlockWalk): the walk rule of internal/d2map

// tileSet is the DT1 tiles one def can pick from, by key, in pick order.
type tileSet struct {
	byKey map[tileKey][]*dt1Tile
	files []string
}

func newTileSet(g *gameData, cache map[string][]dt1Tile, files []string) (*tileSet, error) {
	ts := &tileSet{byKey: map[tileKey][]*dt1Tile{}, files: files}
	for _, f := range files {
		tl, ok := cache[f]
		if !ok {
			b, err := g.read(tilePath(f))
			if err != nil {
				cache[f] = nil
				continue
			}
			tl, err = parseDT1(b, f)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f, err)
			}
			cache[f] = tl
		}
		// Each file's tiles in reverse file order (the game's hash bucket lists are built by inserting at the front; V:
		// the d2d fork's tile_candidates, FUN_00604ae0): the first candidate is the one a key without rarity places.
		for i := len(tl) - 1; i >= 0; i-- {
			k := tl[i].Key
			if len(ts.byKey[k]) < 40 {
				ts.byKey[k] = append(ts.byKey[k], &tl[i])
			}
		}
	}
	return ts, nil
}

// pickable is the tiles a key can roll: the ones with rarity when the key has any (r = rand(total), first running sum
// past r), else the first; no candidate falls back to orientation 10 style 0 sequence 0 (game.exe Pick, fork DRLG notes).
func (ts *tileSet) pickable(k tileKey) []*dt1Tile {
	c := ts.byKey[k]
	if len(c) == 0 {
		c = ts.byKey[tileKey{10, 0, 0}]
		if len(c) == 0 {
			return nil
		}
	}
	if len(c) == 1 {
		return c
	}
	var out []*dt1Tile
	for _, t := range c {
		if t.Rarity > 0 {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return c[:1]
	}
	return out
}

// subIndex maps subtile (sx, sy) of a tile to its index in the DT1 flags (VERIFIED against drlg-dump collision, calib).
var subFlipY = true

func subIndex(sx, sy int) int {
	if subFlipY {
		return (4-sy)*5 + sx
	}
	return sy*5 + sx
}

// coll is a template's walk collision on the subtile grid: worst blocks a subtile when any tile variant blocks it,
// best only when every variant does. Doors are orientation 8/9 walls, warps orientation 10/11 walls with style <= 7.
type coll struct {
	W, H        int // subtiles
	Worst, Best []bool
	Doors       []tilePos
	Warps       []tilePos
	Missing     map[tileKey]bool
	VarKeys     map[tileKey]bool // keys of this template with more than one pickable variant
	DiffKeys    map[tileKey]bool // of those, keys whose variants differ in BlockWalk
	usedKeys    []tileKey
}

type tilePos struct{ X, Y, Style, Seq int }

func (c *coll) blocked(x, y int, worst bool) bool {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return true
	}
	if worst {
		return c.Worst[y*c.W+x]
	}
	return c.Best[y*c.W+x]
}

type renderOpts struct {
	animate bool // LvlPrest Animate: an animated key places all its frames at the spot (their flags OR together)
}

func render(d *ds1, ts *tileSet, o renderOpts) *coll {
	c := &coll{W: d.W * 5, H: d.H * 5, Missing: map[tileKey]bool{}, VarKeys: map[tileKey]bool{}, DiffKeys: map[tileKey]bool{}}
	c.Worst = make([]bool, c.W*c.H)
	c.Best = make([]bool, c.W*c.H)
	seen := map[tileKey]bool{}
	for ty := 0; ty < d.H; ty++ {
		for tx := 0; tx < d.W; tx++ {
			i := ty*d.W + tx
			var keys []tileKey
			for _, f := range d.Floors {
				w := f[i]
				// A style 30 sequence 0/1 floor is hidden (FillBlanks fills empty floors with style 30 sequence 0): the
				// cell stays blocked like a cell with no tile (calib: 0x05 in drlg-dump's grids).
				if !wordPresent(w) || wordStyle(w) == 30 && wordSeq(w) <= 1 {
					continue
				}
				keys = append(keys, tileKey{0, wordStyle(w), wordSeq(w)})
			}
			for l, wl := range d.Walls {
				w := wl[i]
				if !wordPresent(w) {
					continue
				}
				or := int(d.Orients[l][i] & 0xff)
				st := wordStyle(w)
				if (or == 10 || or == 11) && st > 7 {
					continue
				}
				switch {
				case or == 10 || or == 11:
					c.Warps = append(c.Warps, tilePos{tx, ty, st, wordSeq(w)})
				case or == 8 || or == 9:
					c.Doors = append(c.Doors, tilePos{tx, ty, st, wordSeq(w)})
				}
				keys = append(keys, tileKey{or, st, wordSeq(w)})
				if or == 3 {
					keys = append(keys, tileKey{4, st, wordSeq(w)})
				}
			}
			if dbgCell != nil {
				dbgCell(d, ts, tx, ty, keys)
			}
			var worst, best [25]bool
			if !hasFloor(d, i) || wordBlocks(d, i) {
				for s := range worst {
					worst[s], best[s] = true, true
				}
			}
			for _, k := range keys {
				vs := ts.pickable(k)
				if !seen[k] {
					seen[k] = true
					c.usedKeys = append(c.usedKeys, k)
				}
				if len(vs) == 0 {
					// No tile for the key (hidden marker walls such as style 49 with bit 31): nothing is placed, so
					// it adds no collision (calib: drlg-dump's grids are open there).
					c.Missing[k] = true
					continue
				}
				frames := o.animate && ts.byKey[k] != nil && ts.byKey[k][0].Animated
				if frames {
					vs = ts.byKey[k]
				} else if len(vs) > 1 {
					c.VarKeys[k] = true
				}
				for s := 0; s < 25; s++ {
					any, all := false, true
					for _, t := range vs {
						b := t.Flags[s]&blockWalk != 0
						any = any || b
						all = all && b
					}
					if frames {
						all = any
					} else if any != all {
						c.DiffKeys[k] = true
					}
					worst[s] = worst[s] || any
					best[s] = best[s] || all
				}
			}
			for sy := 0; sy < 5; sy++ {
				for sx := 0; sx < 5; sx++ {
					j := (ty*5+sy)*c.W + tx*5 + sx
					c.Worst[j] = worst[subIndex(sx, sy)]
					c.Best[j] = best[subIndex(sx, sy)]
				}
			}
		}
	}
	return c
}

// levelArea drops a preset DS1's last tile column and row: the level is one tile smaller than its DS1 each way, the
// extra row and column lie on the neighbouring level's first tile (V: drlg-dump's level size is the DS1 size minus one
// for levels 26, 33, 102, 120, 121, 124 and 131; LvlPrest SizeX/SizeY say the same for the one-def maze levels). Arreat
// Summit and Nihlathak's Temple hold a lone floor tile in that corner, which looked like an edge exit.
func (c *coll) levelArea() *coll {
	w, h := c.W-5, c.H-5
	if w <= 0 || h <= 0 {
		return c
	}
	o := *c
	o.W, o.H = w, h
	o.Worst, o.Best = make([]bool, w*h), make([]bool, w*h)
	for y := 0; y < h; y++ {
		copy(o.Worst[y*w:(y+1)*w], c.Worst[y*c.W:y*c.W+w])
		copy(o.Best[y*w:(y+1)*w], c.Best[y*c.W:y*c.W+w])
	}
	in := func(ps []tilePos) []tilePos {
		var out []tilePos
		for _, p := range ps {
			if p.X*5 < w && p.Y*5 < h {
				out = append(out, p)
			}
		}
		return out
	}
	o.Doors, o.Warps = in(c.Doors), in(c.Warps)
	return &o
}

func sortedKeys(m map[tileKey]bool) []tileKey {
	out := make([]tileKey, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Orient != b.Orient {
			return a.Orient < b.Orient
		}
		if a.Style != b.Style {
			return a.Style < b.Style
		}
		return a.Seq < b.Seq
	})
	return out
}

// hasFloor reports whether cell i has a visible floor tile; a cell without one is blocked whatever its walls are
// (calib: drlg-dump's grids hold 0x05 there).
func hasFloor(d *ds1, i int) bool {
	for _, f := range d.Floors {
		if w := f[i]; wordPresent(w) && !(wordStyle(w) == 30 && wordSeq(w) <= 1) {
			return true
		}
	}
	return false
}

var dbgCell func(d *ds1, ts *tileSet, tx, ty int, keys []tileKey)

// wordBlocks reports a floor or wall word of cell i with bit 0x20000, which the generator turns into a walk block
// whatever the tile's own flags (the Act 4 lava; calib: with it the renderer meets drlg-dump's grids on 99.9 % of
// subtiles, without it Act 4's River of Flame is open lava).
func wordBlocks(d *ds1, i int) bool {
	for _, ls := range [][][]uint32{d.Floors, d.Walls} {
		for _, f := range ls {
			if f[i]&0x20000 != 0 && wordPresent(f[i]) {
				return true
			}
		}
	}
	return false
}
