package d2dctl

import (
	"context"
	"strings"
	"testing"
	"time"
)

// stuckApproach runs approach against a player that never moves, with the camp grid so routeAround keeps planning
// cells>0 (the SXPC6683 livelock). Virtual time advances per Pause only.
func stuckApproach(t *testing.T, state string) (error, time.Duration) {
	t.Helper()
	oldPause, oldNow := Pause, Now
	t.Cleanup(func() { Pause, Now = oldPause, oldNow })
	virt := time.Unix(0, 0)
	Pause = func(ctx context.Context, d time.Duration) error {
		virt = virt.Add(d)
		if virt.Sub(time.Unix(0, 0)) > time.Hour {
			t.Fatal("approach still running after a game hour")
		}
		return ctx.Err()
	}
	Now = func() time.Time { return virt }
	grid := strings.Join(campGrid(t), "\n") + "\nok\n"
	rep := map[string]string{"npcs": "Kashya\t64\t-148\t1\t7\t17.10\t18.30\nok\n", "debug grid 5": grid}
	if state != "" {
		rep["state"] = state
	}
	_, c := startStub(t, rep, func(line string, s *stub) {
		s.rep["debug level"] = "ok 1 26.40 20.50 20 12 0 0\n"
	})
	err := c.ApproachNPC(context.Background(), 7, 15*time.Second)
	return err, virt.Sub(time.Unix(0, 0))
}

func TestApproachStuckPlayerEndsAtCap(t *testing.T) {
	err, el := stuckApproach(t, "")
	if err == nil {
		t.Fatal("expected a failure")
	}
	// base 15 s + straight line (about 11 cells) + 90 s of renewals + one round
	if el > 15*time.Second+12*time.Second+approachRenewCap+30*time.Second {
		t.Fatalf("ended after %v of game time", el)
	}
	for _, want := range []string{"npc 7", "Kashya", "renewal cap", "player at 26.4,20.5"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

func TestApproachDeadPlayerBails(t *testing.T) {
	err, el := stuckApproach(t, "ok screen=ingame life=0/80 mana=10/10\n")
	if err == nil || !strings.Contains(err.Error(), "dead") {
		t.Fatalf("want a dead error, got %v", err)
	}
	if el > 20*time.Second {
		t.Fatalf("took %v", el)
	}
}

// A walk that progresses and a long route still succeed (camp world: stall cells beside the camp block).
func TestApproachProgressAndLongRouteStillSucceed(t *testing.T) {
	for _, c := range [][2]float64{{26.4, 20.5}, {27.7, 20.6}} {
		if _, err, _ := campWorldApproach(t, c[0], c[1], 0); err != nil {
			t.Errorf("from %v: %v", c, err)
		}
	}
	// two legs dropped: still reached after extra renewals, below the cap
	if w, err, el := campWorldApproach(t, 26.4, 20.5, 2); err != nil || el > 15*time.Second+approachRenewCap {
		t.Errorf("dropped legs: %v after %v (player at %.1f,%.1f)", err, el, w.x, w.y)
	}
}

// The portal target goes through the same approach: a player that never moves ends at the cap, naming the target.
func TestEnterPortalStuckPlayerEndsAtCap(t *testing.T) {
	oldPause, oldNow := Pause, Now
	t.Cleanup(func() { Pause, Now = oldPause, oldNow })
	virt := time.Unix(0, 0)
	Pause = func(ctx context.Context, d time.Duration) error {
		virt = virt.Add(d)
		if virt.Sub(time.Unix(0, 0)) > time.Hour {
			t.Fatal("approach still running after a game hour")
		}
		return ctx.Err()
	}
	Now = func() time.Time { return virt }
	grid := strings.Join(wallGrid(), "\n") + "\nok\n"
	_, c := startStub(t, map[string]string{"debug portals": "0 2 27.7 48.1\n1 1 14.0 6.0\nok\n", "npcs": "ok\n", "debug grid 5": grid, "debug level": "ok 1 6.00 6.00 20 12 0 0\n"}, nil)
	err := c.EnterPortal(context.Background())
	if err == nil || !strings.Contains(err.Error(), "renewal cap") || !strings.Contains(err.Error(), "portal") {
		t.Fatalf("want a cap error naming the portal, got %v", err)
	}
	if el := virt.Sub(time.Unix(0, 0)); el > 15*time.Second+60*time.Second+approachRenewCap+30*time.Second {
		t.Fatalf("ended after %v", el)
	}
}
