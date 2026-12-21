package resource

import (
	"testing"
	"time"
)

func TestCastGuardBlocked(t *testing.T) {
	known := CastGuard{Mode: 1, ExposureSec: 3, LifeFrac: 0.5, DmgKnown: true, Incoming: 10}
	for _, c := range []struct {
		name string
		g    CastGuard
		adj  int
		life int
		want bool
	}{
		{"old rule, 3 adjacent", CastGuard{}, 3, 100, true},
		{"old rule, 2 adjacent", CastGuard{}, 2, 100, false},
		{"new, 3 adjacent, safe sum", known, 3, 100, false},
		{"new, 1 adjacent, sum reaches half life", known, 1, 60, true},
		{"new, sum just under", known, 1, 61, false},
		{"new, terms missing, 3 adjacent: old rule", CastGuard{Mode: 1, ExposureSec: 3, LifeFrac: 0.5}, 3, 1000, true},
		{"new, terms missing, 2 adjacent: old rule", CastGuard{Mode: 1, ExposureSec: 3, LifeFrac: 0.5}, 2, 1000, false},
		{"new, no exposure: old rule", CastGuard{Mode: 1, LifeFrac: 0.5, DmgKnown: true}, 3, 1000, true},
	} {
		if got, why := c.g.Blocked(c.adj, c.life); got != c.want || (got && why == "") {
			t.Errorf("%s: got %v %q want %v", c.name, got, why, c.want)
		}
	}
}

func TestAbortFightGuardReason(t *testing.T) {
	tu := DefaultTuning()
	in := Input{Life: tu.Chicken(0), MaxLife: 100, Mana: 10, MaxMana: 10, HasTP: true, Hostiles: 5, Adjacent: 1, LastTripGold: -1,
		Skills: []Skill{staff}, CastGuard: CastGuard{Mode: 1, ExposureSec: 3, LifeFrac: 0.5, DmgKnown: true, Incoming: 100}}
	got := AbortFight(in, tu)
	if got.Kind != LeaveGame {
		t.Fatalf("got %v", got)
	}
}

// Card threatobs: the replay line 'expected damage 17,691 over 6.0 s' (127 life, RN6181) was an estimate nobody had
// taken; the observed rate bounds it.
func TestCastGuardObservedBound(t *testing.T) {
	rn := CastGuard{Mode: 1, ExposureSec: 6, LifeFrac: 0.5, DmgKnown: true, Incoming: 17691.0 / 6}
	if b, _ := rn.Blocked(1, 127); !b {
		t.Fatal("the prior alone (no hit seen) must still refuse")
	}
	rn.ObsKnown, rn.ObsDps = true, 0 // hit earlier, none in the window
	if b, why := rn.Blocked(1, 127); b {
		t.Fatalf("no recent damage must allow the cast: %s", why)
	}
	// 316 over 3.5 s reaches 45 (life 90); the fight lines show 10 damage in 1 s.
	g := CastGuard{Mode: 1, ExposureSec: 3.5, LifeFrac: 0.5, DmgKnown: true, Incoming: 316 / 3.5, ObsKnown: true, ObsDps: 10}
	if b, why := g.Blocked(4, 90); b {
		t.Fatalf("10 per second observed (35 over 3.5 s, limit 45) must allow: %s", why)
	}
	g.ObsDps = 40 // heavy damage observed: 140 against 45, refused as before
	if b, _ := g.Blocked(4, 90); !b {
		t.Fatal("a hero taking heavy damage must be refused")
	}
	g.ObsDps = 9999 // observed above the estimate never raises it
	if got := g.incoming(); got != g.Incoming {
		t.Fatalf("observed rate raised the estimate: %v", got)
	}
}

func TestHitTrail(t *testing.T) {
	var h HitTrail
	t0 := time.Unix(1000, 0)
	if _, known := h.Add(t0, 127, false); known {
		t.Fatal("known before any hit")
	}
	if _, known := h.Add(t0.Add(500*time.Millisecond), 127, false); known {
		t.Fatal("known with no loss")
	}
	dps, known := h.Add(t0.Add(time.Second), 117, false) // 10 lost
	if !known || dps < 9 || dps > 10.1 {
		t.Fatalf("dps %v known %v", dps, known)
	}
	h.Add(t0.Add(1500*time.Millisecond), 200, false) // a heal does not cancel the loss
	if dps, _ = h.Add(t0.Add(2*time.Second), 200, false); dps < 4 {
		t.Fatalf("heal hid the hit: %v", dps)
	}
	if dps, known = h.Add(t0.Add(30*time.Second), 200, false); !known || dps != 0 {
		t.Fatalf("window expiry: %v %v", dps, known)
	}
	if _, known = h.Add(t0.Add(31*time.Second), 200, true); known {
		t.Fatal("town must reset")
	}
}
