package bot

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/task"
)

func TestRouteGuardBlocksTheMonasteryRoad(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 8)
	g.r.poll()
	s := g.r.latest()
	if why := g.r.routeGuardWhy(s); !strings.Contains(why, "no merc, clvl 8 < 10") {
		t.Fatalf("guard verdict %q", why)
	}
	for _, a := range []int{7, 26, 27, 28, 29, 30, 33, 37} {
		if why := g.r.areaAllowed(s, a); !strings.Contains(why, "route guard") {
			t.Errorf("area %d: %q", a, why)
		}
	}
	for _, a := range []int{2, 3, 4, 5, 6, 17} {
		if why := g.r.areaAllowed(s, a); why != "" {
			t.Errorf("area %d must stay open: %q", a, why)
		}
	}
	err := g.r.routeAllowed(s, 3, 28, []int{7, 26, 27, 28})
	if !errors.Is(err, errAreaGated) || !strings.Contains(err.Error(), "route guard") {
		t.Fatalf("walk to the Barracks: %v", err)
	}
	if err := g.r.routeAllowed(s, 3, 1, []int{2, 1}); err != nil {
		t.Fatalf("walk to town: %v", err)
	}
	// the knob 0 switches the guard off
	g.r.e.Tune.Route.MonasteryMinLevel = 0
	if why := g.r.routeGuardWhy(s); why != "" {
		t.Fatalf("guard off: %q", why)
	}
	if err := g.r.routeAllowed(s, 3, 28, []int{7, 26, 27, 28}); err != nil {
		t.Fatalf("guard off, walk: %v", err)
	}
}

func TestLevelPickerNeverEmptyWhileTheRoadIsClosed(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 12)
	g.r.poll()
	s := g.r.latest()
	ex := map[int]bool{}
	g.r.guardedAreas(s, ex)
	for _, a := range []int{7, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37} {
		if !ex[a] {
			t.Errorf("area %d not excluded", a)
		}
	}
	if ex[3] || ex[17] {
		t.Error("Cold Plains and Burial Grounds must stay pickable")
	}
	t6 := g.r.e.Tune.Bot
	for lvl := 12; lvl <= 30; lvl++ {
		st, ok := g.r.d.Plan.Pick("normal", lvl, PickOptions{Margin: t6.LevelMargin, Slack: t6.LeaveSlack, Acts: map[int]bool{1: true}, Exclude: ex, FullKit: true})
		if !ok || task.RouteGuarded(task.Area(st.Area)) {
			t.Fatalf("clvl %d: picked %+v ok=%v", lvl, st, ok)
		}
	}
}

func TestFillRouteLogsOncePerChange(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 8)
	buf := &bytes.Buffer{}
	g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	g.r.poll()
	for i := 0; i < 3; i++ {
		w, err := taskEnv{g.r}.World(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(w.RouteBlocked, "no merc, clvl 8 < 10") || w.RouteMinLevel != 10 || w.ImbueMinLevel != 20 || !w.ImbueNeedsMerc {
			t.Fatalf("world %+v", w)
		}
	}
	if n := strings.Count(buf.String(), "route guard: blocked monastery (no merc, clvl 8 < 10)"); n != 1 {
		t.Fatalf("%d log lines:\n%s", n, buf.String())
	}
}

