package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/mem"
)

func main() { os.Exit(run(os.Args[1:])) }

func usage() int {
	fmt.Fprintln(os.Stderr, "usage: fiddyn game|findframe|arrive|d2d [flags]   (see the package comment of cmd/fiddyn/sample.go)")
	return 2
}

func run(args []string) int {
	if len(args) == 0 {
		return usage()
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	switch args[0] {
	case "game":
		return runGame(ctx, args[1:])
	case "findframe":
		return runFindFrame(ctx, args[1:])
	case "d2d":
		return runD2D(ctx, args[1:])
	case "arrive":
		return runArrive(ctx, args[1:])
	}
	return usage()
}

// common window flags.
type winFlags struct {
	out, window, char, setup, spot, acts, binary *string
	frames                                       *int
	allowNear                                    *bool
}

func addWin(fs *flag.FlagSet) winFlags {
	return winFlags{
		out:       fs.String("out", "", "output JSONL file (default stdout)"),
		window:    fs.String("window", "w0", "window id"),
		char:      fs.String("char", "", "character name (header only)"),
		setup:     fs.String("setup", "", "header text: the declared setup writes and the run id"),
		spot:      fs.String("spot", "", "header text: hero spot"),
		acts:      fs.String("act", "900:2,1800:1", "scripted hero actions FRAME:BELTSLOT,..."),
		binary:    fs.String("binary", "", "header text: engine binary name or sha"),
		frames:    fs.Int("frames", 3000, "frames per window"),
		allowNear: fs.Bool("allow-near", false, "other monsters near the hero do not void the window (see Cfg.AllowNear)"),
	}
}

func openOut(path string) (*Writer, func(), error) {
	if path == "" {
		w := NewWriter(os.Stdout)
		return w, func() { w.Close() }, nil
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}
	w := NewWriter(f)
	return w, func() { w.Close(); f.Close() }, nil
}

func runGame(ctx context.Context, args []string) int {
	fs := flag.NewFlagSet("fiddyn game", flag.ContinueOnError)
	wf := addWin(fs)
	poll := fs.Duration("poll", 20*time.Millisecond, "wall time between reads (the brief says 40 ms; 20 ms catches every frame of a 25 fps game)")
	frameAddr := fs.String("frame-addr", "", "absolute address of the DWORD frame counter (from findframe); empty: no counter, the window is VOID")
	minFPS := fs.Float64("min-fps", 24, "mean frames per wall second below which the window is VOID")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	acts, err := ParseActs(*wf.acts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn:", err)
		return 2
	}
	src, err := mem.OpenGame() // honours D2BOT_INSTANCE
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn: open game:", err)
		return 3
	}
	defer src.Close()
	return playWindow(ctx, src, wf, *poll, *frameAddr, *minFPS, acts)
}

// playWindow records one game.exe window of the hero where it stands.
func playWindow(ctx context.Context, src *mem.Proc, wf winFlags, poll time.Duration, frameAddr string, minFPS float64, acts []Scheduled) int {
	gs := &GameSampler{R: d2.New(src), Poll: poll}
	fsrc := "none"
	if frameAddr != "" {
		a, err := strconv.ParseUint(strings.TrimPrefix(frameAddr, "0x"), 16, 32)
		if err != nil {
			fmt.Fprintln(os.Stderr, "fiddyn: bad -frame-addr")
			return 2
		}
		gs.Frame = FrameAt(src, uint32(a))
		fsrc = "dword@0x" + strconv.FormatUint(a, 16)
	}
	w, closeOut, err := openOut(*wf.out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn:", err)
		return 3
	}
	defer closeOut()
	w.Put(Header{K: "h", Engine: "game", Window: *wf.window, Frames: *wf.frames, Char: *wf.char, Started: time.Now().UTC().Format(time.RFC3339),
		Binary: *wf.binary, Setup: *wf.setup, Spot: *wf.spot, Frame: fsrc, Acts: *wf.acts})
	var act Actor
	if len(acts) > 0 {
		act = keyActor{input.NewGame(input.NewClient(""), input.Reader{Src: src})}
	}
	f := RunWindow(ctx, gs, act, Cfg{Frames: *wf.frames, MinFPS: minFPS, Acts: acts, AllowNear: *wf.allowNear}, w, nil)
	fmt.Fprintf(os.Stderr, "fiddyn game: window %s frames=%d fps=%.1f missed=%d near_max=%d void=%v %s\n", *wf.window, f.Frames, f.FPS, f.Missed, f.NearMax, f.Void, f.VoidReason)
	if f.Void {
		return 1
	}
	return 0
}

// keyActor presses the belt key (1..4) of a scripted action.
type keyActor struct{ g *input.Game }

func (k keyActor) Do(_ context.Context, what string) error {
	return k.g.Key(strings.TrimPrefix(what, "belt"))
}

func runFindFrame(ctx context.Context, args []string) int {
	fs := flag.NewFlagSet("fiddyn findframe", flag.ContinueOnError)
	gap := fs.Duration("gap", 2*time.Second, "wait between the three reads")
	top := fs.Int("top", 20, "candidates to print")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	src, err := mem.OpenGame()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn: open game:", err)
		return 3
	}
	defer src.Close()
	f, err := os.Open(fmt.Sprintf("/proc/%d/maps", src.PID))
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiddyn:", err)
		return 3
	}
	regs := ParseMaps(f)
	f.Close()
	cs := FindCounters(src, regs, *gap, nil, nil)
	fmt.Printf("regions=%d candidates=%d (a counter rises about 25 a second; the image data is 0x400000-0x9ba000)\n", len(regs), len(cs))
	for i, c := range cs {
		if i >= *top {
			break
		}
		fmt.Printf("0x%08x v0=%d v1=%d v2=%d rate=%.2f/s\n", c.Addr, c.V0, c.V1, c.V2, c.Rate)
	}
	return 0
}
