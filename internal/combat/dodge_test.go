package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

func playerWith(life, maxLife int, states ...int) *d2.Player {
	p := &d2.Player{Life: life, MaxLife: maxLife}
	for _, s := range states {
		p.States[s>>5] |= 1 << (uint(s) & 31)
	}
	return p
}

func TestCurseDangerAndRetreat(t *testing.T) {
	ids := d2.DefaultCurseIDs
	if got := CurseDanger(playerWith(100, 100), DangerNone); got != DangerNone {
		t.Fatalf("no curse: %d", got)
	}
	for _, id := range []int{ids.Amplify, ids.Decrepify, ids.LowerResist, ids.Weaken, ids.IronMaiden} {
		if got := CurseDanger(playerWith(100, 100, id), DangerNone); got != DangerElite {
			t.Fatalf("state %d: %d", id, got)
		}
	}
	if got := CurseDanger(playerWith(100, 100, ids.Amplify), DangerDeadly); got != DangerDeadly {
		t.Fatalf("must not lower: %d", got)
	}
	if !CurseRetreat(playerWith(50, 100, ids.Amplify), 60) || CurseRetreat(playerWith(70, 100, ids.Amplify), 60) {
		t.Fatal("amplify threshold")
	}
	if CurseRetreat(playerWith(10, 100, ids.Weaken), 60) || CurseRetreat(playerWith(10, 100, ids.Amplify), 0) || CurseRetreat(nil, 60) {
		t.Fatal("only amplify/iron maiden, knob 0 off, nil safe")
	}
}

func TestResolveCurseIDs(t *testing.T) {
	ids := d2.ResolveCurseIDs(func(n string) (int, bool) { return 77, n == "decrepify" })
	if ids.Decrepify != 77 || ids.Amplify != d2.DefaultCurseIDs.Amplify {
		t.Fatalf("%+v", ids)
	}
}

func TestFightTelemetry(t *testing.T) {
	var ft FightTelemetry
	ft.Area, ft.Diff, ft.Danger = 3, 1, 2
	for _, l := range []int{100, 80, 90, 40, 60} {
		ft.Sample(&d2.Player{Life: l, MaxLife: 100})
	}
	ft.Dodges = 2
	got := ft.Finish(ClearResult{Kills: 7, Potions: 2, Elapsed: 12 * time.Second})
	want := "fight area=3 diff=1 danger=2 kills=7 damage=70 minlife=40 potions=2 dodges=2 sec=12 casts=0 kites=0 approaches=0 novas=0 forced=0 castsPerSec=0.00 end= remaining=0 life=0 mana=0"
	if got != want {
		t.Fatalf("\n got %s\nwant %s", got, want)
	}
}

// A d2d snapshot lists a monster's missile (OwnerType 1) and the player's own (OwnerType 0, same id value as a
// monster may have): only the first is hostile; with no missiles nothing is.
func TestHostileMissilesD2dShape(t *testing.T) {
	snap := &d2.Snapshot{Player: &d2.Player{ID: 1, X: 100, Y: 100}}
	if got := hostileMissiles(snap); len(got) != 0 {
		t.Fatalf("no missiles: %v", got)
	}
	snap.Missiles = []d2.Unit{
		{ID: 5, Class: 41, OwnerType: 1, OwnerID: 752, X: 103, Y: 100},
		{ID: 6, Class: 7, OwnerType: 0, OwnerID: 1, X: 101, Y: 100},
	}
	if got := hostileMissiles(snap); len(got) != 1 || got[0].X != 103 {
		t.Fatalf("hostile %v", got)
	}
}

// The real rows after the d2d source's speed filter: the hostile shaman bolt (monster 26) is dodged, the player's own
// Fire Bolt is not (the hit effect never got here).
func TestHostileMissilesRealRows(t *testing.T) {
	snap := &d2.Snapshot{Player: &d2.Player{ID: 1, X: 100, Y: 100}, Missiles: []d2.Unit{
		{Class: 58, OwnerType: 0, OwnerID: 1, X: 102, Y: 100},
		{Class: 22, OwnerType: 1, OwnerID: 26, X: 104, Y: 100},
	}}
	if got := hostileMissiles(snap); len(got) != 1 || got[0].X != 104 {
		t.Fatalf("hostile %v", got)
	}
}
