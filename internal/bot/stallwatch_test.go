package bot

import (
	"bytes"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

type fakeProbe struct {
	depth   int
	refused int64
}

func (p *fakeProbe) FightDepth() int     { return p.depth }
func (p *fakeProbe) NestRefusals() int64 { return p.refused }

func TestSchedWatchLogsOnlyLateTicks(t *testing.T) {
	var buf bytes.Buffer
	w := &schedWatch{log: slog.New(slog.NewTextHandler(&buf, nil))}
	at := time.Unix(1_000_000, 0)
	for i := 0; i < 40; i++ { // a normal run, with the jitter of a busy box
		at = at.Add(schedTick + 120*time.Millisecond)
		w.Observe(at)
	}
	if buf.Len() != 0 {
		t.Fatalf("a normal run logged: %s", buf.String())
	}
	at = at.Add(schedTick + 3*time.Second)
	w.Observe(at)
	if !strings.Contains(buf.String(), "sched: late tick") || !strings.Contains(buf.String(), "gap=3.25s") {
		t.Fatalf("a 3 s late tick logged %q", buf.String())
	}
}

func TestSchedWatchNestedLineOncePerEpisode(t *testing.T) {
	var buf bytes.Buffer
	p := &fakeProbe{depth: 1}
	w := &schedWatch{log: slog.New(slog.NewTextHandler(&buf, nil)), probe: p}
	at := time.Unix(1_000_000, 0)
	for i := 0; i < 5; i++ {
		at = at.Add(schedTick)
		p.refused++
		w.Observe(at)
	}
	if w.nestSeen != 1 {
		t.Fatalf("lines in one episode = %d, want 1\n%s", w.nestSeen, buf.String())
	}
	p.depth = 0 // the fight ended: a new episode may log again
	at = at.Add(schedTick)
	w.Observe(at)
	p.depth = 1
	p.refused++
	at = at.Add(schedTick)
	w.Observe(at)
	if w.nestSeen != 2 {
		t.Fatalf("lines after a second episode = %d, want 2", w.nestSeen)
	}
}

func TestStallDumpOncePerEpisode(t *testing.T) {
	var buf bytes.Buffer
	dumps := 0
	d := &stallDump{
		log:  slog.New(slog.NewTextHandler(&buf, nil)),
		sink: func(time.Duration) (string, string) { dumps++; return "/x/stall.txt", "bot.step < d2dctl.Verb" },
		info: func() (string, string) { return "Clearing", "Fighting" },
	}
	base := time.Unix(2_000_000, 0)
	tick := base.UnixNano()
	d.Check(0, base)             // no tick yet
	for s := 0; s < 50; s += 5 { // healthy: under the limit
		d.Check(tick, base.Add(time.Duration(s)*time.Second))
	}
	if dumps != 0 {
		t.Fatalf("dumped %d times while under %v", dumps, stallDumpAfter)
	}
	for s := 60; s < 400; s += 10 { // one long episode
		d.Check(tick, base.Add(time.Duration(s)*time.Second))
	}
	if dumps != 1 || !strings.Contains(buf.String(), "stall dump") || !strings.Contains(buf.String(), "/x/stall.txt") {
		t.Fatalf("episode 1: dumps=%d log=%s", dumps, buf.String())
	}
	// a new tick re-arms; a second episode dumps once more, a healthy stretch between does not
	t2 := base.Add(500 * time.Second)
	d.Check(t2.UnixNano(), t2.Add(10*time.Second))
	d.Check(t2.UnixNano(), t2.Add(120*time.Second))
	d.Check(t2.UnixNano(), t2.Add(300*time.Second))
	if dumps != 2 {
		t.Fatalf("episode 2: dumps=%d", dumps)
	}
	// the cap: at most stallDumpMax per run
	for i := 1; i <= 5; i++ {
		ti := base.Add(time.Duration(1000*i) * time.Second)
		d.Check(ti.UnixNano(), ti.Add(2*stallDumpAfter))
	}
	if dumps != stallDumpMax {
		t.Fatalf("cap: dumps=%d want %d", dumps, stallDumpMax)
	}
}

func TestDumpGoroutinesWritesFile(t *testing.T) {
	p, _ := dumpGoroutines(t.TempDir(), time.Unix(3_000_000, 0))
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), "goroutine") {
		t.Fatalf("dump file %q: %v", p, err)
	}
	if p, _ := dumpGoroutines("", time.Now()); p != "" {
		t.Fatal("empty dir must write nothing")
	}
	dump := "goroutine 7 [chan receive]:\nd2lod-bot/internal/d2dctl.(*Client).Do(0x1)\n\t/x.go:1\nd2lod-bot/internal/bot.(*Runner).step(0x1)\n\t/y.go:2\nd2lod-bot/internal/bot.(*Runner).Run(0x1)\n\t/z.go:3\n\ngoroutine 8 [x]:\nmain.f()\n"
	if got := runnerFrames(dump, 6); got != "d2dctl.(*Client).Do < bot.(*Runner).step < bot.(*Runner).Run" {
		t.Fatalf("frames %q", got)
	}
}
