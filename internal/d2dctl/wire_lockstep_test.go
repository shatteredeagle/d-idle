package d2dctl_test

import (
	"bufio"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
	"d2lod-bot/internal/d2denv"
)

// wireBlock is one exchange of testdata/wire/lockstep.txt.
type wireBlock struct {
	name, tag, source string
	req               string
	reply             []string // payload lines and the status line
}

func loadWire(t *testing.T) (map[string]wireBlock, []string) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "wire", "lockstep.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	blocks := map[string]wireBlock{}
	var order []string
	var cur *wireBlock
	end := func() {
		if cur == nil {
			return
		}
		if cur.tag == "" || cur.source == "" || cur.req == "" || len(cur.reply) == 0 {
			t.Fatalf("block %q incomplete: %+v", cur.name, *cur)
		}
		if _, dup := blocks[cur.name]; dup {
			t.Fatalf("duplicate block %q", cur.name)
		}
		blocks[cur.name] = *cur
		order = append(order, cur.name)
		cur = nil
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "# block "):
			end()
			rest := strings.TrimPrefix(l, "# block ")
			name, rest, _ := strings.Cut(rest, " tag=")
			tag, src, _ := strings.Cut(rest, " source=")
			cur = &wireBlock{name: name, tag: tag, source: src}
		case strings.HasPrefix(l, "#"):
		case l == "":
			end()
		case cur != nil && strings.HasPrefix(l, "> "):
			cur.req = l[2:]
		case cur != nil:
			cur.reply = append(cur.reply, l)
		default:
			t.Fatalf("stray line outside a block: %q", l)
		}
	}
	end()
	for n, b := range blocks {
		if b.tag != "V" && b.tag != "S" && b.tag != "U" {
			t.Errorf("block %s: tag %q is not V, S or U", n, b.tag)
		}
	}
	return blocks, order
}

// replay serves the blocks in order on a unix socket: each request line must equal the block's request, the answer is
// the block's reply text byte for byte. A mismatch is recorded and answered with a bogus line so the client fails too.
type replay struct {
	path string
	ln   net.Listener
	got  chan []string
	done chan struct{}
}

func serveReplay(t *testing.T, seq ...wireBlock) *replay {
	t.Helper()
	path, cleanup, err := fake.TempSocket()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	r := &replay{path: path, ln: ln, got: make(chan []string, 1), done: make(chan struct{})}
	t.Cleanup(func() { ln.Close(); <-r.done })
	go func() {
		defer close(r.done)
		var reqs []string
		defer func() { r.got <- reqs }()
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		rd := bufio.NewReader(conn)
		for _, b := range seq {
			conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			l, err := rd.ReadString('\n')
			if err != nil {
				return
			}
			reqs = append(reqs, strings.TrimSuffix(l, "\n"))
			ans := strings.Join(b.reply, "\n") + "\n"
			if reqs[len(reqs)-1] != b.req {
				ans = "err replay mismatch\n"
			}
			conn.Write([]byte(ans))
		}
		// stay open until the client hangs up so the last reply is not cut by our close
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		rd.ReadString('\n')
	}()
	return r
}

// requests closes the client and returns the request lines the server saw.
func (r *replay) requests(t *testing.T, c *d2dctl.Client) []string {
	t.Helper()
	c.Close()
	select {
	case got := <-r.got:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("replay server did not finish")
		return nil
	}
}

func wireClient(r *replay) *d2dctl.Client {
	return d2dctl.New(r.path, d2dctl.Options{Timeout: 3 * time.Second})
}

func wctx() context.Context { return context.Background() }

func TestWireLockstepFileShape(t *testing.T) {
	blocks, order := loadWire(t)
	for _, n := range []string{"clock", "step-1", "step-50", "step-3-render", "lockstep-on", "lockstep-off",
		"lockstep-status", "hash", "events-since-0", "unknown-verb", "step-free-running"} {
		if _, ok := blocks[n]; !ok {
			t.Errorf("block %s missing (have %v)", n, order)
		}
	}
	for _, n := range order {
		b := blocks[n]
		last := b.reply[len(b.reply)-1]
		if last != "ok" && !strings.HasPrefix(last, "ok ") && !strings.HasPrefix(last, "err ") {
			t.Errorf("block %s: last reply line %q is not a status line", n, last)
		}
	}
}

