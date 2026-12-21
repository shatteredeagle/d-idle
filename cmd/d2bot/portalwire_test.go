package main

import (
	"testing"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/nav"
)

func portalwireRunner(t *testing.T) *bot.Runner {
	t.Helper()
	tune := env.DefaultTuning()
	e := &env.Env{ID: "pw", Tune: &tune}
	r, err := bot.New(e, bot.Deps{Mover: nav.New(e), Fighter: stubFighter{}, Town: stubTown{}, Snapshot: func() (*d2.Snapshot, error) { return nil, nil }}, bot.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The fight-loop and boss portal casts reach the runner's town-entry cause line once the hook is wired (card portalwire).
// The `town entry` line itself is asserted in internal/bot (TestTownEntryOneLinePerPath); the runner's state is private
// there, so this test pins the install and that firing the hook is safe.
func TestWireTownIntent(t *testing.T) {
	r := portalwireRunner(t)
	f := &combat.Fighter{}
	wireTownIntent(f, r)
	if f.OnTownIntent == nil {
		t.Fatal("OnTownIntent not installed")
	}
	f.OnTownIntent(combat.EmitterFight, "x")
	wireTownIntent(nil, r)                 // the stub path has no Fighter
	wireTownIntent(&combat.Fighter{}, nil) // and a failed bot.New no runner
}
