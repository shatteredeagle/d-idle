package d2dctl_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
)

// The journal records every command with its tick and a reply digest, skips the health verbs, and takes a checkpoint
// on the same connection when a step crosses the interval, so two identical runs give byte-identical journals.
func TestJournalRecordsAndCheckpoints(t *testing.T) {
	if os.Getenv("D2DCTL_JOURNAL_CHAIN") == "1" {
		t.Skip("the caller chain names the test call sites, which differ between the two runs by design")
	}
	old := d2dctl.CheckpointVerbs
	d2dctl.CheckpointVerbs = []string{"monsters", "ground"} // the fake has no dump verb
	t.Cleanup(func() { d2dctl.CheckpointVerbs = old })

	run := func(name string) string {
		srv, c := start(t, fake.Options{})
		path := filepath.Join(t.TempDir(), name)
		if err := c.OpenJournal(path, 100); err != nil {
			t.Fatal(err)
		}
		_ = c.Ping(ctx())
		if _, err := c.Monsters(ctx()); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Step(ctx(), 60); err != nil {
			t.Fatal(err)
		}
		if err := c.Prefetch(ctx(), "state", "npcs"); err != nil {
			t.Fatal(err)
		}
		_, _, _ = c.State(ctx())
		c.DropPrefetch()
		if _, err := c.Step(ctx(), 60); err != nil { // tick 120 crosses 100: checkpoint
			t.Fatal(err)
		}
		if _, err := c.Do(ctx(), "debug nosuch"); err == nil {
			t.Fatal("want err reply")
		}
		if err := c.CloseJournal(); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// the checkpoint verbs went over the wire, between the step and the next command
		lines := srv.Lines()
		want := []string{"ping", "monsters", "step 60", "state", "npcs", "step 60", "monsters", "ground", "debug nosuch"}
		if strings.Join(lines, ",") != strings.Join(want, ",") {
			t.Fatalf("wire: %v", lines)
		}
		return string(b)
	}
	a := run("a.jnl")
	b := run("b.jnl")
	if a != b {
		t.Fatalf("two identical runs differ:\n%s\n---\n%s", a, b)
	}
	want := []string{
		"# d2dctl journal v1 every=100 verbs=monsters;ground",
		">\t0\tmonsters\t",
		">\t60\tstep 60\ttick=60",
		">\t60\tstate\t",
		">\t60\tnpcs\t",
		">\t120\tstep 60\ttick=120",
		"C\t120\t",
		">\t120\tdebug nosuch\terr:unknown verb",
	}
	got := strings.Split(strings.TrimRight(a, "\n"), "\n")
	if len(got) != len(want) {
		t.Fatalf("lines %d want %d:\n%s", len(got), len(want), a)
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) {
			t.Errorf("line %d: %q want prefix %q", i, got[i], want[i])
		}
	}
	if strings.Contains(a, "ping") {
		t.Error("ping recorded")
	}
}

func TestReplyHashIgnoresDumpFrame(t *testing.T) {
	x := &d2dctl.Reply{Lines: []string{`{"v":1,"time":{"frame":120,"game_ms":80,"tick":2},"player":{"x":1}}`}}
	y := &d2dctl.Reply{Lines: []string{`{"v":1,"time":{"frame":7731,"game_ms":80,"tick":2},"player":{"x":1}}`}}
	z := &d2dctl.Reply{Lines: []string{`{"v":1,"time":{"frame":120,"game_ms":80,"tick":3},"player":{"x":1}}`}}
	if d2dctl.ReplyHash(x) != d2dctl.ReplyHash(y) {
		t.Error("frame counted")
	}
	if d2dctl.ReplyHash(x) == d2dctl.ReplyHash(z) {
		t.Error("tick not counted")
	}
	s1 := &d2dctl.Reply{Lines: []string{"screen=ingame cam=30.70,13.70 walking=0 gold=0"}}
	s2 := &d2dctl.Reply{Lines: []string{"screen=ingame cam=30.91,13.82 walking=0 gold=0"}}
	s3 := &d2dctl.Reply{Lines: []string{"screen=ingame cam=30.70,13.70 walking=1 gold=0"}}
	if d2dctl.ReplyHash(s1) != d2dctl.ReplyHash(s2) || d2dctl.ReplyHash(s1) == d2dctl.ReplyHash(s3) {
		t.Error("cam masking")
	}
}

