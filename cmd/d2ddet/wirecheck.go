package main

// d2ddet wirecheck: the golden wire files of internal/d2dctl/testdata/wire against a real headless d2d (card dxwirelive,
// TASK-75127). It starts a private engine (private socket, private HOME, --no-save, no window), sends every request of a
// golden file that is a read or a clock verb (writes only for a file whose header says safe-on-fresh-hero) and compares the
// reply by grammar, never byte for byte: the same status class, the same line count where the verb has a fixed shape, and
// every key the golden line carries present in the reply line (k=v tokens, JSON object keys). Values are not compared.
//
//	d2ddet wirecheck -bin d2d -golden internal/d2dctl/testdata/wire [-data DIR] [-verbs data/d2dverbs/verbs.json] [-file reads.txt]
//
// Optional header line in a golden file (the table below is the default):
//
//	# wirecheck: flags=--lockstep,--lab-verbs safe-on-fresh-hero   (recorded.txt carries one since card wirefix)
//
// A block whose source= text carries [verb-absent] documents a verb the lab binary lacks: it passes (as a note) only while the
// binary still refuses it. [verb-absent-on-shipped] is the same for a verb only the runner line has: it passes as a note when
// the binary refuses it and when it answers ok (the values are invented, so an answer is not compared). [line-reply] marks a
// block whose payload carries free text lines (tooltips) that differ between builds: the "[" header lines are compared by
// grammar and by count, the indented lines are ignored. [superseded] marks a block a client test pins; the recorded block in recorded.txt replaces it.
//
// Exit 0 only when every checked block passes; 1 when a checked block differs; 2 for usage or an engine that did not start.
// A block that is not sent (a write, or a verb the binary was not started with a flag for) is listed as skipped, never as pass.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/d2dctl"
)

// defaultFlags is the engine start flag set per golden file when the file has no header (S: from the gates column of
// data/d2dverbs/verbs.json and internal/scenario/d2dargs.go).
var defaultFlags = map[string][]string{
	"lockstep.txt": {"--lockstep"},
	"reads.txt":    {"--lab-verbs", "--read-combat"},
	"input.txt":    {"--lab-verbs", "--item-verbs"},
	"vault.txt":    {"--lab-verbs", "--vault-verbs", "--item-verbs"},
	"recorded.txt": {"--lab-verbs", "--read-combat", "--item-verbs", "--vault-verbs"},
}

// allFlags starts the engine for the verb-map probe: every gate of verbs.json.
var allFlags = []string{"--lab-verbs", "--read-combat", "--item-verbs", "--vault-verbs", "--respec-verb"}

type wblock struct {
	name, tag, source, req string
	reply                  []string // payload lines then the status line
}

type wheader struct {
	flags []string
	safe  bool
}

// parseWire reads the block format of lockstep.txt. Same rules as loadWireFile in internal/d2dctl/wire_reads_test.go.
func parseWire(r io.Reader) (wheader, []wblock, error) {
	var hdr wheader
	var out []wblock
	var cur *wblock
	end := func() error {
		if cur == nil {
			return nil
		}
		if cur.req == "" || len(cur.reply) == 0 {
			return fmt.Errorf("block %q incomplete", cur.name)
		}
		out = append(out, *cur)
		cur = nil
		return nil
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 4<<20)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "# block "):
			if err := end(); err != nil {
				return hdr, nil, err
			}
			rest := strings.TrimPrefix(l, "# block ")
			name, rest, _ := strings.Cut(rest, " tag=")
			tag, src, _ := strings.Cut(rest, " source=")
			cur = &wblock{name: name, tag: tag, source: src}
		case strings.HasPrefix(l, "# wirecheck:"):
			for _, f := range strings.Fields(strings.TrimPrefix(l, "# wirecheck:")) {
				if f == "safe-on-fresh-hero" {
					hdr.safe = true
				} else if v, ok := strings.CutPrefix(f, "flags="); ok {
					hdr.flags = strings.Split(v, ",")
				}
			}
		case l == "#" || strings.HasPrefix(l, "# "):
		case l == "":
			if err := end(); err != nil {
				return hdr, nil, err
			}
		case cur != nil && strings.HasPrefix(l, "> "):
			cur.req = l[2:]
		case cur != nil:
			cur.reply = append(cur.reply, l)
		default:
			return hdr, nil, fmt.Errorf("stray line outside a block: %q", l)
		}
	}
	if err := sc.Err(); err != nil {
		return hdr, nil, err
	}
	return hdr, out, end()
}

