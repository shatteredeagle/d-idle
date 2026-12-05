package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/cheat"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/launch"
	"d2lod-bot/internal/mem"
	"d2lod-bot/internal/nav"
)

// The Catacombs areas on the way (Levels.txt ids, V internal/boss/act1.go): the waypoint is Catacombs Level 2.
const (
	areaCata2 = 35
	areaCata3 = 36
	areaCata4 = 37
)

// runArrive walks the hero from where it stands (the Rogue Encampment, or anywhere on the way) to the measuring spot of the
// experiment: Catacombs 2 by waypoint, down to Catacombs 4, then to a point `-spot` subtiles from Andariel on the line to
// her, and stops there. It sends only real input (the navigator's clicks and the combat package's casts, the same code as
// cmd/bossrun, which it copies for its setup); it writes nothing to the game. It prints one summary line and exits 0 only
// when the hero stands within 3 subtiles of the wanted distance and she is alive and in sight.
//
//	fiddyn arrive [-dist 30] [-timeout 10m] [-gamedir DIR] [-cache DIR] [-dry]
func runArrive(ctx context.Context, args []string) int {
	fs := flag.NewFlagSet("fiddyn arrive", flag.ContinueOnError)
	spot := fs.Int("dist", 30, "wanted distance to her in subtiles (6 cells)")
	timeout := fs.Duration("timeout", 10*time.Minute, "hard limit for the walk")
	gameDir := fs.String("gamedir", os.Getenv("D2BOT_GAMEDIR"), "Diablo II install (default: the instance's prefix)")
	cache := fs.String("cache", "/tmp/d2lod-fiddyn-cache", "table cache directory")
	clearR := fs.Int("clear", 40, "kill every other monster within this many subtiles while she is 46 to 80 subtiles away (0: off; keep it at 40 or less, she must stay out of the radius)")
	wf := addWin(fs)
	godReason := fs.String("god", "", "REASON: run the walk under the logged god-mode SETUP cheat (throwaway only); it ends before the window")
	frameAddr := fs.String("frame-addr", "", "with -then-window: the frame counter address")
	runID := fs.String("run", "", "with -then-window: run id of the marker")
	life := fs.Int("life", 8000, "with -then-window: hero life and max life after god mode ends (SETUP write before the marker)")
	thenWindow := fs.Bool("then-window", false, "after reaching the spot: end god mode, write the life, mark the run start and record the window at once")
	noYield := fs.Bool("noyield", false, "no fighting on the way (only with -god: the navigator walks and teleports through the crowd)")
	tele := fs.Bool("tele", false, "the last leg to the spot is a Teleport hop instead of a walk (a crowd blocks the walk)")
	dry := fs.Bool("dry", false, "read only: print where hero and she are, send no input")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	e, nv, cb, closeFn, err := arriveEnv(ctx, log, *gameDir, *cache, *dry)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn arrive: setup:", err)
		return 3
	}
	defer closeFn()
	if *dry {
		return arriveReport(e, 0)
	}
	snap := func() *d2.Snapshot {
		s, err := e.Snapshot()
		if err != nil || s == nil || s.Player == nil {
			return nil
		}
		return s
	}
	step := func(name string, area int, f func(context.Context, int) error) bool {
		if s := snap(); s != nil && s.Player.Area == area {
			return true
		}
		for try := 0; try < 4 && ctx.Err() == nil; try++ {
			if err := f(ctx, area); err != nil {
				fmt.Fprintf(os.Stderr, "fiddyn arrive: %s (try %d): %v\n", name, try+1, err)
			}
			if s := snap(); s != nil && s.Player.Area == area {
				return true
			}
		}
		return false
	}
	if *noYield {
		nv.Yield = nil
	}
	var stopGod func() error
	if *godReason != "" {
		gate := cheat.Gate{Allow: true, Env: cheat.DefaultEnv(), Actor: "fiddyn"}
		stopGod = gate.God(context.Background(), *godReason)
		time.Sleep(1500 * time.Millisecond)
		defer func() {
			if err := stopGod(); err != nil { // idempotent: the window path has stopped it already
				fmt.Fprintln(os.Stderr, "god stop (deferred):", err)
			}
		}()
	}
	s0 := snap()
	if s0 == nil {
		fmt.Fprintln(os.Stderr, "fiddyn arrive: no snapshot")
		return 3
	}
	if s0.Player.Area != areaCata4 {
		if s0.Player.Area != areaCata3 && !step("waypoint to Catacombs 2", areaCata2, nv.ToArea) {
			return 4
		}
		if s := snap(); s != nil && s.Player.Area == areaCata2 && !step("exit to Catacombs 3", areaCata3, nv.ExitTo) {
			return 4
		}
		if !step("exit to Catacombs 4", areaCata4, nv.ExitTo) {
			return 4
		}
	}
	cleared := 0
	backed := false
	backTries := 0
	// In Catacombs 4: look for her, walk toward her until she is in the list, then to the spot.
	for try := 0; try < 40 && ctx.Err() == nil; try++ {
		s := snap()
		if s == nil {
			e.Clock.Sleep(300 * time.Millisecond)
			continue
		}
		her, ok := andarielIn(s)
		if !ok {
			// the hint of internal/boss/act1.go, then exploring
			if err := nv.GoTo(ctx, input.Point{X: 22549, Y: 9520}); err != nil {
				fmt.Fprintln(os.Stderr, "fiddyn arrive: hint:", err)
				_ = nv.Explore(ctx, func() bool { s := snap(); _, ok := andarielIn(s); return s != nil && ok })
			}
			continue
		}
		d := dist(s.Player.X-her.X, s.Player.Y-her.Y)
		if *clearR > 0 && cleared < 12 && d < 46 && !backed {
			// too close to clear without waking or fighting her: back off to 60 subtiles on the line first
			ang := math.Atan2(float64(s.Player.Y-her.Y), float64(s.Player.X-her.X))
			if err := nv.GoTo(ctx, input.Point{X: her.X + int(60*math.Cos(ang)), Y: her.Y + int(60*math.Sin(ang))}); err != nil {
				fmt.Fprintln(os.Stderr, "fiddyn arrive: back off:", err)
				// pinned in the crowd: kill what stands next to the hero (radius 14 keeps her, 29 away, out of it) and try again
				if backTries++; backTries > 8 {
					backed = true
				}
				_, _ = cb.Clear(ctx, combat.ClearOpts{Radius: 14, Timeout: 30 * time.Second})
			} else {
				backed = true
			}
			continue
		}
		if *clearR > 0 && d <= 80 && d >= 46 && cleared < 12 {
			// Everything else near the spot must be dead before the window (she has no minions; another monster makes it VOID).
			// Done while she is outside her wake radius (35 subtiles), so she stays asleep.
			if n := others(s, *clearR); n > 0 {
				cleared++
				fmt.Fprintf(os.Stderr, "fiddyn arrive: %d other monsters within %d: clearing (round %d)\n", n, *clearR, cleared)
				_, _ = cb.Clear(ctx, combat.ClearOpts{Radius: *clearR, Timeout: 40 * time.Second})
				continue
			}
		}
		if math.Abs(d-float64(*spot)) <= 3 {
			rc := arriveReport(e, *spot)
			if rc != 0 || !*thenWindow {
				if stopGod != nil {
					fmt.Fprintln(os.Stderr, "god stop:", stopGod())
				}
				return rc
			}
			return finishAndRecord(ctx, e, stopGod, wf, *frameAddr, *runID, *life)
		}
		// the point on the line her -> hero at the wanted distance, then nearby points on a ring if that one is not reachable
		for _, a := range []float64{0, 0.26, -0.26, 0.52, -0.52, 0.79, -0.79} {
			bx, by := float64(s.Player.X-her.X), float64(s.Player.Y-her.Y)
			ang := math.Atan2(by, bx) + a
			px, py := her.X+int(float64(*spot)*math.Cos(ang)), her.Y+int(float64(*spot)*math.Sin(ang))
			var gerr error
			if *tele {
				gerr = nv.TeleportTo(ctx, px, py)
			} else {
				gerr = nv.GoTo(ctx, input.Point{X: px, Y: py})
			}
			if gerr == nil {
				break
			}
			fmt.Fprintln(os.Stderr, "fiddyn arrive: leg:", gerr)
		}
	}
	fmt.Fprintln(os.Stderr, "fiddyn arrive: did not reach the spot")
	arriveReport(e, *spot)
	return 5
}

