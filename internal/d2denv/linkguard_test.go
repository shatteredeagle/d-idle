package d2denv

import (
	"testing"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
)

// heroSnap is a Barracks (area 28) snapshot for a class: nHostile living monsters at the given distance (subtiles).
func heroSnap(c d2.Class, life, maxLife, nHostile, dist int) *d2.Snapshot {
	s := &d2.Snapshot{State: d2.StateInGame,
		Player: &d2.Player{ID: 1, Class: c, Area: 28, X: 292, Y: 111, Life: life, MaxLife: maxLife, Level: 20}}
	for i := 0; i < nHostile; i++ {
		s.Monsters = append(s.Monsters, d2.Unit{ID: uint32(100 + i), Type: d2.TypeMonster, Class: 5, Mode: 1, X: 292 + dist, Y: 111})
	}
	return s
}

// A link wait on a seed that never links, two classes, hostiles near: the old wait kept going for the whole LinkWait
// (nothing here ended it); linkDanger ends it on the first poll with a hostile near or life low, and leaves a quiet
// level alone (the wait for the neighbours is still wanted there).
func TestLinkDangerEndsTheWaitForTwoClasses(t *testing.T) {
	cat := combat.NewCatalog(nil)
	for _, c := range []d2.Class{d2.Sorceress, d2.Paladin} {
		if got := linkDanger(heroSnap(c, 283, 283, 9, 8), cat, DefaultLinkHostileDist); got != "hostile near" {
			t.Errorf("%v: nine hostiles near at full life: %q", c, got)
		}
		if got := linkDanger(heroSnap(c, 150, 283, 0, 0), cat, DefaultLinkHostileDist); got != "life low" {
			t.Errorf("%v: life 53%% with nothing near: %q", c, got)
		}
		if got := linkDanger(heroSnap(c, 283, 283, 3, 60), cat, DefaultLinkHostileDist); got != "" {
			t.Errorf("%v: hostiles far away at full life must not end the wait: %q", c, got)
		}
		if got := linkDanger(heroSnap(c, 283, 283, 0, 0), cat, DefaultLinkHostileDist); got != "" {
			t.Errorf("%v: quiet level: %q", c, got)
		}
	}
	town := heroSnap(d2.Paladin, 10, 283, 5, 3)
	town.Player.Area = 1
	if got := linkDanger(town, cat, DefaultLinkHostileDist); got != "" {
		t.Errorf("town: %q", got)
	}
	if linkDanger(nil, cat, 20) != "" {
		t.Error("nil snapshot")
	}
}

// The throttle runs on the injected clock: wall time passing does not matter, virtual time does.
func TestLinkThrottleUsesTheInjectedClock(t *testing.T) {
	now := time.Unix(1000, 0)
	due := linkThrottle(func() time.Time { return now })
	if !due() || due() {
		t.Fatal("first call must pass, an immediate second must not")
	}
	now = now.Add(linkCheckEvery - time.Millisecond)
	if due() {
		t.Fatal("passed early")
	}
	now = now.Add(time.Millisecond)
	if !due() {
		t.Fatal("did not pass after linkCheckEvery of fake time")
	}
}