func TestCorpseNotRetrievedFromClosedRoadOrCrowdSpot(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 12)
	g.r.poll()
	s := g.r.latest()
	now := g.clock.Now()
	rec := &recovery{rec: DeathRecord{Time: now, Area: 7, CorpseValue: 5000, Autopsy: &Autopsy{HostilesNear: 22}}, area: 7}
	// a kit-only refusal ("no town portal") is left to the after-death chores, which restock before the run (card
	// corpseretrieve); gotoDeathArea asks the full guard again when the run sets out
	if ok, why := g.r.retrievalDecision(rec, s); !ok {
		t.Fatalf("kit-only guard refusal decided the corpse: %q (guard %q)", why, g.r.areaGuardWhy(s, 7))
	}
	// a level refusal stands
	g.r.e.Tune.Route.MonasteryMinLevel = 20
	rec = &recovery{rec: rec.rec, area: 7}
	ok, why := g.r.retrievalDecision(rec, s)
	if ok || !strings.Contains(why, "route guard") {
		t.Fatalf("guarded area corpse: %v %q", ok, why)
	}
	// guard off: a crowd death in an area that already killed once in 12 h is not walked into again
	g.r.e.Tune.Route.MonasteryMinLevel = 0
	g.r.obMu.Lock()
	g.r.dlog.add(DeathRecord{Time: now.Add(-3 * time.Hour), Area: 7})
	g.r.dlog.add(rec.rec)
	g.r.obMu.Unlock()
	ok, why = g.r.retrievalDecision(rec, s)
	if ok || !strings.Contains(why, "crowd") {
		t.Fatalf("crowd spot again: %v %q", ok, why)
	}
	// an old death (13 h) does not count
	g2 := campaignRig(t, &fakeQuests{}, 12)
	g2.r.poll()
	g2.r.e.Tune.Route.MonasteryMinLevel = 0
	now = g2.clock.Now()
	rec2 := &recovery{rec: DeathRecord{Time: now, Area: 7, CorpseValue: 5000, Autopsy: &Autopsy{HostilesNear: 22}}, area: 7}
	g2.r.obMu.Lock()
	g2.r.dlog.add(DeathRecord{Time: now.Add(-13 * time.Hour), Area: 7})
	g2.r.dlog.add(rec2.rec)
	g2.r.obMu.Unlock()
	if ok, why := g2.r.retrievalDecision(rec2, g2.r.latest()); !ok {
		t.Fatalf("old death must not block: %q", why)
	}
}

func TestDenFloorPerClassAndPickerExclusion(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 3)
	g.r.e.Tune.Campaign.DenMinLevelCaster, g.r.e.Tune.Campaign.DenMinLevelMelee = 5, 3
	g.r.poll()
	s := g.r.latest()
	for class, want := range map[d2.Class]int{d2.Sorceress: 5, d2.Necromancer: 5, d2.Druid: 5, d2.Amazon: 5, d2.Paladin: 3, d2.Barbarian: 3, d2.Assassin: 3} {
		s.Player.Class = class
		if got := g.r.denFloor(s); got != want {
			t.Errorf("%v: den floor %d, want %d", class, got, want)
		}
	}
	s.Player.Class, s.Player.Difficulty = d2.Sorceress, d2.Normal
	for lvl, excluded := range map[int]bool{3: true, 4: true, 5: false} {
		s.Player.Level = lvl
		ex := map[int]bool{}
		g.r.guardedAreas(s, ex)
		if ex[areaDenOfEvil] != excluded {
			t.Errorf("sorceress clvl %d: den excluded=%v, want %v", lvl, ex[areaDenOfEvil], excluded)
		}
	}
}

func TestEffectiveFloorLinesLoggedOncePerChange(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 8)
	buf := &bytes.Buffer{}
	g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	g.r.poll()
	for i := 0; i < 3; i++ {
		if _, err := (taskEnv{g.r}).World(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	out := buf.String()
	for _, want := range []string{"route guard: monastery floor=10 (merc=none)", "route guard: forgotten tower floor=15 (merc=none)", "route guard: andariel floor=11 (merc=none)"} {
		if n := strings.Count(out, want); n != 1 {
			t.Errorf("%q logged %d times:\n%s", want, n, out)
		}
	}
}

// Review fbrecover finding 4: the way out of a guarded area was a shut door, 314 of 347 exits failed. After two failed
// exits with nothing hostile near the hero leaves the game (a new game starts in town), logged once; with a hostile near
// it keeps trying. Two classes.
func TestGuardExitLeavesTheGameAfterTwoFailures(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g := campaignRig(t, &fakeQuests{}, 14)
			g.r.d.Cycler = fakeCycler{g.w}
			g.town.toTownErr = errors.New("no town portal available")
			g.mover.routeFn = func(from, to int) ([]int, error) { return nil, errors.New("door shut") }
			g.w.set(func(w *world) { w.class = cl; w.area = 21 })
			g.r.poll()
			buf := new(bytes.Buffer)
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			c := control{goal: &goals.Goal{}}
			for i := 0; i < 2; i++ {
				g.r.guardedExit(context.Background(), g.r.latest(), c)
				if g.w.count("newgame") != 0 {
					t.Fatalf("left the game after %d failures", i+1)
				}
			}
			g.r.guardedExit(context.Background(), g.r.latest(), c)
			if g.w.count("newgame") != 1 {
				t.Fatalf("no new game after two failed exits: %s", g.w.log())
			}
			if n := strings.Count(buf.String(), "two exits failed"); n != 1 {
				t.Fatalf("logged %d times", n)
			}
		})
	}
}

