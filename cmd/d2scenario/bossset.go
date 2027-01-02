package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/scenario"
)

// Card bossset: the timed boss-life write of trigger.boss_life_pct. The d2d takes ONE control client, and on a field start
// the bot holds it, so the runner cannot poll `monsters` from the side (V docs: run.go runField). The bot therefore talks to a
// relay (this file) on a second socket; the relay forwards every command and reply unchanged, reads the replies of the bot's
// own `monsters` commands, and at the first one that shows the named boss within nearCells of the hero after the bot's log says the board started the boss run it sends, between two of the
// bot's commands, ONE `debug mon set <id> frac <n>` (the boss's life to boss_life_pct) and, when hero_life_pct is set, one
// `debug hit <n>` (the hero to that life percent). Both are SETUP-class writes of a generated proof: ledgered with the reason
// below, once per run, never by the bot (the bot's command journal, and so `writes after start`, does not see them).
const bossSetReason = "SETUP: trigger.boss_life_pct: a generated proof row puts the named superunique at a low life percent (and the hero at a set life percent) once the bot's fight has begun"

// bossSetPlan is what the relay does once.
type bossSetPlan struct {
	Boss        string // the superunique's name as `monsters` prints it (case-insensitive substring)
	BossLifePct int
	HeroLifePct int
}

func planOf(t scenario.Trigger) *bossSetPlan {
	if t.BossLifePct <= 0 {
		return nil
	}
	return &bossSetPlan{Boss: t.BossName, BossLifePct: t.BossLifePct, HeroLifePct: t.HeroLifePct}
}

// fracFor is the `frac` argument of `debug mon set` (V docs/forkdbg.md: the 256ths already taken off life) that leaves about
// pct percent of the life.
func fracFor(pct int) int { return min(255, max(0, (256*(100-pct)+50)/100)) }

// exchangeFn sends one line to the game and returns the payload lines and the status rest of its reply.
type exchangeFn func(line string) (lines []string, rest string, err error)

// bossSet is the one-shot decision. It is not safe for concurrent use: the relay calls it from the one goroutine that owns
// the exchange with the game.
type bossSet struct {
	plan   bossSetPlan
	ledger func(verb, reply string)
	gate   func() bool                    // nil: always open; the relay's gate is the bot log's `boss start` line
	hero   func() (x, y float64, ok bool) // nil: distance not checked; the relay reads it from the bot's `debug players` replies
	done   bool
	seen   int
	last   string
	Log    []string
}

// The write waits for two things the relay reads without sending anything: the bot's log says the board started the boss run
// (`boss start` with kind run: V live, card bossset, the fighter is staged from the outer clear on and the boss is dead within
// two wall seconds of it, so no later phase line is early enough), and the boss stands within nearCells of the hero (the
// fighter's FightRadius is 22 subtiles, about 4.4 cells, V internal/env/tuning_combat.go; a write earlier than that left the hero
// with no decision to make, and a write keyed on the boss's life alone fired in a town-return walk, before any boss run, and the
// hero died: runs 3 and 4). The hero's cell is read from the bot's own `debug players` replies.
const nearCells = 4.0

// engaged reports the boss is worth the write: named, a unique or superunique, alive. Whether the staged fight is live is the gate.
func (b *bossSet) engaged(m d2dctl.Monster) bool {
	if (m.Boss != "unique" && m.Boss != "superunique") || m.Dead() || !strings.Contains(strings.ToLower(m.Name), strings.ToLower(b.plan.Boss)) {
		return false
	}
	if m.HP.Max <= 0 {
		return false
	}
	if b.hero == nil {
		return true
	}
	x, y, ok := b.hero()
	return ok && math.Hypot(m.CellX-x, m.CellY-y) <= nearCells
}