func dist(dx, dy int) float64 { return math.Hypot(float64(dx), float64(dy)) }

func andarielIn(s *d2.Snapshot) (d2.Unit, bool) {
	if s == nil {
		return d2.Unit{}, false
	}
	for _, u := range s.Monsters {
		if u.Class == andarielClass && u.Alive() {
			return u, true
		}
	}
	return d2.Unit{}, false
}

func arriveReport(e *env.Env, spot int) int {
	s, err := e.Snapshot()
	if err != nil || s == nil || s.Player == nil {
		fmt.Println("arrive: no snapshot", err)
		return 3
	}
	p := s.Player
	her, ok := andarielIn(s)
	if !ok {
		fmt.Printf("arrive: area=%d hero=%d,%d life=%d/%d Andariel not in the list\n", p.Area, p.X, p.Y, p.Life, p.MaxLife)
		return 1
	}
	d := dist(p.X-her.X, p.Y-her.Y)
	mode := ModeName(her.Mode)
	fmt.Printf("arrive: area=%d hero=%d,%d life=%d/%d her=%d,%d mode=%s distance=%.1f wanted=%d\n", p.Area, p.X, p.Y, p.Life, p.MaxLife, her.X, her.Y, mode, d, spot)
	if spot > 0 && math.Abs(d-float64(spot)) > 3 {
		return 1
	}
	return 0
}

