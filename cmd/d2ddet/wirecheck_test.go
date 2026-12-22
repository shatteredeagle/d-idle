package main

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goldenDir = "../../internal/d2dctl/testdata/wire"

// TestMain makes the test binary its own fake engine: WIRECHECK_FAKE=<golden dir> serves the golden replies on --devctl.
func TestMain(m *testing.M) {
	if dir := os.Getenv("WIRECHECK_FAKE"); dir != "" {
		os.Exit(fakeEngine(dir))
	}
	os.Exit(m.Run())
}

func fakeEngine(dir string) int {
	var sock string
	for i, a := range os.Args {
		if a == "--devctl" && i+1 < len(os.Args) {
			sock = os.Args[i+1]
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
	replies := map[string][]string{}
	free := map[string][]string{}
	lockstep := false
	for _, a := range os.Args {
		lockstep = lockstep || a == "--lockstep"
	}
	for _, f := range files {
		fh, _ := os.Open(f)
		_, bs, _ := parseWire(fh)
		fh.Close()
		for _, b := range bs {
			if strings.Contains(b.name, "free-running") {
				free[b.req] = b.reply
			} else if _, ok := replies[b.req]; !ok && !strings.Contains(b.source, absentMark) {
				replies[b.req] = b.reply
			}
		}
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return 1
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			return 0
		}
		go func() {
			sc := bufio.NewScanner(c)
			for sc.Scan() {
				rep, ok := replies[sc.Text()]
				if fr, isFree := free[sc.Text()]; isFree && !lockstep {
					rep, ok = fr, true
				}
				if !ok {
					rep = []string{"err unknown verb '" + sc.Text() + "'"}
				}
				if m := os.Getenv("WIRECHECK_BREAK"); m != "" && sc.Text() == m {
					rep = []string{"err refused"}
				}
				c.Write([]byte(strings.Join(rep, "\n") + "\n"))
			}
		}()
	}
}

func TestParseGoldenFiles(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(goldenDir, "*.txt"))
	if len(files) != 5 {
		t.Fatalf("want 5 golden files, got %v", files)
	}
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		_, bs, err := parseWire(fh)
		fh.Close()
		if err != nil || len(bs) == 0 {
			t.Fatalf("%s: %d blocks, err %v", f, len(bs), err)
		}
		if _, ok := defaultFlags[filepath.Base(f)]; !ok {
			t.Errorf("%s has no default flag set", f)
		}
	}
}

func TestReadOnly(t *testing.T) {
	for req, want := range map[string]bool{
		"ping": true, "state": true, "dump player,stats": true, "step 50": true, "clock": true, "lockstep": true,
		"debug portals": true, "debug states": true, "debug states set 1": false, "debug goto 3": false,
		"ground full 12": true, "ground take 12": false, "menu": true, "menu choose 2": false, "item create x": false,
		"item full 3": true, "buy 3 1": false, "save": false, "quit": false, "labels on": false, "labels status": true,
		"cmd move 1 2": false, "nosuch": true,
	} {
		if got := readOnly(req); got != want {
			t.Errorf("readOnly(%q) = %v want %v", req, got, want)
		}
	}
}

func TestCompareBlock(t *testing.T) {
	b := wblock{req: "info", reply: []string{"w=800 h=600 frame=823", "ok"}}
	for name, c := range map[string]struct {
		lines  []string
		status string
		isErr  bool
		want   string
	}{
		"same keys other values": {[]string{"w=1 h=2 frame=9 extra=1"}, "", false, ""},
		"missing key":            {[]string{"w=1 h=2"}, "", false, "line 0: missing frame"},
		"line count":             {nil, "", false, "line count: want 1 got 0"},
		"err instead of ok":      {nil, "boom", true, "golden is ok, binary answered err boom"},
	} {
		if got := compareBlock(b, c.lines, c.status, c.isErr); got != c.want {
			t.Errorf("%s: got %q want %q", name, got, c.want)
		}
	}
	e := wblock{req: "pickup 14", reply: []string{"err unknown verb pickup"}}
	if got := compareBlock(e, nil, "unknown verb 'pickup'", true); got != "" {
		t.Errorf("err class: %q", got)
	}
	if got := compareBlock(e, nil, "usage pickup", true); !strings.Contains(got, "err class") {
		t.Errorf("err class mismatch not reported: %q", got)
	}
	l := wblock{req: "monsters", reply: []string{"#1 id=1 x=2", "ok"}}
	if got := compareBlock(l, nil, "", false); !strings.HasPrefix(got, "note: ") {
		t.Errorf("empty list: %q", got)
	}
	if got := compareBlock(l, []string{"#5 id=7 x=9", "#6 id=8 x=1"}, "", false); got != "" {
		t.Errorf("rows: %q", got)
	}
}

