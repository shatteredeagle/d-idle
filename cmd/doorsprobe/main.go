// Command doorsprobe starts one headless lab d2d on a throwaway character and sends it the verb lines of a script, printing
// every reply (card doorsverb, docs/probes/doors-verb-2026-12-04.md). It is a SETUP/READ probe: `debug goto`, `debug warp`
// and `debug rooms up` place the hero, the verbs under test only read; nothing here is a measured run.
//
//	doorsprobe -engine BIN -data DIR -seed N [-class 3] [-out FILE] SCRIPT
//
// A script line is a raw verb ("debug goto 33"), "sleep MS", "step N" (lockstep frames, only with -lockstep), or "# text".
// stdlib only; the engine runs at nice 19 in its own process group with a temporary HOME.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"d2lod-bot/internal/d2dctl"
)

func main() {
	engine := flag.String("engine", "", "d2d binary (lab build)")
	data := flag.String("data", "", "MPQ directory")
	seed := flag.Int("seed", 0, "act seed")
	class := flag.Int("class", 3, "--start-class")
	out := flag.String("out", "", "also write the transcript here")
	flag.Parse()
	if *engine == "" || *data == "" || *seed == 0 || flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: doorsprobe -engine BIN -data DIR -seed N [-class C] [-out FILE] SCRIPT")
		os.Exit(2)
	}
	if err := run(*engine, *data, *seed, *class, *out, flag.Arg(0)); err != nil {
		fmt.Fprintln(os.Stderr, "doorsprobe:", err)
		os.Exit(1)
	}
}

func run(engine, data string, seed, class int, outPath, script string) error {
	var w io.Writer = os.Stdout
	if outPath != "" {
		f, err := os.Create(outPath)
		if err != nil {
			return err
		}
		defer f.Close()
		w = io.MultiWriter(os.Stdout, f)
	}
	home, err := os.MkdirTemp("", "doorsprobe_")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	os.MkdirAll(home+"/.config/d2d/save", 0o755)
	sock := home + "/d.sock"
	cmd := exec.Command("nice", "-n", "19", engine, "--headless", "--seed", strconv.Itoa(seed), "--data", data, "--devctl", sock,
		"--start-name", "Dr", "--start-screen", "ingame", "--start-class", strconv.Itoa(class), "--lab-verbs")
	cmd.Env = append(os.Environ(), "HOME="+home)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() { syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM); cmd.Wait() }()
	ctx := context.Background()
	var c *d2dctl.Client
	for i := 0; i < 900; i++ {
		if _, e := os.Stat(sock); e == nil {
			if c, err = d2dctl.Dial(ctx, sock, d2dctl.Options{Timeout: 60 * time.Second}); err == nil {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	if c == nil {
		return fmt.Errorf("d2d socket did not come up: %v", err)
	}
	for i := 0; i < 600; i++ {
		if r, e := c.Do(ctx, "state"); e == nil && strings.Contains(r.Text(), "screen=ingame") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	time.Sleep(time.Second)
	f, err := os.Open(script)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "#"):
			fmt.Fprintln(w, line)
		case strings.HasPrefix(line, "sleep "):
			ms, _ := strconv.Atoi(strings.TrimPrefix(line, "sleep "))
			time.Sleep(time.Duration(ms) * time.Millisecond)
		default:
			fmt.Fprintln(w, "> "+line)
			r, e := c.Do(ctx, line)
			if r != nil {
				for _, l := range r.Lines {
					fmt.Fprintln(w, l)
				}
				fmt.Fprintln(w, "ok "+r.Rest)
			}
			if e != nil {
				fmt.Fprintln(w, "err", e)
			}
		}
	}
	return sc.Err()
}