var (
	// readDebug are the debug sub-verbs that only read (families 6 and 7 of the verb map).
	readDebug = set("level levelmap levelmonsters presets objects objectlist warps warptriggers doors portals players missiles grid blocked itemat corpses states attack passives combatlog minions skillstate layout nearby")
	readVerbs = set("ping info state monsters npcs items caps dump hash clock step lockstep events")
	// listVerbs answer a variable number of rows; the others have a fixed line count.
	listVerbs = set("monsters npcs ground items menu dump debug caps events vault item quest")
)

func set(s string) map[string]bool {
	m := map[string]bool{}
	for _, f := range strings.Fields(s) {
		m[f] = true
	}
	return m
}

// readOnly says whether sending req changes nothing but the engine's clock or the connection. Anything unknown is a write.
func readOnly(req string) bool {
	f := strings.Fields(req)
	if len(f) == 0 {
		return false
	}
	switch f[0] {
	case "debug":
		return len(f) > 1 && readDebug[f[1]] && !(f[1] == "states" && len(f) > 2)
	case "ground":
		return len(f) == 1 || f[1] == "full"
	case "menu":
		return len(f) == 1
	case "labels":
		return len(f) > 1 && f[1] == "status"
	case "vault":
		return len(f) > 1 && f[1] == "stats"
	case "item":
		return len(f) > 1 && (f[1] == "full" || f[1] == "decode" || f[1] == "price" || f[1] == "reward-state")
	case "quest":
		return len(f) > 1 && (f[1] == "status" || f[1] == "text")
	case "lockstep":
		return true
	}
	return readVerbs[f[0]] || strings.HasPrefix(req, "nosuch") || strings.HasPrefix(req, "frobnicate")
}

// keys lists the grammar tokens of one line: JSON object keys, or the k of every k=v token, or the first marker (#12) of a row.
func keys(l string) []string {
	if strings.HasPrefix(l, "{") {
		var m map[string]json.RawMessage
		if json.Unmarshal([]byte(l), &m) == nil {
			var ks []string
			for k := range m {
				ks = append(ks, k)
			}
			sort.Strings(ks)
			return ks
		}
	}
	var ks []string
	for i, tok := range strings.Fields(l) {
		if k, _, ok := strings.Cut(tok, "="); ok && k != "" {
			ks = append(ks, k)
		} else if i == 0 && strings.HasPrefix(tok, "#") {
			ks = append(ks, "#row")
		}
	}
	return ks
}

// sameGrammar returns "" or what is missing from got compared to the golden line.
func sameGrammar(golden, got string) string {
	gk := map[string]bool{}
	for _, k := range keys(got) {
		gk[k] = true
	}
	var miss []string
	for _, k := range keys(golden) {
		if !gk[k] {
			miss = append(miss, k)
		}
	}
	if len(keys(golden)) == 0 && !strings.HasPrefix(golden, "#") {
		// Free text with no k=v tokens: tab or space separated values. Compare the field count only (values are state).
		sep := func(r rune) bool { return r == '\t' }
		gf, of := strings.FieldsFunc(golden, sep), strings.FieldsFunc(got, sep)
		if !strings.Contains(golden, "\t") {
			gf, of = strings.Fields(golden), strings.Fields(got)
		}
		if len(gf) != len(of) {
			return fmt.Sprintf("field count: want %d got %d (%q)", len(gf), len(of), trunc(got))
		}
	}
	if len(miss) > 0 {
		return "missing " + strings.Join(miss, ",")
	}
	return ""
}