func TestReplyHashMasksStateClock(t *testing.T) {
	old := &d2dctl.Reply{Lines: []string{"screen=ingame cam=1,2 walking=0 gold=0"}}
	a := &d2dctl.Reply{Lines: []string{"screen=ingame cam=1,2 walking=0 gold=0 clock=1200"}}
	b := &d2dctl.Reply{Lines: []string{"screen=ingame cam=1,2 walking=0 gold=0 clock=987654"}}
	mid := &d2dctl.Reply{Lines: []string{"screen=ingame clock=5 cam=1,2 walking=0 gold=0"}}
	if d2dctl.ReplyHash(a) != d2dctl.ReplyHash(old) || d2dctl.ReplyHash(a) != d2dctl.ReplyHash(b) || d2dctl.ReplyHash(mid) != d2dctl.ReplyHash(old) {
		t.Error("clock= not masked")
	}
	if d2dctl.ReplyHash(old) != d2dctl.ReplyHash(&d2dctl.Reply{Lines: []string{"screen=ingame cam=9,9 walking=0 gold=0"}}) {
		t.Error("old reply changed")
	}
	// another verb keeps its clock token
	c1 := &d2dctl.Reply{Lines: []string{"gold=5 clock=1"}}
	c2 := &d2dctl.Reply{Lines: []string{"gold=5 clock=2"}}
	if d2dctl.ReplyHash(c1) == d2dctl.ReplyHash(c2) {
		t.Error("non-state reply masked")
	}
}

// An err reply to hash leaves a comment record in the journal; it is never silent.
func TestJournalHashAbsentIsMarked(t *testing.T) {
	old := d2dctl.CheckpointVerbs
	d2dctl.CheckpointVerbs = []string{"monsters", "hash"}
	t.Cleanup(func() { d2dctl.CheckpointVerbs = old })
	_, c := start(t, fake.Options{})
	path := filepath.Join(t.TempDir(), "a.jnl")
	if err := c.OpenJournal(path, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Step(ctx(), 120); err != nil {
		t.Fatal(err)
	}
	_ = c.CloseJournal()
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "# hash absent at tick 120") {
		t.Fatalf("no marker:\n%s", b)
	}
}

// A checkpoint that dies on the wire leaves a fail record, and a full disk comes back from CloseJournal.
func TestJournalFailedCheckpointAndWriteError(t *testing.T) {
	old := d2dctl.CheckpointVerbs
	d2dctl.CheckpointVerbs = []string{"monsters", "ground"}
	t.Cleanup(func() { d2dctl.CheckpointVerbs = old })
	_, c := start(t, fake.Options{DropAfter: 2}) // the checkpoint's first read is the 2nd command
	path := filepath.Join(t.TempDir(), "a.jnl")
	if err := c.OpenJournal(path, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Step(ctx(), 120); err != nil {
		t.Fatal(err)
	}
	_ = c.CloseJournal()
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "\nC\t120\tfail:") {
		t.Fatalf("no fail record:\n%s", b)
	}

	if _, err := os.Stat("/dev/full"); err != nil || runtime.GOOS != "linux" {
		t.Skip("no /dev/full")
	}
	_, c2 := start(t, fake.Options{})
	if err := c2.OpenJournal("/dev/full", 100); err != nil {
		t.Skip("cannot open /dev/full")
	}
	_, _ = c2.Step(ctx(), 60)
	if err := c2.CloseJournal(); err == nil {
		t.Fatal("write error not returned")
	}
}

// Two "state" lines of a same-seed pair (det raw files, tick 64): they differ only in the sfx queue. The hash masks sfx=
// on screen= lines and nothing else: another token or another verb with sfx= still counts.
func TestReplyHashMasksStateSfx(t *testing.T) {
	const head = "screen=ingame clock=64 save=-1 cam=30.70,13.70 walking=0 gold=0 music=4673 music_old=0 quake=0,0,0,0,0 sfx="
	a := &d2dctl.Reply{Lines: []string{head + "2578:-29:0.01/0.03,2721:0:1.00/1.00"}}
	b := &d2dctl.Reply{Lines: []string{head + "2578:-29:0.01/0.03,2720:0:1.00/1.00"}}
	none := &d2dctl.Reply{Lines: []string{head}}
	if d2dctl.ReplyHash(a) != d2dctl.ReplyHash(b) || d2dctl.ReplyHash(a) != d2dctl.ReplyHash(none) {
		t.Error("sfx= not masked")
	}
	old := &d2dctl.Reply{Lines: []string{strings.Replace(a.Lines[0], "music_old=0", "music_old=4673", 1)}}
	if d2dctl.ReplyHash(a) != d2dctl.ReplyHash(old) {
		t.Error("music_old= not masked")
	}
	m := &d2dctl.Reply{Lines: []string{strings.Replace(a.Lines[0], "music=4673", "music=4674", 1)}}
	if d2dctl.ReplyHash(a) == d2dctl.ReplyHash(m) {
		t.Error("music= masked too")
	}
	o1 := &d2dctl.Reply{Lines: []string{"gold=5 sfx=1:0:1/1"}}
	o2 := &d2dctl.Reply{Lines: []string{"gold=5 sfx=2:0:1/1"}}
	if d2dctl.ReplyHash(o1) == d2dctl.ReplyHash(o2) {
		t.Error("non-state reply masked")
	}
}

