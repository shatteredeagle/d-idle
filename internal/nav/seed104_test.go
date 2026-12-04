package nav

import (
	"fmt"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2dworld"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
)

func TestSeed104Dump(t *testing.T) {
	r := &replay{dir: filepath.Join("..", "d2dworld", "testdata", "seed104"), level: 30}
	w := d2dworld.New(r, d2dworld.Options{})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	n := New(&env.Env{})
	n.UseWorld(w)
	lm := w.Current()
	for _, start := range []input.Point{{X: 30, Y: 136}, {X: 115, Y: 75}, {X: 100, Y: 200}} {
		o := &obs{lm: lm, pos: start, level: 30}
		for _, c := range n.gateCands(o, 31) {
			res, err := n.plan(lm, start, c.at, 3, nil, 0)
			fmt.Printf("start %v gate %+v err %v partial %v opt %v\n", start, c, err, res.partial, res.optimistic)
		}
		tg, pocket := n.pocketTarget(o, 31)
		fmt.Println("pocket", tg, pocket)
	}
}