func errClass(msg string) string {
	f := strings.Fields(msg)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// compareBlock returns "" on a pass, "note: ..." for a pass with a remark, or the first difference.
func compareBlock(b wblock, lines []string, status string, isErr bool) string {
	gstatus := b.reply[len(b.reply)-1]
	gpay := b.reply[:len(b.reply)-1]
	switch {
	case strings.HasPrefix(gstatus, "err"):
		if !isErr {
			return fmt.Sprintf("golden is %q, binary answered ok", gstatus)
		}
		if g, w := errClass(strings.TrimPrefix(gstatus, "err")), errClass(status); g != w {
			return fmt.Sprintf("err class: want %q got %q (%s)", g, w, status)
		}
		return ""
	case isErr:
		return "golden is ok, binary answered err " + status
	}
	if rest := strings.TrimSpace(strings.TrimPrefix(gstatus, "ok")); rest != "" {
		if d := sameGrammar(rest, status); d != "" {
			return "status rest: " + d
		}
	}
	if strings.Contains(b.source, lineReplyMark) {
		return compareHeaders(gpay, lines)
	}
	head := strings.Fields(b.req)[0]
	if !listVerbs[head] {
		if len(lines) != len(gpay) {
			return fmt.Sprintf("line count: want %d got %d", len(gpay), len(lines))
		}
	} else if len(lines) == 0 && len(gpay) > 0 {
		return "note: no rows to compare (golden has rows, the fresh hero has none)"
	}
	for i, l := range lines {
		if len(gpay) == 0 {
			return fmt.Sprintf("line %d: golden has no payload, binary sent %q", i, trunc(l))
		}
		g := gpay[min(i, len(gpay)-1)]
		if d := sameGrammar(g, l); d != "" {
			return fmt.Sprintf("line %d: %s", i, d)
		}
	}
	return ""
}

// compareHeaders compares the "[" header lines of an items-style reply by grammar and count; indented tooltip lines are free text.
func compareHeaders(gpay, lines []string) string {
	hdrs := func(ls []string) (h []string) {
		for _, l := range ls {
			if strings.HasPrefix(l, "[") {
				h = append(h, l)
			}
		}
		return
	}
	g, got := hdrs(gpay), hdrs(lines)
	if len(g) != len(got) {
		return fmt.Sprintf("item header count: want %d got %d", len(g), len(got))
	}
	for i := range g {
		if d := sameGrammar(g[i], got[i]); d != "" {
			return fmt.Sprintf("item %d: %s", i, d)
		}
	}
	return ""
}

func trunc(s string) string {
	if len(s) > 120 {
		return s[:120] + "..."
	}
	return s
}

// doer sends one line and returns payload lines, the status text after "ok" or "err ", and whether it was an err.
type doer func(ctx context.Context, line string) (lines []string, status string, isErr bool, err error)

func clientDoer(c *d2dctl.Client) doer {
	return func(ctx context.Context, line string) ([]string, string, bool, error) {
		r, err := c.Do(ctx, line)
		var ce *d2dctl.CmdError
		if errors.As(err, &ce) {
			var ls []string
			if r != nil {
				ls = r.Lines
			}
			return ls, ce.Msg, true, nil
		}
		if err != nil {
			return nil, "", false, err
		}
		return r.Lines, r.Rest, false, nil
	}
}

type result struct {
	block, req, verdict string // verdict: pass, note, skip, FAIL
	detail              string
}

// needsOtherEngine: a golden block that documents a refusal of an engine started WITHOUT a flag, an older binary or a scene
// the fresh hero is not in cannot be sent to the engine started with the file's flags (name convention of the golden files).
func needsOtherEngine(name string) string {
	for _, s := range []string{"-old", "-off", "-unknown", "no-scene", "-laboff"} {
		if strings.Contains(name, s) {
			return "documents another engine configuration (" + s + ")"
		}
	}
	return ""
}

// Marks in a block's source= text: the verb is missing from the lab binary (the block documents another build, so it is
// not faked: the binary must still refuse it), or a recorded block elsewhere replaces it and a client test pins it.
const (
	absentMark     = "[verb-absent]"
	absentShipMark = "[verb-absent-on-shipped]"
	lineReplyMark  = "[line-reply]"
	supersededMark = "[superseded]"
)

func checkFile(ctx context.Context, do doer, hdr wheader, blocks []wblock) []result {
	var out []result
	for _, b := range blocks {
		if !hdr.safe && !readOnly(b.req) {
			out = append(out, result{b.name, b.req, "skip", "write verb, file not marked safe-on-fresh-hero"})
			continue
		}
		if strings.Contains(b.source, supersededMark) {
			out = append(out, result{b.name, b.req, "skip", "pinned by a client test; the recorded block of recorded*.txt replaces it"})
			continue
		}
		lines, status, isErr, err := do(ctx, b.req)
		if err != nil {
			out = append(out, result{b.name, b.req, "FAIL", "transport: " + err.Error()})
			break
		}
		if strings.Contains(b.source, absentShipMark) {
			if isErr {
				out = append(out, result{b.name, b.req, "note", "absent in the shipped binary as documented: " + trunc(status)})
			} else {
				out = append(out, result{b.name, b.req, "note", "answers ok: the runner line has the verb (not compared)"})
			}
			continue
		}
		if strings.Contains(b.source, absentMark) {
			if isErr {
				out = append(out, result{b.name, b.req, "note", "absent in this binary as documented: " + trunc(status)})
			} else {
				out = append(out, result{b.name, b.req, "FAIL", "marked " + absentMark + " but the binary answered ok"})
			}
			continue
		}
		if d := needsOtherEngine(b.name); d != "" {
			out = append(out, result{b.name, b.req, "skip", d})
			continue
		}
		d := compareBlock(b, lines, status, isErr)
		if isErr && strings.HasPrefix(d, "golden is ok") && (errClass(status) == "no" || errClass(status) == "not") {
			out = append(out, result{b.name, b.req, "state", "needs the golden's game state, the fresh hero refused: " + trunc(status)})
			continue
		}
		switch {
		case d == "":
			out = append(out, result{b.name, b.req, "pass", ""})
		case strings.HasPrefix(d, "note: "):
			out = append(out, result{b.name, b.req, "note", d[6:]})
		default:
			out = append(out, result{b.name, b.req, "FAIL", d})
		}
	}
	return out
}

// engine is one private headless d2d.
type engine struct {
	cmd    *exec.Cmd
	home   string
	c      *d2dctl.Client
	exited chan struct{}
}

// tailBuf keeps the last max bytes written to it (the engine's output, for the error message).
type tailBuf struct {
	mu  sync.Mutex
	b   []byte
	max int
}

func (t *tailBuf) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > t.max {
		t.b = t.b[len(t.b)-t.max:]
	}
	return len(p), nil
}

