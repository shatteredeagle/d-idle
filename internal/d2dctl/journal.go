package d2dctl

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

// chainOn (D2DCTL_JOURNAL_CHAIN=1) makes site name up to chainDepth callers outside d2dctl, innermost first, joined by
// "<": a goroutine-ordering hunt (card itematpin) needs who called the reader, not only the top frame. Off by default:
// the journals of a 400k-record run grow by a few times. The site is not part of the comparison either way.
var chainOn = os.Getenv("D2DCTL_JOURNAL_CHAIN") == "1"

const chainDepth = 6

// siteCache maps a program counter to the labels of its (possibly inlined) frames outside d2dctl, innermost first.
// Symbolising a pc is the expensive part of site; a pc always names the same frames, so it is done once.
var (
	siteMu    sync.RWMutex
	siteCache = map[uintptr][]string{}
	siteMiss  int // symbolisations done, for the test
)

func pcLabels(pc uintptr) []string {
	siteMu.RLock()
	l, ok := siteCache[pc]
	siteMu.RUnlock()
	if ok {
		return l
	}
	frames := runtime.CallersFrames([]uintptr{pc})
	for {
		f, more := frames.Next()
		if !strings.Contains(f.Function, "/d2dctl.") && f.Function != "" {
			fn := f.Function
			if i := strings.LastIndex(fn, "/"); i >= 0 {
				fn = fn[i+1:]
			}
			l = append(l, fmt.Sprintf("%s:%d", fn, f.Line))
		}
		if !more {
			break
		}
	}
	siteMu.Lock()
	siteCache[pc] = l
	siteMiss++
	siteMu.Unlock()
	return l
}

// site names the first caller outside d2dctl, as "pkg.Func:line" (with the chain, see chainOn). It walks a short
// stack first and only the full one when that held no frame outside d2dctl.
func site() string {
	var pcs [32]uintptr
	for _, size := range [...]int{8, len(pcs)} {
		n := runtime.Callers(3, pcs[:size])
		var chain []string
	walk:
		for _, pc := range pcs[:n] {
			for _, s := range pcLabels(pc) {
				if !chainOn {
					return s
				}
				if chain = append(chain, s); len(chain) == chainDepth {
					break walk
				}
			}
		}
		if len(chain) > 0 && (len(chain) == chainDepth || n < size) {
			return strings.Join(chain, "<")
		}
		if n < size {
			break
		}
	}
	return "?"
}

// Journal records every command the client sends, in order, with the lockstep tick it was sent at and a hash of the
// reply, plus a hash of the game state every Every ticks. Two journals of two same-seed runs are compared by
// cmd/d2ddet: the first line that differs is the first observable divergence (docs/d2d-determinism.md).
//
// Line format (tab separated, one record per line, "# ..." comments):
//
//	>	<tick>	<command line>	<reply>	<site>
//	C	<tick>	<state hash>
//
// <site> is the first caller outside this package (function name and line), so the comparer can say which code path
// sent a command the other run did not. It is not part of the comparison.
//
// <reply> is the first 12 hex digits of sha256 over the reply payload and rest, "err:<message>" for an err reply,
// "tick=<n>" for step and clock (their frame counter depends on the start-up frames, so the raw text is not hashed).
// Verbs in Skip (ping, info, clock, screenshot) are not recorded: the health monitor sends them on a wall timer, they
// read nothing the world depends on, and their position in the stream is noise.
//
// A checkpoint is the sha256 of the replies to CheckpointVerbs, taken right after the step that crossed a multiple of
// Every ticks; it is sent on the same connection (the caller holds the client's lock) and therefore appears in BOTH
// runs at the same tick, so the extra verbs do not themselves make the runs differ.
type Journal struct {
	Every int             // ticks between checkpoints (0: no checkpoints)
	Skip  map[string]bool // verbs (first word) not recorded
	Lean  bool            // lean mode: successful pure-read exchanges (LeanRead) are not recorded either

	// Raw, when non-nil, gets the full text of every reply to the verbs in RawVerbs (first word), one block per
	// exchange: "@ tick line" then the payload lines. For finding WHICH field of a reply differs between two runs
	// (D2DCTL_JOURNAL_RAW=state,...; side file <journal>.raw, not part of any comparison).
	Raw      io.Writer
	RawVerbs map[string]bool

	mu      sync.Mutex
	w       *bufio.Writer
	f       *os.File
	tick    int
	n       int
	werr    error // first write or flush error of the journal file; CloseJournal returns it
	nomatch int   // step replies without a parsable tick
}