func TestWireLockstepClockAndStep(t *testing.T) {
	blocks, _ := loadWire(t)
	cases := []struct {
		block string
		call  func(*d2dctl.Client) (d2dctl.ClockInfo, error)
		want  d2dctl.ClockInfo
	}{
		{"clock", func(c *d2dctl.Client) (d2dctl.ClockInfo, error) { return c.Clock(wctx()) },
			d2dctl.ClockInfo{Lockstep: true, Frame: 100, GameMS: 0, Tick: 0, Stepped: 0, Pending: 0}},
		{"clock-free", func(c *d2dctl.Client) (d2dctl.ClockInfo, error) { return c.Clock(wctx()) },
			d2dctl.ClockInfo{Lockstep: false, Frame: 100}},
		// step replies carry no lockstep= or stepped= token: those fields stay zero by the wire, not by accident
		{"step-1", func(c *d2dctl.Client) (d2dctl.ClockInfo, error) { return c.Step(wctx(), 1) },
			d2dctl.ClockInfo{Frame: 101, GameMS: 40, Tick: 1}},
		{"step-50", func(c *d2dctl.Client) (d2dctl.ClockInfo, error) { return c.Step(wctx(), 50) },
			d2dctl.ClockInfo{Frame: 151, GameMS: 2040, Tick: 51}},
		{"step-3-render", func(c *d2dctl.Client) (d2dctl.ClockInfo, error) { return c.StepRender(wctx(), 3) },
			d2dctl.ClockInfo{Frame: 154, GameMS: 2160, Tick: 54}},
	}
	for _, tc := range cases {
		t.Run(tc.block, func(t *testing.T) {
			b := blocks[tc.block]
			srv := serveReplay(t, b)
			c := wireClient(srv)
			got, err := tc.call(c)
			if err != nil {
				t.Fatal(err)
			}
			if reqs := srv.requests(t, c); len(reqs) != 1 || reqs[0] != b.req {
				t.Fatalf("requests %q, want %q", reqs, b.req)
			}
			got.KV = d2dctl.KV{}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parsed %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestWireLockstepErrorsAndPlainVerbs(t *testing.T) {
	blocks, _ := loadWire(t)
	t.Run("err replies", func(t *testing.T) {
		for _, n := range []string{"lockstep-status", "unknown-verb", "step-free-running"} {
			b := blocks[n]
			srv := serveReplay(t, b)
			c := wireClient(srv)
			rep, err := c.Do(wctx(), b.req)
			var ce *d2dctl.CmdError
			if !errors.As(err, &ce) || ce.Msg+"" != strings.TrimPrefix(b.reply[len(b.reply)-1], "err ") {
				t.Errorf("%s: err %v rep %+v", n, err, rep)
			}
			if reqs := srv.requests(t, c); len(reqs) != 1 || reqs[0] != b.req {
				t.Errorf("%s: requests %q", n, reqs)
			}
		}
	})
	t.Run("step on a free-running game is an error, not a ClockInfo", func(t *testing.T) {
		b := blocks["step-free-running"]
		srv := serveReplay(t, b)
		c := wireClient(srv)
		if ci, err := c.Step(wctx(), 1); err == nil {
			t.Fatalf("step on a free-running game parsed as %+v", ci)
		}
		srv.requests(t, c)
	})
	t.Run("plain ok verbs and payload replies", func(t *testing.T) {
		for _, n := range []string{"lockstep-on", "lockstep-off", "hash", "events-since-0"} {
			b := blocks[n]
			srv := serveReplay(t, b)
			c := wireClient(srv)
			rep, err := c.Do(wctx(), b.req)
			if err != nil {
				t.Fatalf("%s: %v", n, err)
			}
			last := b.reply[len(b.reply)-1]
			if got := append(append([]string{}, rep.Lines...), strings.TrimSpace("ok "+rep.Rest)); strings.Join(got, "\n") != strings.Join(b.reply, "\n") {
				t.Errorf("%s: reply %q rest %q, want %q (status %q)", n, rep.Lines, rep.Rest, b.reply, last)
			}
			srv.requests(t, c)
		}
	})
}

// TestWireLockstepFreezer pins the request text of the pause freezer (internal/d2denv/freeze.go).
func TestWireLockstepFreezer(t *testing.T) {
	blocks, _ := loadWire(t)
	freeFree := blocks["clock-free"]
	off := blocks["lockstep-off"]
	t.Run("CanFreeze", func(t *testing.T) {
		srv := serveReplay(t, freeFree, off)
		c := wireClient(srv)
		if !d2denv.NewFreezer(c, nil).CanFreeze(wctx()) {
			t.Fatal("a free-running fork that answers lockstep off must be freezable")
		}
		if got := srv.requests(t, c); strings.Join(got, "|") != "clock|lockstep off" {
			t.Fatalf("requests %q", got)
		}
	})
	t.Run("CanFreeze false on a stock build", func(t *testing.T) {
		srv := serveReplay(t, freeFree, wireBlock{req: "lockstep off", reply: []string{"err unknown verb 'lockstep'"}})
		c := wireClient(srv)
		if d2denv.NewFreezer(c, nil).CanFreeze(wctx()) {
			t.Fatal("an unknown lockstep verb must mean no freeze")
		}
		srv.requests(t, c)
	})
	t.Run("Freeze on then off", func(t *testing.T) {
		srv := serveReplay(t, blocks["lockstep-on"], blocks["clock"], off, freeFree)
		c := wireClient(srv)
		f := d2denv.NewFreezer(c, nil)
		if err := f.Freeze(wctx(), true); err != nil {
			t.Fatal(err)
		}
		if err := f.Freeze(wctx(), false); err != nil {
			t.Fatal(err)
		}
		if got := srv.requests(t, c); strings.Join(got, "|") != "lockstep on|clock|lockstep off|clock" {
			t.Fatalf("requests %q", got)
		}
	})
}

// TestWireLockstepJournal feeds the golden replies through the journal: the tick rule (step and clock replies set the
// tick, their journal record is "tick=N", never a reply hash) and ReplyHash of the other replies.
func TestWireLockstepJournal(t *testing.T) {
	blocks, _ := loadWire(t)
	seq := []wireBlock{blocks["clock"], blocks["step-1"], blocks["step-50"], blocks["step-3-render"], blocks["hash"], blocks["events-since-0"]}
	srv := serveReplay(t, seq...)
	c := wireClient(srv)
	path := filepath.Join(t.TempDir(), "j.tsv")
	if err := c.OpenJournal(path, 0); err != nil {
		t.Fatal(err)
	}
	for _, b := range seq {
		rep, err := c.Do(wctx(), b.req)
		if err != nil {
			t.Fatalf("%s: %v", b.name, err)
		}
		if b.name == "hash" || b.name == "events-since-0" {
			want := d2dctl.ReplyHash(rep)
			if len(want) != 12 {
				t.Fatalf("ReplyHash %q is not 12 hex digits", want)
			}
		}
	}
	srv.requests(t, c)
	if err := c.CloseJournal(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var recs [][]string // request, result
	for _, l := range strings.Split(string(raw), "\n") {
		if f := strings.Split(l, "\t"); len(f) >= 4 && f[0] == ">" {
			recs = append(recs, []string{f[2], f[3]})
		}
	}
	// "clock" is in DefaultSkip: the tick it carries is read, no record is written
	want := [][2]string{{"step 1", "tick=1"}, {"step 50", "tick=51"}, {"step 3 render", "tick=54"}}
	if len(recs) != 5 {
		t.Fatalf("records %q", recs)
	}
	for i, w := range want {
		if recs[i][0] != w[0] || recs[i][1] != w[1] {
			t.Errorf("record %d = %q, want %q", i, recs[i], w)
		}
	}
	for i, n := range []string{"hash", "events-since-0"} {
		r := recs[3+i]
		if r[0] != blocks[n].req || len(r[1]) != 12 || strings.HasPrefix(r[1], "tick=") {
			t.Errorf("record for %s = %q", n, r)
		}
	}
}

// TestWireLockstepJournalMasked is the second table: tokens ReplyHash leaves out, and why. Each row hashes two replies
// that differ only in the token (equal hashes), and a control row shows a token that is NOT masked changes the hash.
func TestWireLockstepJournalMasked(t *testing.T) {
	rows := []struct {
		token, a, b, why string
	}{
		{`"frame":N in dump time`, `{"time":{"game_ms":40,"frame":100}}`, `{"time":{"game_ms":40,"frame":9000}}`,
			"counts the process's frames, including start-up and idle frames; differs between identical runs"},
		{"cam=", "screen=ingame cam=1.5,2.5 x=1", "screen=ingame cam=9,9 x=1",
			"camera smoothing runs in wall time"},
		{" clock= (state line)", "screen=ingame clock=100 x=1", "screen=ingame clock=999 x=1",
			"newer binaries add the game clock to state; masked so older recordings hash the same"},
		{"sfx= (state line)", "screen=ingame sfx=1:2:3 x=1", "screen=ingame sfx=4:5:6 x=1",
			"sound queue runs on real time"},
		{"music_old= (state line)", "screen=ingame music_old=4673 x=1", "screen=ingame music_old=0 x=1",
			"music cross-fade runs on real time"},
	}
	hash := func(l string) string { return d2dctl.ReplyHash(&d2dctl.Reply{Lines: []string{l}, Rest: ""}) }
	for _, r := range rows {
		if hash(r.a) != hash(r.b) {
			t.Errorf("%s: should be masked (%s) but the hashes differ", r.token, r.why)
		}
	}
	// the tokens must NOT be relied on outside "state": sfx= on a non-state line is hashed, and so is game_ms
	if hash("monsters sfx=1") == hash("monsters sfx=2") {
		t.Error("sfx= is masked on state lines only")
	}
	if hash(`{"time":{"game_ms":40}}`) == hash(`{"time":{"game_ms":80}}`) {
		t.Error("game_ms must change the hash")
	}
	// step and clock replies are not hashed at all: the journal writes tick=N (see TestWireLockstepJournal), so the
	// frame= counter of those replies never reaches a record
}