// A failed exchange (the server is gone, as at the end of a game) must journal the same text on two different socket
// paths: the error text carries the per-run path, the journal must not.
func TestJournalFailedExchangeHasNoSocketPath(t *testing.T) {
	var lines [2]string
	for i := range lines {
		srv, c := start(t, fake.Options{})
		path := filepath.Join(t.TempDir(), "a.jnl")
		if err := c.OpenJournal(path, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Step(ctx(), 1); err != nil {
			t.Fatal(err)
		}
		srv.Close()
		_, _ = c.Do(ctx(), "state")
		_ = c.CloseJournal()
		b, _ := os.ReadFile(path)
		for _, l := range strings.Split(string(b), "\n") {
			if strings.Contains(l, "\tstate\t") {
				lines[i] = l
			}
		}
	}
	if lines[0] == "" || !strings.Contains(lines[0], "fail:") {
		t.Fatalf("no failed state record: %q", lines[0])
	}
	if strings.Contains(lines[0], ".sock") || strings.Contains(lines[0], "/") && strings.Contains(lines[0], "unix") {
		t.Fatalf("socket path in the journal: %q", lines[0])
	}
	// the call site (last field) is the same code in both runs, so whole lines must agree
	if lines[0] != lines[1] {
		t.Fatalf("two socket paths, two digests:\n%s\n%s", lines[0], lines[1])
	}
}

// Unjournaled exchanges still go over the wire and return their reply, but leave no record (the wall-timed polls of
// d2denv.Proc.WaitInGame).
func TestJournalSkipsUnjournaledContext(t *testing.T) {
	srv, c := start(t, fake.Options{})
	path := filepath.Join(t.TempDir(), "j")
	if err := c.OpenJournal(path, 0); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, _, err := c.State(d2dctl.Unjournaled(ctx())); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := c.State(ctx()); err != nil {
		t.Fatal(err)
	}
	if err := c.CloseJournal(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "\tstate\t"); n != 1 {
		t.Fatalf("want 1 journaled state, got %d:\n%s", n, b)
	}
	if got := len(srv.Lines()); got != 4 {
		t.Fatalf("wire lines %d, want 4", got)
	}
}

// Lean mode skips only the explicit pure reads, keeps every write, unknown verb and checkpoint, and says so in the
// header; the default journal has no mode token.
func TestJournalLeanMode(t *testing.T) {
	if os.Getenv("D2DCTL_JOURNAL_CHAIN") == "1" {
		t.Skip("caller chain")
	}
	old := d2dctl.CheckpointVerbs
	d2dctl.CheckpointVerbs = []string{"monsters", "ground"}
	t.Cleanup(func() { d2dctl.CheckpointVerbs = old })

	run := func(mode, full string) string {
		t.Setenv("D2DCTL_JOURNAL_MODE", mode)
		t.Setenv("D2DCTL_JOURNAL_FULL", full)
		_, c := start(t, fake.Options{})
		path := filepath.Join(t.TempDir(), "j")
		if err := c.OpenJournal(path, 100); err != nil {
			t.Fatal(err)
		}
		_, _ = c.Monsters(ctx())
		_, _ = c.Step(ctx(), 60)
		_, _ = c.Do(ctx(), "debug nosuch") // unknown verb: always recorded
		_, _ = c.Do(ctx(), "debug give x") // write-shaped, not on the list
		_, _ = c.Step(ctx(), 60)           // checkpoint
		if err := c.CloseJournal(); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(path)
		return string(b)
	}
	full := run("", "")
	lean := run("lean", "")
	forced := run("lean", "1")
	if forced != full {
		t.Errorf("D2DCTL_JOURNAL_FULL=1 must give the full journal:\n%s", forced)
	}
	if !strings.HasPrefix(lean, "# d2dctl journal v1 every=100 verbs=monsters;ground mode=lean\n") || strings.Contains(full, "mode=") {
		t.Errorf("headers: lean %q full %q", strings.SplitN(lean, "\n", 2)[0], strings.SplitN(full, "\n", 2)[0])
	}
	if strings.Contains(lean, "\tmonsters\t") || !strings.Contains(full, ">\t0\tmonsters\t") {
		t.Errorf("monsters read must be skipped in lean only:\n%s", lean)
	}
	for _, k := range []string{"step 60", "debug nosuch", "debug give x", "C\t120\t"} {
		if !strings.Contains(lean, k) {
			t.Errorf("lean lost %q:\n%s", k, lean)
		}
	}
	// same non-read records in both
	strip := func(s string) []string {
		var o []string
		for _, l := range strings.Split(s, "\n")[1:] {
			if !strings.Contains(l, "\tmonsters\t") && l != "" {
				o = append(o, l)
			}
		}
		return o
	}
	if strings.Join(strip(full), "\n") != strings.Join(strip(lean), "\n") {
		t.Errorf("lean differs beyond the skipped reads:\n%s\n---\n%s", full, lean)
	}
}

func TestLeanReadList(t *testing.T) {
	for _, c := range []string{"state", "dump player,stats", "debug level", "debug states", "debug presets 3"} {
		if !d2dctl.LeanRead(strings.Fields(c)) {
			t.Errorf("%q should be lean-skipped", c)
		}
	}
	for _, c := range []string{"step 5", "debug states set 1", "debug give x", "debug", "ground take", "cmd move 1 2", "menu choose 1", "mystery", "debug quest list"} {
		if d2dctl.LeanRead(strings.Fields(c)) {
			t.Errorf("%q must be recorded", c)
		}
	}
}

func TestCheckComparable(t *testing.T) {
	d := t.TempDir()
	w := func(n, h string) string {
		p := filepath.Join(d, n)
		_ = os.WriteFile(p, []byte(h+"\n>\t0\tstep 1\ttick=1\n"), 0o644)
		return p
	}
	full1, full2 := w("f1", "# d2dctl journal v1 every=100 verbs=a"), w("f2", "# d2dctl journal v1 every=100 verbs=a")
	lean := w("l", "# d2dctl journal v1 every=100 verbs=a mode=lean")
	if err := d2dctl.CheckComparable(full1, full2); err != nil {
		t.Error(err)
	}
	if err := d2dctl.CheckComparable(full1, lean); err == nil || !strings.Contains(err.Error(), "lean") {
		t.Errorf("lean vs full must be refused: %v", err)
	}
}

// No write verb the scenario runner counts (cmd/d2scenario isWriteVerb) may be lean-skipped, so journalWrites gives the
// same count on a full journal and on its lean form (U for recorded journals: the live check).
func TestLeanKeepsEveryWriteVerb(t *testing.T) {
	for _, c := range []string{"debug act 1", "debug hit 1", "debug merc hire", "debug give x", "debug durability", "debug belt clear",
		"debug unequip", "debug spawn", "debug pin", "debug paygold 5", "debug quest set 1", "debug quest 2 bit 3", "item create x",
		"item equipdirect 1", "item unequipdirect 1", "vault creditgold 5", "vault paygold 5", "debug creditgold 5"} {
		if d2dctl.LeanRead(strings.Fields(c)) {
			t.Errorf("write %q is lean-skipped", c)
		}
	}
}

// With the hash capability in caps, an err reply to hash is a skipped:hash record and no checkpoint hash; without
// the capability it stays the optional verb (marker comment, checkpoint hashed with the absent token).
func TestJournalHashRequiredWhenCapListed(t *testing.T) {
	old := d2dctl.CheckpointVerbs
	d2dctl.CheckpointVerbs = []string{"monsters", "hash"}
	t.Cleanup(func() { d2dctl.CheckpointVerbs = old })
	run := func(caps string) string {
		srv, c := start(t, fake.Options{})
		srv.Fix.Caps = caps
		if _, err := c.Caps(ctx()); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "a.jnl")
		if err := c.OpenJournal(path, 100); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Step(ctx(), 120); err != nil {
			t.Fatal(err)
		}
		_ = c.CloseJournal()
		b, _ := os.ReadFile(path)
		return string(b)
	}
	with := run("item.equip," + d2dctl.CapReadHash)
	if !strings.Contains(with, "\nC\t120\tskipped:hash\n") || strings.Contains(with, "hash absent") {
		t.Fatalf("capability listed, want skipped:hash:\n%s", with)
	}
	without := run("item.equip")
	if strings.Contains(without, "skipped:hash") || !strings.Contains(without, "# hash absent at tick 120") {
		t.Fatalf("capability not listed, want today's optional verb:\n%s", without)
	}
}
