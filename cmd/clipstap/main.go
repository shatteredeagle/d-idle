// clipstap: a passive tap in front of a lab d2d that takes screenshots at a fixed virtual stride while a bot (or a
// Proving Ground row) runs through it (card clips, docs/research/andariel-fight-anatomy-2026-12-04.md). Lines are
// forwarded unchanged; between two client commands the tap issues READ verbs only (screenshot, state, monsters), so
// the run is the run it would have been. One client at a time; a "quit" is a d2d restart (the tap redials).
//
//	clipstap -listen TAP.sock -upstream D2D.sock -out DIR [-coarse 50] [-fine 5] [-watch andariel]
//
// Frames: DIR/fNNNNNN.png plus DIR/frames.jsonl, one line per frame {f,tick,fine,state,mon}. The stride is COARSE ticks
// until a monster line of the `monsters` read contains -watch (case-insensitive), then FINE ticks until it is gone.
// A tick is 40 virtual ms (docs/d2d-fork.md).
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/d2dreplay"
)

type tap struct {
	upstream, out, watch string
	coarse, fine         int
	mu                   sync.Mutex
	up                   *d2dreplay.Conn
	tick, next, frames   int
	fineMode             bool
	jl                   *os.File
	monEvery             int
	nextMon              int
	tail                 int // fine frames still to take after the hero or the watched monster reached zero life (-1: not yet)
	done                 bool
}

func (t *tap) conn() (*d2dreplay.Conn, error) {
	if t.up != nil {
		return t.up, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c, err := d2dreplay.DialWait(ctx, t.upstream, 120*time.Second)
	if err != nil {
		return nil, err
	}
	t.up = c
	return c, nil
}

func (t *tap) exec(line string) ([]string, string) {
	up, err := t.conn()
	if err != nil {
		return nil, "err clipstap: upstream d2d not reachable"
	}
	lines, status, err := up.Do(line)
	if err != nil {
		up.Close()
		t.up = nil
		return nil, "err clipstap: upstream d2d not reachable"
	}
	if n, ok := d2dreplay.StepCount(line); ok && !d2dreplay.IsErr(status) {
		t.tick += n
		t.sample(up)
	}
	return lines, status
}

// sample takes the frames due at the current tick; read verbs only.
func (t *tap) sample(up *d2dreplay.Conn) {
	if t.watch != "" && !t.done && t.tick >= t.nextMon {
		t.nextMon = t.tick + t.monEvery
		ml, st, err := up.Do("monsters")
		if err == nil && !d2dreplay.IsErr(st) {
			on := false
			for _, l := range ml {
				if strings.Contains(strings.ToLower(l), t.watch) {
					on = true
					break
				}
			}
			if on != t.fineMode {
				t.fineMode = on
				log.Printf("clipstap: tick %d fine=%v", t.tick, on)
			}
		}
	}
	stride := t.coarse
	if t.fineMode && !t.done {
		stride = t.fine
	}
	if t.tick < t.next {
		return
	}
	t.next = t.tick + stride
	t.frames++
	p := filepath.Join(t.out, fmt.Sprintf("f%06d.png", t.frames))
	if _, st, err := up.Do("screenshot " + p); err != nil || d2dreplay.IsErr(st) {
		log.Printf("clipstap: screenshot: %v %s", err, st)
		return
	}
	sl, _, _ := up.Do("state")
	var keep []string
	if t.fineMode {
		ml, _, _ := up.Do("monsters")
		for _, l := range ml {
			if strings.Contains(strings.ToLower(l), t.watch) {
				keep = append(keep, l)
			}
		}
	}
	if t.fineMode && !t.done && endSeen(sl, keep) {
		if t.tail < 0 {
			t.tail = 40
		}
	}
	if t.tail > 0 {
		t.tail--
		if t.tail == 0 {
			t.done, t.fineMode = true, false
			log.Printf("clipstap: tick %d fight end, back to the coarse stride for good", t.tick)
		}
	}
	b, _ := json.Marshal(map[string]any{"f": t.frames, "tick": t.tick, "fine": t.fineMode, "state": sl, "mon": keep})
	t.jl.Write(append(b, '\n'))
}

// endSeen: the hero's life is 0 in the state line, or the watched monster's life field reads 0/N.
func endSeen(state, mon []string) bool {
	for _, l := range state {
		if strings.Contains(l, " life=0/") {
			return true
		}
	}
	for _, l := range mon {
		f := strings.Split(l, "\t")
		if len(f) > 5 && strings.HasPrefix(f[5], "0/") {
			return true
		}
	}
	return false
}

func (t *tap) serve(c net.Conn) {
	defer c.Close()
	rd := bufio.NewReaderSize(c, 1<<16)
	for {
		l, err := rd.ReadString('\n')
		if err != nil {
			return
		}
		line := strings.TrimRight(l, "\r\n")
		t.mu.Lock()
		lines, status := t.exec(line)
		t.mu.Unlock()
		var b strings.Builder
		for _, x := range lines {
			b.WriteString(x + "\n")
		}
		b.WriteString(status + "\n")
		if _, err := io.WriteString(c, b.String()); err != nil {
			return
		}
		if strings.TrimSpace(line) == "quit" && !d2dreplay.IsErr(status) {
			t.mu.Lock()
			if t.up != nil {
				t.up.Close()
				t.up = nil
			}
			t.mu.Unlock()
		}
	}
}

func main() {
	listen := flag.String("listen", "", "socket the bot dials (--d2d-dial)")
	up := flag.String("upstream", "", "d2d control socket")
	out := flag.String("out", "", "frame directory")
	coarse := flag.Int("coarse", 50, "ticks between frames before the watched monster is seen")
	fine := flag.Int("fine", 5, "ticks between frames while it is on the level")
	watch := flag.String("watch", "andariel", "monster name fragment that switches to the fine stride")
	flag.Parse()
	if *listen == "" || *up == "" || *out == "" || *listen == *up {
		log.Fatal("clipstap: -listen, -upstream and -out are required")
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	jl, err := os.OpenFile(filepath.Join(*out, "frames.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer jl.Close()
	t := &tap{upstream: *up, out: *out, watch: strings.ToLower(*watch), coarse: *coarse, fine: *fine, jl: jl, monEvery: 25, tail: -1}
	os.Remove(*listen)
	ln, err := net.Listen("unix", *listen)
	if err != nil {
		log.Fatal(err)
	}
	os.Chmod(*listen, 0o600)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() { <-ctx.Done(); ln.Close() }()
	var busy sync.Mutex
	for {
		c, err := ln.Accept()
		if err != nil {
			break
		}
		if !busy.TryLock() {
			io.WriteString(c, "err busy\n")
			c.Close()
			continue
		}
		go func() { defer busy.Unlock(); t.serve(c) }()
	}
	os.Remove(*listen)
	log.Printf("clipstap: %d frames, %d ticks", t.frames, t.tick)
}
