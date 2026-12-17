package main

import (
	"context"
	"testing"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/merc"
)

// snapOnly is a StateReader that answers only Snapshot (the rest is the embedded nil interface, never called here).
type snapOnly struct {
	d2.StateReader
	s *d2.Snapshot
}

func (r snapOnly) Snapshot() (*d2.Snapshot, error) { return r.s, nil }

// planRec records the plan the merc wrapper hands to the inner town.
type planRec struct {
	bot.Townsman
	got bot.ChorePlan
}

func (p *planRec) Chores(_ context.Context, plan bot.ChorePlan) (bot.ChoreReport, error) {
	p.got = plan
	return bot.ChoreReport{}, nil
}

// Card mercchores: the merc wrapper gives the inner town its revive hook (the town runs it right after the repair); the hook
// is due only for an owned dead merc and revives by the ReviveFirst policy (purse plus stash before the shop), for a
// caster and a melee hero.
func TestMercTownHandsTheReviveHookToTheChores(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		rd := &fakeReader{st: merc.MercState{Known: true, Owned: true, Alive: true, Level: 10}}
		rev := &fakeReviver{paid: 750}
		w, _, _ := testWire(t, rd, rev)
		setMercAuto(t, w, 1, "merc.reviveAfterKit", 0.0) // the hook belongs to the old revive-first order
		s := townSnap(9000, true)
		s.Player.Class = cls
		w.e.Read = snapOnly{s: s}
		inner := &planRec{}
		mt := &mercTown{Townsman: inner, w: w}
		if _, err := mt.Chores(context.Background(), bot.ChorePlan{Potions: true}); err != nil {
			t.Fatal(err)
		}
		h := inner.got.Revive
		if h == nil {
			t.Fatalf("%v: no revive hook in the plan", cls)
		}
		if h.ReviveDue(s) {
			t.Fatalf("%v: due with a living merc", cls)
		}
		rd.set(merc.MercState{Known: true, Owned: true, Level: 10})
		w.mu.Lock()
		w.curAt = w.curAt.AddDate(-1, 0, 0) // drop the cached state
		w.mu.Unlock()
		if !h.ReviveDue(s) {
			t.Fatalf("%v: not due with a dead merc", cls)
		}
		if got := h.ReviveNow(context.Background()); got != "merc revived" || rev.calls != 1 {
			t.Fatalf("%v: %q calls %d", cls, got, rev.calls)
		}
	}
}
