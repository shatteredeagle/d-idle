package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"d2lod-bot/internal/cheat"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2denv"
	"d2lod-bot/internal/d2dinput"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
)

const catacombs4 = 37 // Levels.txt id of Catacombs Level 4 (V internal/boss/encounters.json)

// Candidates lists the cells on a ring of radius r (cells) round her, starting on the side of the hero's arrival cell and
// widening by 15 degrees to each side. The first walkable one is the hero spot: "r cells from her, on the way in". Pure,
// so the same rule is tested offline; the walkability check is the warp verified below.
func Candidates(herX, herY, arrX, arrY, r float64) [][2]float64 {
	base := math.Atan2(arrY-herY, arrX-herX)
	var out [][2]float64
	for k := 0; k < 24; k++ {
		off := float64((k+1)/2) * 15 * math.Pi / 180
		if k%2 == 1 {
			off = -off
		}
		a := base + off
		out = append(out, [2]float64{herX + r*math.Cos(a), herY + r*math.Sin(a)})
	}
	return out
}

// d2dCheat sends one ledgered setup verb: the ledger entry is written before the verb (reason required), a second line
// follows with the reply. Only setup verbs, before the run marker.
type d2dCheat struct {
	l    *cheat.Ledger
	c    *d2dctl.Client
	char string
	run  string
}

func (d *d2dCheat) do(ctx context.Context, verb, reason string) (string, error) {
	e := cheat.Entry{Time: time.Now().UTC(), Actor: "fiddyn", Instance: "d2d-lab", Character: d.char, Kind: "d2d-debug",
		Params: map[string]any{"verb": verb}, Reason: "fiddyn SETUP: " + reason, Run: d.run}
	if err := d.l.Append(e); err != nil {
		return "", err
	}
	r, err := d.c.Do(ctx, verb)
	out := ""
	if r != nil {
		out = strings.TrimSpace(strings.Join(append(append([]string{}, r.Lines...), r.Rest), "\n"))
	}
	e.Time, e.Success, e.After = time.Now().UTC(), err == nil, map[string]any{"reply": out}
	if err != nil {
		e.Error = err.Error()
	}
	_ = d.l.Append(e)
	return out, err
}

