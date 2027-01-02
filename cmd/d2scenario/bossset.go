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

// Card bossset: the timed boss-life write of trigger.boss_life_pct. The d2d takes ONE control client (V: "err busy" for a
// second), and on a field start the bot holds it, so the runner cannot poll `monsters` from the side. The bot therefore talks
// to a relay (this file) on a second socket; the relay forwards every command and reply unchanged and reads the bot's own
// `monsters`, `debug players` replies and its log file. Between two of the bot's commands it sends, once each: (1) when the
// board has started the boss run and the boss is listed, ONE `debug mon set <id> maxlife <pool> life <pool x boss_life_pct> dmg 1 1`
// (the boss reads as boss_life_pct percent, with a pool large enough to survive the arena hero, bossPoolFactor); (2) when
// hero_life_pct is set, the fighter is staged and the boss stands near the hero, one `debug stat 7 <n>` (the hero's maximum life raised to that life
// percent, a rise of the maximum and not a hit). Both are SETUP-class writes of a generated proof: ledgered with the reason below, never by the bot (the bot's
// command journal, and so `writes after start`, does not see them). `debug mon set` needs an offline --no-save game (V live).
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

// bossPoolFactor multiplies the boss's maximum life in the boss write: V live (card bossset): the arena hero kills Andariel
// (1024 life) within about 0.3 wall seconds of the staged fighter coming on, so a boss set to 12 percent of her own life dies
// before one decision tick. The write therefore sets a maxlife this many times larger and a life of BossLifePct percent of it:
// the boss reads as nearly dead (LifePct 12) and lives long enough to be fought.
const bossPoolFactor = 40

// bossDmg is the boss's blow (A1, A2, S1) after the write: the hero's own fall in life is not what this row tests, and a boss that
// keeps hitting keeps the portal cast guard's observed damage high (HitWindow, 5 s), which refuses the cast on both trees.
const bossDmg = 1

// exchangeFn sends one line to the game and returns the payload lines and the status rest of its reply.
type exchangeFn func(line string) (lines []string, rest string, err error)

// bossSet is the one-shot decision. It is not safe for concurrent use: the relay calls it from the one goroutine that owns
// the exchange with the game.
type bossSet struct {
	plan     bossSetPlan
	ledger   func(verb, reply string)
	gate     func() bool                    // nil: always open; the relay's gate is the bot log's `quest board: starting chunk` or `boss start` line (the boss write)
	staged   func() bool                    // nil: always true; the relay's is a staged `combat decision` line in the bot log (the hero write)
	hero     func() (x, y float64, ok bool) // nil: distance not checked; the relay reads it from the bot's `debug players` replies
	bossDone bool
	heroDone bool
	seen     int
	last     string
	Log      []string
}

// The boss write waits for the bot's log to say the board started the boss run (`quest board: starting chunk` on the old tree, `boss start` kind run on main); a write keyed on the
// boss's life alone fired in a town-return walk, before any boss run, and the hero died (V live, runs 3 and 4). The hero write
// waits for the fighter to be staged (a `combat decision` line with staged=true: the boss-finish rule exists only in a staged
// run, Fighter.Staged) and for the boss to stand within nearCells of the hero (the fighter's FightRadius is 22 subtiles, about
// 4.4 cells, V internal/env/tuning_combat.go; a hit with nothing in reach left the hero no decision to make). The hero's cell is
// read from the bot's own `debug players` replies. Both waits read the bot's traffic and send nothing.
const nearCells = 4.0

// isBoss reports the line is the named boss, a unique or superunique, alive.
func (b *bossSet) isBoss(m d2dctl.Monster) bool {
	return (m.Boss == "unique" || m.Boss == "superunique") && !m.Dead() && m.HP.Max > 0 &&
		strings.Contains(strings.ToLower(m.Name), strings.ToLower(b.plan.Boss))
}

func (b *bossSet) near(m d2dctl.Monster) bool {
	if b.hero == nil {
		return true
	}
	x, y, ok := b.hero()
	return ok && math.Hypot(m.CellX-x, m.CellY-y) <= nearCells
}