// after is called with the payload lines of one `monsters` reply the bot received. It sends the writes through do when the
// trigger holds and reports whether it fired. A failed write is logged and the trigger stays spent (one attempt per run).
func (b *bossSet) after(monsters []string, do exchangeFn) bool {
	if b.done || (b.gate != nil && !b.gate()) {
		return false
	}
	for _, l := range monsters {
		m, err := d2dctl.ParseMonster(l)
		if strings.Contains(strings.ToLower(l), strings.ToLower(b.plan.Boss)) && b.seen < 6 && l != b.last {
			b.seen++ // what the bot's read shows of the boss, so a trigger that never holds can be told from a parse that failed
			b.last = l
			hx, hy := -1.0, -1.0
			if b.hero != nil {
				hx, hy, _ = b.hero()
			}
			b.Log = append(b.Log, fmt.Sprintf("seen (%v, engaged %v, hero %.1f,%.1f): %s", err, err == nil && b.engaged(m), hx, hy, l))
		}
		if err != nil || !b.engaged(m) {
			continue
		}
		b.done = true
		line := fmt.Sprintf("debug mon set %d frac %d", m.Unit, fracFor(b.plan.BossLifePct))
		b.send(line, do)
		if b.plan.HeroLifePct > 0 {
			b.hitHero(do)
		}
		return true
	}
	return false
}

func (b *bossSet) send(line string, do exchangeFn) (string, bool) {
	lines, rest, err := do(line)
	reply := strings.Join(append(lines, rest), " | ")
	if err != nil {
		reply = "error: " + err.Error()
	}
	b.ledger(line, reply)
	b.Log = append(b.Log, line+" -> "+reply)
	return reply, err == nil && !strings.HasPrefix(rest, "err")
}

// hitHero reads the hero's life (a read, not a write) and hits it down to HeroLifePct with the game's own hurt path.
func (b *bossSet) hitHero(do exchangeFn) {
	lines, rest, err := do("state")
	if err != nil {
		b.Log = append(b.Log, "state: "+err.Error())
		return
	}
	cur, ok := d2dctl.ParseKV(strings.Join(append(lines, rest), " ")).Pair("life")
	if !ok || cur.Max <= 0 {
		b.Log = append(b.Log, "state: life not read")
		return
	}
	dmg := cur.Cur - cur.Max*b.plan.HeroLifePct/100
	if dmg <= 0 || dmg >= cur.Cur {
		b.Log = append(b.Log, fmt.Sprintf("hero life %d/%d already at or under %d percent: no hit", cur.Cur, cur.Max, b.plan.HeroLifePct))
		return
	}
	b.send(fmt.Sprintf("debug hit %d", dmg), do)
}

// bossRelay is the socket relay between the bot and the d2d (one bot connection at a time, like the game's own control client).
type bossRelay struct {
	Listen, Upstream string
	set              *bossSet
	ln               net.Listener
	mu               sync.Mutex
	wg               sync.WaitGroup
	done             chan struct{}
	hx, hy           float64 // the hero's cell from the last `debug players` reply the bot received
	hok              bool
}

func (r *bossRelay) heroCell() (float64, float64, bool) { return r.hx, r.hy, r.hok }

// startBossRelay listens on listen and relays to upstream; the returned relay's Stop ends it and returns the write log.
func startBossRelay(plan bossSetPlan, upstream, listen, ledger, botLog string) (*bossRelay, error) {
	_ = os.Remove(listen)
	ln, err := net.Listen("unix", listen)
	if err != nil {
		return nil, err
	}
	r := &bossRelay{Listen: listen, Upstream: upstream, ln: ln, done: make(chan struct{})}
	r.set = &bossSet{plan: plan, gate: (&logWatch{path: botLog}).started, hero: r.heroCell, ledger: func(verb, reply string) { appendLedger(ledger, verb, reply) }}
	r.wg.Add(1)
	go r.accept()
	return r, nil
}

func appendLedger(path, verb, reply string) {
	lf, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer lf.Close()
	_ = json.NewEncoder(lf).Encode(ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: verb, Reason: bossSetReason, Reply: reply})
}

