package main

import (
	"fmt"
	"os"
)

func init() {
	dbgCell = func(d *ds1, ts *tileSet, tx, ty int, keys []tileKey) {
		if os.Getenv("NT_CELL") != fmt.Sprintf("%d,%d", tx, ty) {
			return
		}
		i := ty*d.W + tx
		for l := range d.Floors {
			fmt.Fprintf(os.Stderr, "floor%d %08x\n", l, d.Floors[l][i])
		}
		for l := range d.Walls {
			fmt.Fprintf(os.Stderr, "wall%d %08x or %d\n", l, d.Walls[l][i], d.Orients[l][i])
		}
		for _, k := range keys {
			for _, t := range ts.pickable(k) {
				fmt.Fprintf(os.Stderr, "pick %v -> key %v rar %d file %s flags %v\n", k, t.Key, t.Rarity, t.File, t.Flags)
			}
			for _, t := range ts.byKey[k] {
				fmt.Fprintf(os.Stderr, "key %v rar %d anim %v file %s flags %v\n", k, t.Rarity, t.Animated, t.File, t.Flags)
			}
		}
	}
}