// after is called with the payload lines of one `monsters` reply the bot received. It sends the next write through do when its
// wait is over and reports whether it wrote. A failed write is logged and not repeated (one attempt per run).
func (b *bossSet) after(monsters []string, do exchangeFn) bool {
	if b.heroDone || (b.gate != nil && !b.gate()) {
		return false
	}
	for _, l := range monsters {
		m, err := d2dctl.ParseMonster(l)
		if err != nil || !b.isBoss(m) {
			continue
		}
		if b.seen < 4 && l != b.last {
			b.seen++ // what the bot's read shows of the boss, so a trigger that never holds can be told from a parse that failed
			b.last = l
			hx, hy := -1.0, -1.0
			if b.hero != nil {
				hx, hy, _ = b.hero()
			}
			b.Log = append(b.Log, fmt.Sprintf("seen (hero %.1f,%.1f): %s", hx, hy, l))
		}
		if !b.bossDone {
			b.bossDone = true
			pool := m.HP.Max * bossPoolFactor
			b.send(fmt.Sprintf("debug mon set %d maxlife %d life %d dmg %d %d", m.Unit, pool, pool*b.plan.BossLifePct/100, bossDmg, bossDmg), do)
			b.heroDone = b.plan.HeroLifePct <= 0
			return true
		}
		if (b.staged == nil || b.staged()) && b.near(m) {
			b.heroDone = true
			b.setHeroLife(do)
			return true
		}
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

// setHeroLife reads the hero's life (a read, not a write) and raises its MAXIMUM life until the current life is HeroLifePct percent
// of it (`debug stat 7`, 24.8 fixed point, docs/cheats.md). Not a hit: the fighter's hit trail (resource.HitTrail) counts every
// fall of current life over 5 s as damage taken and the portal cast guard then refuses the cast on both trees (V live, runs 8 to
// 11: `combat early portal skipped gate=cast-blocked` after a `debug hit`), which is what hid the boss-finish rule.
func (b *bossSet) setHeroLife(do exchangeFn) {
	lines, rest, err := do("state")
	if err != nil {
		b.Log = append(b.Log, "state: "+err.Error())
		return
	}
	cur, ok := d2dctl.ParseKV(strings.Join(append(lines, rest), " ")).Pair("life")
	if !ok || cur.Max <= 0 || cur.Cur <= 0 {
		b.Log = append(b.Log, "state: life not read")
		return
	}
	max := cur.Cur * 100 / b.plan.HeroLifePct
	if max <= cur.Max {
		b.Log = append(b.Log, fmt.Sprintf("hero life %d/%d already at or under %d percent: no write", cur.Cur, cur.Max, b.plan.HeroLifePct))
		return
	}
	b.send(fmt.Sprintf("debug stat 7 %d", max*256), do)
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
	w := &logWatch{path: botLog}
	r.set = &bossSet{plan: plan, gate: w.started, staged: w.stagedSeen, hero: r.heroCell, ledger: func(verb, reply string) { appendLedger(ledger, verb, reply) }}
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

// logWatch reads the bot's log file as it grows and remembers what the boss write and the hero write wait for.
type logWatch struct {
	path            string
	off             int64
	start, stagedOn bool
}

func (w *logWatch) started() bool {
	w.scan()
	return w.start
}

func (w *logWatch) stagedSeen() bool {
	w.scan()
	return w.stagedOn
}

func (w *logWatch) scan() {
	if w.start && w.stagedOn {
		return
	}
	f, err := os.Open(w.path)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err := f.Seek(w.off, 0); err != nil {
		return
	}
	b, _ := io.ReadAll(f)
	i := bytes.LastIndexByte(b, '\n') // whole lines only
	if i < 0 {
		return
	}
	w.off += int64(i + 1)
	for _, l := range bytes.Split(b[:i], []byte("\n")) {
		switch {
		case bytes.Contains(l, []byte(`"msg":"quest board: starting chunk`)), // V live: the tree before stagedfix logs this line only
			bytes.Contains(l, []byte(`"msg":"boss start"`)) && bytes.Contains(l, []byte(`"kind":"run"`)): // V live: main logs this record instead
			w.start = true
		case w.start && bytes.Contains(l, []byte(`"msg":"combat decision"`)) && bytes.Contains(l, []byte(`"staged":true`)):
			w.stagedOn = true
		}
	}
}