func (t *tailBuf) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.b)
}

// supported keeps the flags the binary's --help names; a flag it does not know would stop it from starting.
func supported(bin string, want []string) (have, missing []string) {
	out, _ := exec.Command(bin, "--help").CombinedOutput()
	for _, f := range want {
		if bytes.Contains(out, []byte(f)) {
			have = append(have, f)
		} else {
			missing = append(missing, f)
		}
	}
	return
}

func startEngine(bin, data string, flags []string, seed string, log io.Writer) (*engine, error) {
	home, err := os.MkdirTemp("", "wirecheck_")
	if err != nil {
		return nil, err
	}
	sock := filepath.Join(home, "d.sock")
	args := append([]string{"--headless", "--devctl", sock, "--no-video", "--no-save", "--seed", seed, "--start-screen", "ingame",
		"--start-class", "4", "--start-name", "Wirechk"}, flags...)
	if data != "" {
		args = append(args, "--data", data)
	}
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), "HOME="+home)
	tail := &tailBuf{max: 2000}
	cmd.Stdout, cmd.Stderr = tail, tail
	if err := cmd.Start(); err != nil {
		os.RemoveAll(home)
		return nil, err
	}
	e := &engine{cmd: cmd, home: home}
	exited := make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	e.exited = exited
	ctx := context.Background()
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(sock); err == nil {
			if c, err := d2dctl.Dial(ctx, sock, d2dctl.Options{Timeout: 60 * time.Second}); err == nil {
				e.c = c
				break
			}
		}
		select {
		case <-exited:
			e.stop()
			return nil, fmt.Errorf("engine exited before the socket came up: %s", strings.TrimSpace(tail.String()))
		case <-time.After(200 * time.Millisecond):
		}
	}
	if e.c == nil {
		e.stop()
		return nil, errors.New("socket did not come up in 3 minutes")
	}
	for time.Now().Before(deadline) { // wait for the hero to be in game so state replies have their keys
		if r, err := e.c.Do(ctx, "state"); err == nil && strings.Contains(r.Text(), "screen=ingame") {
			return e, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	e.stop()
	return nil, errors.New("hero did not reach screen=ingame in 3 minutes")
}

func (e *engine) stop() {
	if e.c != nil {
		e.c.Close()
	}
	if e.cmd.Process != nil {
		if e.cmd.Process.Signal(os.Interrupt) != nil {
			e.cmd.Process.Kill()
		}
		select {
		case <-e.exited:
		case <-time.After(5 * time.Second):
			e.cmd.Process.Kill()
			<-e.exited
		}
	}
	os.RemoveAll(e.home)
}

// neverProbe verbs end or change the session; the probe lists them as skipped.
var neverProbe = set("quit save screenshot framefeed")
var neverProbePair = map[string]bool{"lockstep on": true, "lockstep off": true, "cursor off": true, "debug die": true, "debug kill": true, "debug mana full": true}

// probe sends every verb of the verb map with a bogus argument and marks the ones answered with "unknown verb".
func probe(ctx context.Context, do doer, verbs []string) []result {
	var out []result
	for _, v := range verbs {
		if neverProbe[strings.Fields(v)[0]] || neverProbePair[v] {
			out = append(out, result{v, v, "skip", "ends or changes the session"})
			continue
		}
		_, status, isErr, err := do(ctx, v+" wirecheck-probe")
		switch {
		case err != nil:
			out = append(out, result{v, v, "FAIL", "transport: " + err.Error()})
			return out
		case isErr && strings.HasPrefix(status, "unknown verb"):
			out = append(out, result{v, v, "unknown", status})
		default:
			out = append(out, result{v, v, "answers", trunc(status)})
		}
	}
	return out
}

func readVerbList(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d struct {
		Verbs []struct {
			Verb string `json:"verb"`
		} `json:"verbs"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var vs []string
	for _, v := range d.Verbs {
		if !seen[v.Verb] {
			seen[v.Verb] = true
			vs = append(vs, v.Verb)
		}
	}
	return vs, nil
}

func without(fl []string, drop string) []string {
	var out []string
	for _, f := range fl {
		if f != drop {
			out = append(out, f)
		}
	}
	return out
}

var verboseSkips bool

func report(w io.Writer, title string, rs []result) (fails int) {
	counts := map[string]int{}
	for _, r := range rs {
		counts[r.verdict]++
	}
	fmt.Fprintf(w, "## %s: %v\n", title, counts)
	for _, r := range rs {
		if r.verdict == "pass" || r.verdict == "skip" && !verboseSkips {
			continue
		}
		fmt.Fprintf(w, "  %-8s %-28s %-36s %s\n", r.verdict, r.block, trunc(r.req), r.detail)
	}
	return counts["FAIL"]
}

func wirecheckMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("wirecheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bin := fs.String("bin", "", "d2d binary (required)")
	golden := fs.String("golden", "internal/d2dctl/testdata/wire", "directory of golden files")
	data := fs.String("data", os.Getenv("D2D_DATA"), "game data dir passed as --data")
	verbs := fs.String("verbs", "data/d2dverbs/verbs.json", "verb map for the unknown-verb probe; empty skips the probe")
	only := fs.String("file", "", "check one golden file only")
	fs.BoolVar(&verboseSkips, "v", false, "list skipped blocks")
	seed := fs.String("seed", "1", "engine --seed")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *bin == "" {
		fmt.Fprintln(stderr, "wirecheck: -bin is required")
		return 2
	}
	files, _ := filepath.Glob(filepath.Join(*golden, "*.txt"))
	if *only != "" {
		files = []string{filepath.Join(*golden, *only)}
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, "wirecheck: no golden files in", *golden)
		return 2
	}
	sort.Strings(files)
	ctx := context.Background()
	fails := 0
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		hdr, blocks, err := parseWire(fh)
		fh.Close()
		if err != nil {
			fmt.Fprintf(stderr, "wirecheck: %s: %v\n", f, err)
			return 2
		}
		if hdr.flags == nil {
			hdr.flags = defaultFlags[filepath.Base(f)]
		}
		// A block named "free-running" needs an engine without --lockstep (step is refused there): a second engine.
		var free, locked []wblock
		for _, b := range blocks {
			if strings.Contains(b.name, "free-running") {
				free = append(free, b)
			} else {
				locked = append(locked, b)
			}
		}
		for _, run := range []struct {
			flags  []string
			blocks []wblock
		}{{hdr.flags, locked}, {without(hdr.flags, "--lockstep"), free}} {
			if len(run.blocks) == 0 {
				continue
			}
			e, err := startEngine(*bin, *data, run.flags, *seed, stderr)
			if err != nil {
				fmt.Fprintf(stderr, "wirecheck: %s: engine: %v\n", f, err)
				return 2
			}
			fmt.Fprintf(stdout, "file %s flags=%s\n", filepath.Base(f), strings.Join(run.flags, " "))
			fails += report(stdout, filepath.Base(f), checkFile(ctx, clientDoer(e.c), hdr, run.blocks))
			e.stop()
		}
	}
	if *verbs != "" && *only == "" {
		vs, err := readVerbList(*verbs)
		if err != nil {
			fmt.Fprintln(stderr, "wirecheck:", err)
			return 2
		}
		have, missing := supported(*bin, allFlags)
		fmt.Fprintf(stdout, "probe flags: %s; the binary does not list: %s\n", strings.Join(have, " "), strings.Join(missing, " "))
		e, err := startEngine(*bin, *data, have, *seed, stderr)
		if err != nil {
			fmt.Fprintf(stderr, "wirecheck: probe engine: %v\n", err)
			return 2
		}
		do := clientDoer(e.c)
		for _, v := range []string{"caps", "info"} {
			ls, st, _, err := do(ctx, v)
			fmt.Fprintf(stdout, "%s: %q %s err=%v\n", v, ls, st, err)
		}
		pr := probe(ctx, do, vs)
		e.stop()
		report(stdout, "verb-map probe (answers/unknown/skip)", pr)
		for _, r := range pr {
			if r.verdict == "FAIL" {
				fails++
			}
		}
	}
	if fails > 0 {
		fmt.Fprintf(stdout, "wirecheck: %d block(s) differ\n", fails)
		return 1
	}
	fmt.Fprintln(stdout, "wirecheck: every checked block passes")
	return 0
}