func runD2D(ctx context.Context, args []string) int {
	fs := flag.NewFlagSet("fiddyn d2d", flag.ContinueOnError)
	wf := addWin(fs)
	sock := fs.String("sock", os.Getenv("D2D_SOCK"), "control socket of a running lockstep d2d (attach) or the path the managed d2d listens on")
	bin := fs.String("bin", os.Getenv("D2D_BIN"), "d2d binary to start (empty: attach to -sock)")
	gamedir := fs.String("gamedir", os.Getenv("D2D_DATA"), "game data directory (read only)")
	home := fs.String("home", "", "d2d XDG home (default OUT dir sibling)")
	cache := fs.String("cache", "", "extracted tables cache")
	class := fs.Int("class", 4, "d2d UI-order class index of the new character (4 = Sorceress, 2 = Paladin; see internal/d2dinput.Spec)")
	name := fs.String("name", "Fiddyd", "throwaway character name (--no-save, nothing is stored)")
	seed := fs.Int64("seed", 1, "map seed (free: the distribution is what is compared)")
	level := fs.Int("level", 18, "hero level (SETUP: debug stat 12)")
	life := fs.Int("life", 8000, "hero life and max life in points (SETUP, so she cannot kill the hero)")
	radius := fs.Float64("spot-cells", 6, "hero spot: cells from her spawn")
	ledgerPath := fs.String("ledger", os.Getenv("D2CHEAT_LEDGER"), "cheat ledger (setup writes; the run marker)")
	run := fs.String("run", "", "run id for the marker (default fiddyn-<window>)")
	extra := fs.String("probe", "", "rehearsal only: semicolon list of verbs run (ledgered when they start with debug) after the equip and printed, then the run goes on")
	crowd := fs.Int("crowd", 0, "SETUP: this many hostile monsters spawned on a ring round the hero before the marker (the game.exe crowd; windows then keep other monsters near)")
	crowdMon := fs.String("crowd-mon", "darkone1", "MonStats id of the crowd monster")
	potions := fs.Bool("potions", true, "give one healing potion (belt 1) and one antidote (belt 2) as SETUP")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	acts, err := ParseActs(*wf.acts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn:", err)
		return 2
	}
	if *sock == "" {
		fmt.Fprintln(os.Stderr, "fiddyn d2d: need -sock (or $D2D_SOCK)")
		return 2
	}
	if *run == "" {
		*run = "fiddyn-" + *wf.window
	}
	if *ledgerPath == "" {
		fmt.Fprintln(os.Stderr, "fiddyn d2d: need -ledger or $D2CHEAT_LEDGER (every setup write is ledgered)")
		return 2
	}
	led := cheat.NewLedger(*ledgerPath)
	if err := led.Ensure(); err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn d2d: ledger:", err)
		return 3
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	var be *d2denv.Backend
	var c *d2dctl.Client
	if *bin != "" {
		h := *home
		if h == "" {
			h = filepath.Join(filepath.Dir(*ledgerPath), "d2dhome-"+*wf.window)
		}
		if err := os.MkdirAll(h, 0o700); err != nil {
			fmt.Fprintln(os.Stderr, "fiddyn:", err)
			return 3
		}
		cc := *cache
		if cc == "" {
			cc = filepath.Join(filepath.Dir(*ledgerPath), "tables")
		}
		db, err := data.Open(*gamedir, cc)
		if err != nil {
			fmt.Fprintln(os.Stderr, "fiddyn: game tables:", err)
			return 3
		}
		tune := env.DefaultTuning()
		be, err = d2denv.Build(ctx, d2denv.Config{ID: "fiddyn", Log: log, Tune: &tune, Data: db, Sock: *sock, LinkWait: 30 * time.Second,
			Bin: *bin, DataDir: *gamedir, Home: h, Nice: 19, LogFile: filepath.Join(h, "d2d.out"),
			ExtraArgs: []string{"--toggle", "autoloot=off,autoparty=off", "--lockstep", "--lab-verbs"},
			Spec:      d2dinput.Spec{Name: *name, Class: *class, Seed: *seed, NoSave: true}})
		if err != nil {
			fmt.Fprintln(os.Stderr, "fiddyn: build:", err)
			return 3
		}
		defer be.Close()
		if err := be.Start(ctx, 0); err != nil {
			fmt.Fprintln(os.Stderr, "fiddyn: start d2d:", err)
			return 3
		}
		c = be.Client
	} else {
		c = d2dctl.New(*sock, d2dctl.Options{Timeout: 20 * time.Second})
		defer c.Close()
	}
	dc := &d2dCheat{l: led, c: c, char: *name, run: *run}
	spot, err := setupD2D(ctx, c, dc, *level, *life, *radius, *potions, *extra, *crowd, *crowdMon)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn d2d: setup:", err)
		return 4
	}
	if err := led.MarkRun(*run, "fiddyn", "d2d-lab", "fiddyn: setup done, measured window starts", time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn d2d: marker:", err)
		return 3
	}
	w, closeOut, err := openOut(*wf.out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn:", err)
		return 3
	}
	defer closeOut()
	w.Put(Header{K: "h", Engine: "d2d", Window: *wf.window, Frames: *wf.frames, Char: *name, Seed: *seed, Started: time.Now().UTC().Format(time.RFC3339),
		Binary: *wf.binary, Setup: fmt.Sprintf("level=%d life=%d potions=%v run=%s %s", *level, *life, *potions, *run, *wf.setup), Spot: spot, Frame: "lockstep tick", Acts: *wf.acts})
	f := RunWindow(ctx, &D2DSampler{C: c, Skip: true}, D2DActor{C: c}, Cfg{Frames: *wf.frames, Acts: acts, MaxWall: 40 * time.Minute, AllowNear: crowdAllow(*crowd)}, w, nil)
	n, _, werr := led.WritesAfterStart(*run)
	fmt.Fprintf(os.Stderr, "fiddyn d2d: window %s frames=%d void=%v %s writes after start: %d (err %v)\n", *wf.window, f.Frames, f.Void, f.VoidReason, n, werr)
	if f.Void || n != 0 || werr != nil {
		return 1
	}
	return 0
}

