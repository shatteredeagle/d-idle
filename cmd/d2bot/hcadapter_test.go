package main

import (
	"testing"

	"d2lod-bot/internal/combat"
)

// Card hcwire: the mode reaches the Fighter through the production adapter (bot/mode.go asserts SetHardcore on it).
// The hardcore read is class-independent, so the fighters stand for a Paladin and a Sorceress run.
func TestFighterAdapterForwardsHardcore(t *testing.T) {
	for _, class := range []string{"paladin", "sorceress"} {
		f := &combat.Fighter{}
		var fi any = fighterAdapter{f}
		hc, ok := fi.(interface{ SetHardcore(bool) })
		if !ok {
			t.Fatalf("%s: adapter hides SetHardcore", class)
		}
		hc.SetHardcore(true)
		if !f.Hardcore() {
			t.Errorf("%s: hardcore not forwarded", class)
		}
		hc.SetHardcore(false)
		if f.Hardcore() {
			t.Errorf("%s: softcore not forwarded", class)
		}
	}
}
