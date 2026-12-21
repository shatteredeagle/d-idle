package bot

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
)

// Every way into town writes exactly one `town entry` line with an emitter and a cause (card causefields-bot), and walking
// out or moving field to field writes none.
func TestTownEntryOneLinePerPath(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		g := newRig(t)
		var buf bytes.Buffer
		g.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
		g.w.set(func(w *world) { w.class = class })
		now := time.Unix(1000, 0)
		tick := func(d time.Duration) {
			now = now.Add(d)
			g.clock.mu.Lock()
			g.clock.now = now
			g.clock.mu.Unlock()
		}
		step := func(area, mode int) {
			tick(5 * time.Second)
			g.w.set(func(w *world) { w.area, w.mode = area, mode })
			g.r.obMu.Lock()
			g.r.observe(mustSnap(t, g.w), now)
			g.r.obMu.Unlock()
		}
		last := func() string {
			ls := strings.Split(strings.TrimSpace(buf.String()), "\n")
			for i := len(ls) - 1; i >= 0; i-- {
				if strings.Contains(ls[i], `msg="town entry"`) {
					return ls[i]
				}
			}
			return ""
		}
		entries := func() int { return strings.Count(buf.String(), `msg="town entry"`) }
		want := 0
		expect := func(path string, parts ...string) {
			t.Helper()
			want++
			if got := entries(); got != want {
				t.Fatalf("%v %s: %d town entry lines, want %d\n%s", class, path, got, want, buf.String())
			}
			for _, p := range parts {
				if !strings.Contains(last(), p) {
					t.Errorf("%v %s: %q missing in %s", class, path, p, last())
				}
			}
		}

		step(1, 1) // a fresh game starts in town
		expect("game start", "emitter=world", "cause=game-start")

		step(2, 1)
		if entries() != want {
			t.Fatalf("walking out of town wrote a town entry line")
		}
		step(1, 1) // no recorded cause and no why: said so
		expect("walk", "emitter=none", "cause=unattributed:")

		step(2, 1)
		g.r.setWhy(WhyHealTrip)
		g.r.mu.Lock()
		g.r.why, g.r.pendingWhy = g.r.pendingWhy, g.r.why
		g.r.mu.Unlock()
		step(1, 1)
		expect("trip", "emitter=plan", "cause=heal_trip")
		g.r.mu.Lock()
		g.r.why = goals.Why{}
		g.r.mu.Unlock()

		step(2, 1)
		g.r.NoteTownIntent(combat.EmitterGuard, SafetyTownPortal.String())
		step(1, 1)
		expect("guard portal", "emitter=guard", "cause="+SafetyTownPortal.String())

		step(2, 1)
		g.r.noteGuardExit(SafetyChicken)
		g.r.obMu.Lock()
		g.r.ob.area = 0 // the chicken left the game: the new one starts in town
		g.r.obMu.Unlock()
		step(1, 1)
		expect("chicken rejoin", "emitter=guard", "cause="+SafetyChicken.String()+":rejoin")

		step(2, 1)
		g.r.NoteTownIntent(combat.EmitterBoss, "boss-portal-trip")
		step(1, 1)
		expect("boss trip", "emitter=boss", "cause=boss-portal-trip")

		step(2, 1)
		g.r.NoteTownIntent(combat.EmitterGuard, SafetyTownPortal.String()) // a stale guard intent must not hide the death
		step(2, combat.ModeDying)
		step(1, 1)
		expect("death respawn", "emitter=world", "cause=death-respawn")

		// a field to field change drops an unused intent, so it cannot label a later walk home
		step(2, 1)
		g.r.NoteTownIntent(combat.EmitterGuard, SafetyTownPortal.String())
		step(3, 1)
		tick(5 * time.Minute)
		step(1, 1)
		if entries() != want+1 || !strings.Contains(last(), "emitter=none") {
			t.Errorf("%v: stale intent leaked: %s", class, last())
		}
	}
}

func TestNoteGuardExitOnlyForLeavingActions(t *testing.T) {
	g := newRig(t)
	g.r.noteGuardExit(SafetyDrinkLife)
	if !g.r.ob.townIntent.at.IsZero() {
		t.Fatal("a drink noted a town intent")
	}
	g.r.noteGuardExit(SafetyCrowdRetreat)
	if g.r.ob.townIntent.cause != SafetyCrowdRetreat.String() {
		t.Fatalf("intent %+v", g.r.ob.townIntent)
	}
}