// emit writes one record and keeps the first write error: a full disk gives a short journal that a comparer would call
// identical, so the failure is logged loudly once, and returned by CloseJournal. The caller holds j.mu.
func (j *Journal) emit(format string, a ...any) {
	_, err := fmt.Fprintf(j.w, format, a...)
	j.fail(err)
}

func (j *Journal) flush() { j.fail(j.w.Flush()) }

func (j *Journal) fail(err error) {
	if err == nil || j.werr != nil {
		return
	}
	j.werr = err
	log.Printf("d2dctl journal: WRITE FAILED at tick %d, the journal is incomplete and must not be compared: %v", j.tick, err)
}

// mark writes a "# ..." comment record and logs the same text; the comparer skips comments, the log and the file
// both say that a record is missing. The caller holds j.mu.
func (j *Journal) mark(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	log.Printf("d2dctl journal: %s", msg)
	j.emit("# %s\n", msg)
}

// CheckpointVerbs are the reads whose replies make up a state hash. "dump" without the time section: game_ms and
// wall-time fields would differ by construction. "hash" is the engine's own state hash (the lab d2d's verb, V
// docs/probes/sr-p5-t6-rerun.md): a checkpoint then shows whether the engine or the bot diverged first. Order matters
// (it is the hash input).
var CheckpointVerbs = []string{"dump player,stats,items,quests,ui,merc", "monsters", "ground", "hash"}

// CapReadHash is the capability a lab d2d lists in `caps` when it has the engine state hash verb. UNVERIFIED: the name
// follows the read.* family of combat_reads.go; no fork build was asked for its caps line (card dxhashfirsta).
const CapReadHash = "read.hash"

// optionalVerb are checkpoint verbs only the lab d2d has; an error reply leaves them out instead of failing the checkpoint.
var optionalVerb = map[string]bool{"hash": true}

// DefaultSkip are the verbs the journal leaves out.
var DefaultSkip = map[string]bool{"ping": true, "info": true, "clock": true, "screenshot": true}

// LeanRequested reports whether D2DCTL_JOURNAL_MODE=lean asks for the lean journal. D2DCTL_JOURNAL_FULL=1 overrides it:
// a determinism run and the scenario runner's -journal flag set it, because a lean journal records fewer exchanges and
// must never be compared with a full one. Lean is opt-in; unset, the journal is byte-for-byte what it always was.
func LeanRequested() bool {
	return os.Getenv("D2DCTL_JOURNAL_MODE") == "lean" && os.Getenv("D2DCTL_JOURNAL_FULL") != "1"
}

// leanReads are the first words of verbs that only ever read, when sent bare (or, for dump, with section names).
// leanDebugReads are the `debug <sub>` reads (V cmd/d2scenario debugWrites comment: the bot sends these and none
// writes; "debug states" reads only without a further word). Anything not listed, an unknown verb included, is
// recorded: the list is the only place a verb gets skipped, and it must stay conservative.
var (
	leanReads      = map[string]bool{"state": true, "monsters": true, "npcs": true, "ground": true, "items": true, "menu": true, "caps": true, "labels": true, "hash": true}
	leanDebugReads = map[string]bool{"level": true, "levelmap": true, "levelmonsters": true, "presets": true, "objects": true,
		"objectlist": true, "warps": true, "warptriggers": true, "doors": true, "portals": true, "players": true, "missiles": true,
		"grid": true, "blocked": true, "itemat": true, "corpses": true, "states": true, "passives": true, "combatlog": true,
		"minions": true, "skillstate": true, "layout": true, "nearby": true}
)