// Stop ends the relay and returns what it did (empty: the trigger never held).
func (r *bossRelay) Stop() []string {
	select {
	case <-r.done:
	default:
		close(r.done)
		_ = r.ln.Close()
	}
	r.wg.Wait()
	_ = os.Remove(r.Listen)
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.set.Log...)
}

func (r *bossRelay) accept() {
	defer r.wg.Done()
	for {
		c, err := r.ln.Accept()
		if err != nil {
			return
		}
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			r.serve(c)
		}()
	}
}

func (r *bossRelay) serve(client net.Conn) {
	defer client.Close()
	up, err := net.Dial("unix", r.Upstream)
	if err != nil {
		fmt.Fprintf(client, "err relay: upstream: %v\n", err)
		return
	}
	defer up.Close()
	urd := bufio.NewReaderSize(up, 1<<20)
	do := func(line string) ([]string, string, error) {
		reply, err := relayExchange(up, urd, line)
		if err != nil {
			return nil, "", err
		}
		lines, rest := splitReply(reply)
		return lines, rest, nil
	}
	go func() { // a stop ends a blocked read
		<-r.done
		_ = client.Close()
		_ = up.Close()
	}()
	crd := bufio.NewReaderSize(client, 1<<20)
	for {
		line, err := crd.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		r.mu.Lock()
		reply, err := relayExchange(up, urd, line)
		if err != nil {
			r.mu.Unlock()
			return
		}
		_, werr := client.Write([]byte(reply))
		if werr == nil {
			switch {
			case line == "debug players":
				lines, _ := splitReply(reply)
				for _, l := range lines {
					if p, err := d2dctl.ParsePlayer(l); err == nil {
						r.hx, r.hy, r.hok = p.X, p.Y, true
						break
					}
				}
			case firstWord(line) == "monsters":
				lines, _ := splitReply(reply)
				r.set.after(lines, do)
			}
		}
		r.mu.Unlock()
		if werr != nil {
			return
		}
	}
}

func firstWord(line string) string {
	f := strings.Fields(line)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// splitReply splits a raw reply into payload lines and the text after "ok" on the status line.
func splitReply(reply string) (lines []string, rest string) {
	all := strings.Split(strings.TrimRight(reply, "\r\n"), "\n")
	for i, l := range all {
		l = strings.TrimRight(l, "\r")
		if i == len(all)-1 {
			return lines, strings.TrimSpace(strings.TrimPrefix(l, "ok"))
		}
		lines = append(lines, l)
	}
	return lines, ""
}

// relayExchange sends one command and reads the reply up to and including its status line (as faultproxy does).
func relayExchange(up net.Conn, urd *bufio.Reader, line string) (string, error) {
	if _, err := up.Write([]byte(line + "\n")); err != nil {
		return "", err
	}
	var sb strings.Builder
	for {
		l, err := urd.ReadString('\n')
		if err != nil {
			return "", err
		}
		sb.WriteString(l)
		t := strings.TrimRight(l, "\r\n")
		if t == "ok" || t == "err" || strings.HasPrefix(t, "ok ") || strings.HasPrefix(t, "err ") {
			return sb.String(), nil
		}
	}
}

// logWatch reads the bot's log file as it grows and remembers that the board started the boss run.
type logWatch struct {
	path string
	off  int64
	seen bool
}

func (w *logWatch) started() bool {
	if w.seen {
		return true
	}
	f, err := os.Open(w.path)
	if err != nil {
		return false
	}
	defer f.Close()
	if _, err := f.Seek(w.off, 0); err != nil {
		return false
	}
	b, _ := io.ReadAll(f)
	if i := bytes.LastIndexByte(b, '\n'); i >= 0 { // whole lines only
		w.off += int64(i + 1)
		for _, l := range bytes.Split(b[:i], []byte("\n")) {
			if bytes.Contains(l, []byte(`"msg":"boss start"`)) && bytes.Contains(l, []byte(`"kind":"run"`)) {
				w.seen = true
			}
		}
	}
	return w.seen
}