// arriveEnv builds the nav and combat the way cmd/bossrun's setup does (a copy: package main cannot be imported).
func arriveEnv(ctx context.Context, log *slog.Logger, gameDir, cache string, dry bool) (*env.Env, *nav.Navigator, *combat.Fighter, func(), error) {
	src, err := mem.OpenGame() // honours D2BOT_INSTANCE
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if gameDir == "" {
		lc := launch.Defaults()
		if inst := os.Getenv("D2BOT_INSTANCE"); inst != "" && inst != "i0" {
			if home, err := os.UserHomeDir(); err == nil {
				if dir := filepath.Join(home, "Games", "d2lod-inst", inst); dirExists(dir) {
					lc.Root = dir
				}
			}
		}
		lc.Resolve()
		gameDir = lc.GameDir
	}
	db, err := data.Open(gameDir, filepath.Join(cache, "tables"))
	if err != nil {
		src.Close()
		return nil, nil, nil, nil, fmt.Errorf("game tables (gamedir %s): %w", gameDir, err)
	}
	tune := env.DefaultTuning()
	e := &env.Env{ID: env.InstanceID(os.Getenv("D2BOT_INSTANCE")), Log: log, Mem: src, Read: d2.New(src), World: d2map.NewTracker(src),
		Data: db, Tune: &tune, Clock: env.RealClock{}, Emit: func(goals.Event) {}}
	if dry {
		e.In = input.NewFake(input.Point{})
	} else {
		e.In = input.NewGame(input.NewClient(""), input.Reader{Src: src})
	}
	nv := nav.New(e)
	cb := combat.New(e, nv)
	cat := combat.NewCatalog(e.Data)
	nv.TeleportKeyFn = cb.TeleportKey // as cmd/d2bot/telewire.go does (bossrun does not)
	nv.Yield = bot.PackYield(bot.YieldDeps{
		Timeout:  4 * time.Second,
		Snapshot: e.Snapshot,
		Friendly: func(s *d2.Snapshot, u d2.Unit) bool { return combat.IsFriendly(s, u, cat) },
		Clear: func(ctx context.Context, radius int, timeout time.Duration) error {
			_, err := cb.Clear(ctx, combat.ClearOpts{Radius: radius, Timeout: timeout, Yield: true})
			return err
		},
	})
	if rows, err := combat.LoadListRows(gameDir, db); err != nil {
		log.Warn("skill list rows unavailable: hotkeys cannot be bound", "err", err)
	} else {
		cb.SetListRows(rows)
	}
	if !dry {
		if err := cb.EnsureHotkeys(ctx); err != nil {
			log.Warn("hotkeys not ensured", "err", err)
		}
	}
	return e, nv, cb, func() { src.Close() }, nil
}

func dirExists(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

// others counts the living monsters other than her within r subtiles of the hero (town people and pets are not counted).
func others(s *d2.Snapshot, r int) int {
	n := 0
	for _, u := range s.Monsters {
		if u.Class != andarielClass && u.Alive() && u.Class != 0 && dist(u.X-s.Player.X, u.Y-s.Player.Y) <= float64(r) {
			n++
		}
	}
	return n
}

// finishAndRecord ends god mode (it restores the real max life), writes the 8,000 life pool (SETUP, ledgered), marks the
// run start and records the window straight away; the three steps take a couple of seconds, during which she may already
// act (the first 100 frames are ignored by the analysis).
func finishAndRecord(ctx context.Context, e *env.Env, stopGod func() error, wf winFlags, frameAddr, run string, life int) int {
	if stopGod != nil {
		if err := stopGod(); err != nil {
			fmt.Fprintln(os.Stderr, "fiddyn: god stop:", err)
		}
	}
	ce := cheat.DefaultEnv()
	for _, st := range []int{7, 6} {
		_, err := ce.Do(ctx, cheat.Request{Kind: cheat.KindSetStat, Actor: "fiddyn", Reason: "fiddyn SETUP: hero life and max life " + fmt.Sprint(life) + " before the run marker (dynamic fidelity, throwaway Fiddy)",
			Params: map[string]any{"unit": "both", "vec": "both", "stat": st, "value": life * 256}})
		if err != nil {
			fmt.Fprintln(os.Stderr, "fiddyn: setstat:", err)
			return 3
		}
	}
	if err := ce.Ledger.MarkRun(run, "fiddyn", ce.Instance, "fiddyn: setup done, measured window starts", time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn: marker:", err)
		return 3
	}
	acts, err := ParseActs(*wf.acts)
	if err != nil {
		return 2
	}
	src, ok := e.Mem.(*mem.Proc)
	if !ok {
		fmt.Fprintln(os.Stderr, "fiddyn: no process")
		return 3
	}
	return playWindow(ctx, src, wf, 20*time.Millisecond, frameAddr, 24, acts)
}