// LeanRead reports whether the command (its fields) is on the explicit pure-read list.
func LeanRead(f []string) bool {
	switch {
	case f[0] == "dump":
		return true
	case f[0] == "debug" && len(f) >= 2:
		if f[1] == "states" {
			return len(f) == 2
		}
		return leanDebugReads[f[1]]
	}
	return len(f) == 1 && leanReads[f[0]]
}

// JournalMode reads the mode from a journal's header line: "lean" or "full".
func JournalMode(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	line, err := bufio.NewReader(f).ReadString('\n')
	if err != nil && line == "" {
		return "", fmt.Errorf("journal %s: no header line", path)
	}
	if strings.Contains(line, " mode=lean") {
		return "lean", nil
	}
	return "full", nil
}

// CheckComparable refuses two journals of different modes (a lean one lacks the read records the other has, so a
// compare would report a divergence at the first skipped read).
func CheckComparable(a, b string) error {
	ma, err := JournalMode(a)
	if err != nil {
		return err
	}
	mb, err := JournalMode(b)
	if err != nil {
		return err
	}
	if ma != mb {
		return fmt.Errorf("journal modes differ (%s is %s, %s is %s): a lean journal skips pure-read records, compare lean with lean and full with full", a, ma, b, mb)
	}
	return nil
}

// OpenJournal starts recording to path (truncated). every is the checkpoint interval in ticks.
func (c *Client) OpenJournal(path string, every int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	j := &Journal{Every: every, Skip: DefaultSkip, Lean: LeanRequested(), f: f, w: bufio.NewWriter(f)}
	hdr := fmt.Sprintf("# d2dctl journal v1 every=%d verbs=%s", every, strings.Join(CheckpointVerbs, ";"))
	if j.Lean {
		hdr += " mode=lean"
	}
	j.emit("%s\n", hdr)
	c.mu.Lock()
	c.jr = j
	c.mu.Unlock()
	return nil
}

// RawReplies makes the open journal also write the full replies of the given verbs to w (see Journal.Raw).
func (c *Client) RawReplies(w io.Writer, verbs ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.jr == nil {
		return
	}
	c.jr.Raw, c.jr.RawVerbs = w, map[string]bool{}
	for _, v := range verbs {
		c.jr.RawVerbs[v] = true
	}
}

// CloseJournal flushes and closes the journal (no-op when none is open).
func (c *Client) CloseJournal() error {
	c.mu.Lock()
	j := c.jr
	c.jr = nil
	c.mu.Unlock()
	if j == nil {
		return nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.flush()
	if err := j.f.Close(); err != nil {
		j.fail(err)
	}
	return j.werr
}

// Tick is the last lockstep tick the journal saw (0 before the first step or clock reply).
func (j *Journal) Tick() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.tick
}

