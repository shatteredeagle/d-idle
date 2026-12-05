package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
)

// A row with a blank rangedtype but a missile slot or skill (Fallen Shaman: ShamanFire) is a shooter, for both a
// Sorceress and a Paladin snapshot: it gets a shooter peak, is killed first, and is not a kite threat.
func TestShootsWithoutRangedType(t *testing.T) {
	shaman := &data.Monster{Key: "fallenshaman1", Shoots: true, Killable: true}
	shaman.Elem[0] = data.MonElem{Min: 4, Max: 40}
	fallen := &data.Monster{Key: "fallen1", Killable: true, A1Max: [3]int{9, 9, 9}}
	npc := &data.Monster{Key: "rogue2", Shoots: true, NPC: true}
	if p, u := ShooterPeak(shaman, d2.Hell); p != 40 || !u {
		t.Fatalf("shaman %d %v", p, u)
	}
	if p, _ := ShooterPeak(npc, d2.Hell); p != 0 {
		t.Fatal("npc is not a shooter")
	}
	cat := MapCatalog{Monsters: map[int]*data.Monster{1: shaman, 2: fallen}}
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		snap := &d2.Snapshot{State: d2.StateInGame, Player: &d2.Player{ID: 1, Class: cls, Difficulty: d2.Hell, Area: 5, X: 100, Y: 100},
			Monsters: []d2.Unit{{ID: 10, Class: 1, Mode: 1, X: 104, Y: 100}, {ID: 11, Class: 2, Mode: 1, X: 105, Y: 100}}}
		var kf [2]bool
		for _, h := range Hostiles(snap, HostileCtx{Cat: cat, Diff: d2.Hell, ShooterKillMin: 30}) {
			kf[h.Unit.ID-10] = h.KillFast
		}
		if kf != [2]bool{true, false} {
			t.Errorf("%v kill first %v", cls, kf)
		}
		tn := env.DefaultCombatTuning()
		f := &Fighter{cat: cat, e: &env.Env{Tune: &env.Tuning{Combat: tn}}}
		th := f.kiteThreats(snap, snap.Player, 10)
		if len(th) != 1 || th[0].Unit.ID != 11 {
			t.Errorf("%v kite threats %+v: only the melee Fallen should kite", cls, th)
		}
	}
}