func fakeBin(t *testing.T) string {
	t.Helper()
	t.Setenv("WIRECHECK_FAKE", goldenDir)
	return os.Args[0]
}

func TestWirecheckAgainstFakeEngine(t *testing.T) {
	bin := fakeBin(t)
	var out, errb bytes.Buffer
	code := wirecheckMain([]string{"-bin", bin, "-golden", goldenDir, "-verbs", "", "-file", "lockstep.txt"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out.String(), errb.String())
	}
	if !strings.Contains(out.String(), "every checked block passes") {
		t.Fatalf("no verdict line:\n%s", out.String())
	}
}

func TestWirecheckExitCodeOnDifference(t *testing.T) {
	bin := fakeBin(t)
	t.Setenv("WIRECHECK_BREAK", "clock")
	var out, errb bytes.Buffer
	code := wirecheckMain([]string{"-bin", bin, "-golden", goldenDir, "-verbs", "", "-file", "lockstep.txt"}, &out, &errb)
	if code != 1 || !strings.Contains(out.String(), "FAIL") {
		t.Fatalf("exit %d want 1\n%s", code, out.String())
	}
}

func TestWirecheckUsageAndMissingEngine(t *testing.T) {
	var out, errb bytes.Buffer
	if got := wirecheckMain(nil, &out, &errb); got != 2 {
		t.Errorf("no -bin: exit %d", got)
	}
}

func TestProbeMarksUnknownVerbs(t *testing.T) {
	do := func(_ context.Context, line string) ([]string, string, bool, error) {
		if strings.HasPrefix(line, "ping") {
			return nil, "", false, nil
		}
		return nil, "unknown verb 'x'", true, nil
	}
	rs := probe(context.Background(), do, []string{"ping", "buy", "quit", "lockstep on"})
	got := map[string]string{}
	for _, r := range rs {
		got[r.block] = r.verdict
	}
	want := map[string]string{"ping": "answers", "buy": "unknown", "quit": "skip", "lockstep on": "skip"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %q want %q", k, got[k], v)
		}
	}
}

func TestFreeTextByFieldCount(t *testing.T) {
	if d := sameGrammar("Warriv\t368\t170", "Akara\t1\t2"); d != "" {
		t.Errorf("same field count must pass: %q", d)
	}
	if d := sameGrammar("Warriv\t368\t170", "Akara\t1"); !strings.Contains(d, "field count") {
		t.Errorf("different field count must fail: %q", d)
	}
	if got := needsOtherEngine("debug-doors-unknown"); got == "" {
		t.Error("an -unknown block documents another engine")
	}
}

func TestStateMismatchIsNotAFailure(t *testing.T) {
	blocks := []wblock{{name: "itemat-ok", req: "debug itemat 6", reply: []string{"x=1", "ok"}}}
	do := func(context.Context, string) ([]string, string, bool, error) { return nil, "no such item", true, nil }
	rs := checkFile(context.Background(), do, wheader{}, blocks)
	if len(rs) != 1 || rs[0].verdict != "state" {
		t.Fatalf("%+v", rs)
	}
}

func TestAbsentAndSupersededMarks(t *testing.T) {
	blocks := []wblock{
		{name: "hash", req: "hash", source: "x " + absentMark, reply: []string{"fnv=1", "ok"}},
		{name: "events", req: "events since 0", source: "x " + absentMark, reply: []string{"ok"}},
		{name: "old", req: "debug players", source: "x " + supersededMark, reply: []string{"a=1", "ok"}},
	}
	do := func(_ context.Context, line string) ([]string, string, bool, error) {
		if line == "events since 0" {
			return nil, "", false, nil // a binary that has the verb after all
		}
		return nil, "unknown verb 'hash'", true, nil
	}
	rs := checkFile(context.Background(), do, wheader{}, blocks)
	want := []string{"note", "FAIL", "skip"}
	for i, w := range want {
		if rs[i].verdict != w {
			t.Errorf("%s: %s, want %s", rs[i].block, rs[i].verdict, w)
		}
	}
}