func TestGuardExitKeepsTryingWithAHostileNear(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 14)
	g.r.d.Cycler = fakeCycler{g.w}
	g.town.toTownErr = errors.New("no town portal available")
	g.mover.routeFn = func(from, to int) ([]int, error) { return nil, errors.New("door shut") }
	g.w.set(func(w *world) {
		w.area = 21
		w.mons = []d2.Unit{{ID: 9, Type: d2.TypeMonster, Class: 10, Mode: d2.MonModeStand, X: 103, Y: 100}}
	})
	g.r.poll()
	if g.r.hostileNear(g.r.latest(), guardQuietRadius) == 0 {
		t.Skip("the rig's monster is not counted as hostile near")
	}
	c := control{goal: &goals.Goal{}}
	for i := 0; i < 4; i++ {
		g.r.guardedExit(context.Background(), g.r.latest(), c)
	}
	if g.w.count("newgame") != 0 {
		t.Fatalf("left the game with a hostile near: %s", g.w.log())
	}
}

// RJ6186: the broke waive fired but the board step still refused "route guard (no town portal)" because taskEnv.World
// built RouteBlocked from the unwaived HasTP. Drive the step the board runs (travel to Tamoe Highland), not guardWorld.
func TestBrokeWaiveReachesBoardStep(t *testing.T) {
	const tamoe, rogueCamp = 7, 1
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, tc := range []struct {
			name        string
			gold        int
			scroll      bool
			wait        time.Duration
			wantRefusal bool
		}{
			{"before the clock: refused", 10, false, 29 * time.Minute, true},
			{"past the clock: waived", 10, false, 31 * time.Minute, false},
			{"scroll in the pack: unchanged", 10, true, 31 * time.Minute, false},
		} {
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) {
				tu.Route.BrokeWaiveMin = 30
			})
			g.w.set(func(w *world) {
				w.class, w.level, w.area, w.maxL, w.life = class, 30, rogueCamp, 1400, 1400
				w.gold0, w.stash0 = tc.gold, 0
				var keep []d2.Unit
				for _, u := range w.items {
					if tc.scroll || (u.Class != 1 && u.Class != 5) {
						keep = append(keep, u)
					}
				}
				for i := 0; i < 4; i++ {
					keep = append(keep, d2.Unit{ID: uint32(700 + i), Type: d2.TypeItem, Class: 1, Item: &d2.Item{Where: d2.ContBelt}})
				}
				w.items = keep
			})
			ready := func() *task.Fault {
				g.r.poll()
				w, err := taskEnv{g.r}.World(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				if tc.wantRefusal && w.HasTP {
					t.Errorf("%v %s: World.HasTP must keep the real value", class, tc.name)
				}
				return task.StepTravel("t", "t", tamoe, func(task.World) bool { return false }).Ready(w)
			}
			if f := ready(); !tc.scroll && (f == nil || !strings.Contains(f.Why, "no town portal")) {
				t.Fatalf("%v %s: first ask %+v, want the refusal (arms the clock)", class, tc.name, f)
			}
			g.clock.Sleep(tc.wait)
			f := ready()
			has := f != nil && strings.Contains(f.Why, "no town portal")
			if has != tc.wantRefusal {
				t.Errorf("%v %s: fault %+v, want refusal=%v", class, tc.name, f, tc.wantRefusal)
			}
		}
	}
}
