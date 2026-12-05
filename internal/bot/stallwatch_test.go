package bot

import (
	"bytes"
	"log/slog"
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