// ReplyHash is the journal's digest of a reply: 12 hex digits of sha256 over the payload lines and the ok rest. The
// "frame" field of a dump's time section is left out: it counts the process's frames, including the ones before the
// bot connected and every idle frame, so it differs between two otherwise identical runs (V: the first pair).
func ReplyHash(r *Reply) string {
	h := sha256.New()
	for _, l := range r.Lines {
		l = camRe.ReplaceAllString(frameRe.ReplaceAllString(l, ""), "cam=")
		if isState(l) {
			l = musicOldRe.ReplaceAllString(sfxRe.ReplaceAllString(clockRe.ReplaceAllString(l, ""), "sfx="), "music_old=")
		}
		h.Write([]byte(l))
		h.Write([]byte{'\n'})
	}
	h.Write([]byte(r.Rest))
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// frameRe and camRe: the process frame counter of dump's time section and the camera position of "state" (it follows the
// player with a smoothing that runs in wall time: V p4, "state" differed at tick 8 while dump, monsters and ground were
// equal; nothing in d2dsrc reads cam=). Both are masked so a divergence is a game-state difference, not a render one.
var (
	frameRe = regexp.MustCompile(`"frame":[0-9]+,?`)
	camRe   = regexp.MustCompile(`cam=[-0-9.,]+`)
	// clockRe: the " clock=<n>" token newer d2d binaries add to the "state" reply (upstream PR 1019, the game clock).
	// Masked so replies recorded with an older binary hash the same; a reply without the token is unchanged.
	clockRe = regexp.MustCompile(` clock=[-0-9.]+`)
	// sfxRe: the "sfx=" token of the "state" reply, the sound-effect queue (id:pan:vol/vol,...). Audio runs on real time
	// in d2d (docs/d2d-fork.md), so the queue differs between same-seed runs; it is the ONLY token of "state" that
	// differed in two raw files of a same-seed pair beyond cam= and clock= (V, docs/probes/sr-state-tokens.md), and
	// nothing in the bot reads it (V, grep). Masked on screen= lines only.
	sfxRe = regexp.MustCompile(`sfx=[^ ]*`)
	// musicOldRe: "music_old=", the previous music track while a cross-fade runs (4673 in one run, 0 in its same-seed
	// twin at the same tick, V docs/probes/sr-state-tokens.md); same audio-on-real-time cause as sfx=, not read by the bot.
	musicOldRe = regexp.MustCompile(`music_old=[^ ]*`)
)

// isState reports whether a reply line is a "state" line (it starts with its first key, screen=).
func isState(l string) bool { return strings.HasPrefix(l, "screen=") }

// sockPath matches a socket path or abstract name in an error text (write unix @->/tmp/x/d2d-st-A.sock: broken pipe).
var sockPath = regexp.MustCompile(`\S*\.sock\b`)

type unjournaledKey struct{}

// Unjournaled marks ctx so that Do leaves its exchanges out of the journal. For polls on a wall timer while nothing
// steps (the wait for d2d to restart at a game boundary): their count depends on how long the restart takes, not on
// ticks, so journaling them makes two same-seed runs differ by construction. They change no game state.
func Unjournaled(ctx context.Context) context.Context {
	return context.WithValue(ctx, unjournaledKey{}, true)
}

func unjournaled(ctx context.Context) bool { v, _ := ctx.Value(unjournaledKey{}).(bool); return v }

// failText is the journal text of a failed exchange: the error with tabs flattened and the per-run socket path masked,
// so two runs of one scenario on different sockets journal the same text and a real difference (the class, e.g.
// "broken pipe" against "connection refused") still shows.
func failText(err error) string {
	return sockPath.ReplaceAllString(strings.ReplaceAll(err.Error(), "\t", " "), "<sock>")
}

// clockVerb reports whether the reply carries the lockstep counters (step, clock), whose frame field is not hashed.
func clockVerb(line string) bool {
	f := strings.Fields(line)
	return len(f) > 0 && (f[0] == "step" || f[0] == "clock")
}

// note records one exchange; returns true when a checkpoint is due (the caller then sends the checkpoint verbs on
// the connection it holds and passes the replies to checkpoint).
func (j *Journal) note(line string, rep *Reply, err error) (checkpoint bool) {
	f := strings.Fields(line)
	if len(f) == 0 {
		return false
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if clockVerb(line) && rep != nil && err == nil {
		prev := j.tick
		if t, ok := parseClock(rep).KV.Int("tick"); ok {
			j.tick = t
		} else {
			j.mark("tick unparsed in the reply to %q, the journal keeps tick %d", line, j.tick)
		}
		if j.Every > 0 && f[0] == "step" && j.tick/j.Every != prev/j.Every {
			checkpoint = true
		}
	}
	if j.Skip[f[0]] {
		return checkpoint
	}
	if j.Lean && err == nil && LeanRead(f) {
		return checkpoint
	}
	var r string
	switch {
	case err != nil:
		var ce *CmdError
		if errors.As(err, &ce) {
			r = "err:" + ce.Msg
		} else {
			r = "fail:" + failText(err)
		}
	case clockVerb(line):
		r = fmt.Sprintf("tick=%d", j.tick)
	default:
		r = ReplyHash(rep)
	}
	if j.Raw != nil && j.RawVerbs[f[0]] && rep != nil {
		fmt.Fprintf(j.Raw, "@ %d %s\n%s\n%s\n", j.tick, line, strings.Join(rep.Lines, "\n"), rep.Rest)
	}
	j.n++
	j.emit(">\t%d\t%s\t%s\t%s\n", j.tick, line, r, site())
	if j.n%64 == 0 {
		j.flush()
	}
	return checkpoint
}

// checkpoint writes the state hash of the replies to CheckpointVerbs.
func (j *Journal) checkpoint(reps []*Reply, err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err != nil {
		log.Printf("d2dctl journal: checkpoint at tick %d failed: %v", j.tick, err)
		j.emit("C\t%d\tfail:%s\n", j.tick, failText(err))
		j.flush()
		return
	}
	h := sha256.New()
	for _, r := range reps {
		for _, l := range r.Lines {
			h.Write([]byte(l))
			h.Write([]byte{'\n'})
		}
		h.Write([]byte(r.Rest))
		h.Write([]byte{0})
	}
	j.emit("C\t%d\t%s\n", j.tick, hex.EncodeToString(h.Sum(nil))[:16])
	j.flush()
}

// skipped records a checkpoint that could not be taken at all, so the journal shows the hole as a record the other run
// does not have.
func (j *Journal) skipped(why string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	log.Printf("d2dctl journal: checkpoint at tick %d SKIPPED: %s", j.tick, why)
	j.emit("C\t%d\tskipped:%s\n", j.tick, strings.ReplaceAll(why, "\t", " "))
	j.flush()
}

// hashAbsent notes that the engine hash was not part of this checkpoint (the connection answered err to "hash").
func (j *Journal) hashAbsent(err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.mark("hash absent at tick %d: %v", j.tick, err)
}

// journal is the hook called by Do and Prefetch with the client's lock held: it records the exchange and takes a
// checkpoint when one is due, on the same connection, so the extra reads land between the same two commands in
// every run.
func (c *Client) journal(line string, rep *Reply, err error) {
	j := c.jr
	if j == nil {
		return
	}
	if !j.note(line, rep, err) {
		return
	}
	if c.conn == nil {
		j.skipped("no connection")
		return
	}
	reps := make([]*Reply, 0, len(CheckpointVerbs))
	for _, v := range CheckpointVerbs {
		r, cerr := c.exchange(v)
		if cerr != nil {
			var ce *CmdError
			if !errors.As(cerr, &ce) {
				c.drop(cerr)
			} else if optionalVerb[v] && v == "hash" && HasCap(c.capsSeen, CapReadHash) {
				// an earlier Caps call showed the engine has the hash: a missing reply is a hole the other run
				// does not have, not the optional-verb token (no extra wire command: lockstep replays stay exact).
				// Off-switch: the optionalVerb entry, or a build that does not list CapReadHash.
				j.skipped(v)
				return
			} else if optionalVerb[v] {
				// a stock d2d answers err to the lab verb: the checkpoint is the other replies, plus a
				// fixed token so a run without the engine hash never hashes like one with it
				j.hashAbsent(cerr)
				reps = append(reps, &Reply{Lines: []string{v + "=absent"}})
				continue
			}
			j.checkpoint(nil, cerr)
			return
		}
		reps = append(reps, r)
	}
	j.checkpoint(reps, nil)
}
