package main

import (
	"testing"

	"d2lod-bot/internal/d2"
)

func TestAndarielIn(t *testing.T) {
	s := &d2.Snapshot{Monsters: []d2.Unit{{Class: 5, Mode: 1}, {Class: andarielClass, Mode: 0}, {Class: andarielClass, Mode: 1, X: 3, Y: 4}}}
	u, ok := andarielIn(s)
	if !ok || u.X != 3 {
		t.Fatalf("%v %v (a dying Andariel must not count as in sight)", u, ok)
	}
	if _, ok := andarielIn(&d2.Snapshot{}); ok {
		t.Fatal("empty")
	}
	if dist(3, 4) != 5 {
		t.Fatal("dist")
	}
}