// setupD2D is the d2d side SETUP: level, a huge life, Catacombs 4, the level cleared of everything but her, the hero on the
// spot, a potion and an antidote on the belt. It returns the spot description for the header.
func setupD2D(ctx context.Context, c *d2dctl.Client, dc *d2dCheat, level, life int, radius float64, potions bool, probe string, crowd int, crowdMon string) (string, error) {
	step := func(n int) error { _, err := c.Step(ctx, n); return err }
	if _, err := dc.do(ctx, fmt.Sprintf("debug stat 12 %d", level), "hero level, same as the game.exe arm"); err != nil {
		return "", err
	}
	for _, v := range []string{fmt.Sprintf("debug stat 7 %d", life*256), fmt.Sprintf("debug stat 6 %d", life*256)} {
		if _, err := dc.do(ctx, v, fmt.Sprintf("life %d so the sample cannot end in a death", life)); err != nil {
			return "", err
		}
	}
	if _, err := dc.do(ctx, fmt.Sprintf("debug goto %d", catacombs4), "hero at Catacombs 4 (the game.exe arm walks there)"); err != nil {
		return "", err
	}
	if err := step(50); err != nil {
		return "", err
	}
	if _, err := dc.do(ctx, "debug kill spare andariel", "the room holds only her (the game.exe window is VOID if another monster is near)"); err != nil {
		return "", err
	}
	if err := step(25); err != nil {
		return "", err
	}
	ms, err := c.Monsters(ctx)
	if err != nil {
		return "", err
	}
	var her *d2dctl.Monster
	for i := range ms.Items {
		if strings.EqualFold(ms.Items[i].Name, "Andariel") {
			her = &ms.Items[i]
		}
	}
	if her == nil {
		return "", fmt.Errorf("Andariel not in the monster list after goto %d (%d monsters)", catacombs4, len(ms.Items))
	}
	pl, err := c.Players(ctx)
	if err != nil || len(pl.Items) == 0 {
		return "", fmt.Errorf("players: %v", err)
	}
	arr := pl.Items[0]
	spot := ""
	for _, cand := range Candidates(her.CellX, her.CellY, arr.X, arr.Y, radius) {
		if _, err := dc.do(ctx, fmt.Sprintf("debug warp %.2f %.2f", cand[0], cand[1]), "hero spot "+fmt.Sprint(radius)+" cells from her spawn on the way in"); err != nil {
			continue
		}
		if err := step(3); err != nil {
			return "", err
		}
		p2, err := c.Players(ctx)
		if err != nil || len(p2.Items) == 0 {
			continue
		}
		if math.Hypot(p2.Items[0].X-cand[0], p2.Items[0].Y-cand[1]) <= 0.75 {
			spot = fmt.Sprintf("her spawn %.1f,%.1f cells; hero %.1f,%.1f; distance %.2f cells", her.CellX, her.CellY, p2.Items[0].X, p2.Items[0].Y,
				math.Hypot(p2.Items[0].X-her.CellX, p2.Items[0].Y-her.CellY))
			break
		}
	}
	if spot == "" {
		return "", fmt.Errorf("no walkable spot %.1f cells from her", radius)
	}
	if potions {
		// The fresh hero already wears four minor healing potions (V rehearsal 2026-12-04: dump items, belt boxes 0 to 3, the
		// starting kit). The belt of both arms is made [antidote, healing, healing, healing]: the game.exe arm drinks the first
		// healing potion in town, buys one antidote into the free box 0 (the shop's own belt rule), and the d2d arm writes the same.
		for _, v := range strings.Split(probe, ";") {
			if v = strings.TrimSpace(v); v == "" {
				continue
			}
			var out string
			var err error
			if strings.HasPrefix(v, "debug ") {
				out, err = dc.do(ctx, v, "rehearsal probe of the belt setup")
			} else if r, e := c.Do(ctx, v); r != nil {
				out, err = r.Text(), e
			} else {
				err = e
			}
			fmt.Fprintf(os.Stderr, "probe> %s\n%s\nerr=%v\n", v, out, err)
		}
		if _, err := dc.do(ctx, "debug belt clear", "the starting belt is rebuilt as antidote, healing x3 (the game.exe arm reaches the same belt by drinking and buying)"); err != nil {
			return "", err
		}
		if _, err := dc.do(ctx, "debug give yps belt 0", "one antidote on belt box 0"); err != nil {
			return "", err
		}
		for i := 1; i <= 3; i++ {
			if _, err := dc.do(ctx, fmt.Sprintf("debug give hp1 belt %d", i), "a minor healing potion on belt box "+fmt.Sprint(i)); err != nil {
				return "", err
			}
		}
	}
	for left := crowd; left > 0; {
		n := min(left, 15)
		left -= n
		if _, err := dc.do(ctx, fmt.Sprintf("debug spawn %s %d near", crowdMon, n), "the game.exe arm has 16 to 29 other monsters round the hero: the same kind of crowd here"); err != nil {
			return "", err
		}
	}
	if crowd > 0 {
		if err := step(10); err != nil {
			return "", err
		}
	}
	// She wakes by herself inside her aggro radius; the hero does nothing until the scripted belt actions.
	return spot, nil
}

func crowdAllow(n int) bool { return n > 0 }
