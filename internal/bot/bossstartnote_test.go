package bot

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"d2lod-bot/internal/d2"
)

// syncBuf is a log sink the running bot loop and the test can both touch.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// The board's boss start or refusal is one `boss start` record with the decision inputs; it repeats only when the verdict
// changes, and a chunk without a boss keeps its old line. A melee and a caster build.
func TestBossStartRecord(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			buf := &syncBuf{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil)) // before run: watchSched reads r.e.Log from the loop goroutine
			g.run()
			defer g.finish()
			g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
			q, c := sistersAndariel(t, g.r)
			g.r.bossStartNote("blocked", q.ID, c.ID, "no kit", "old line")
			g.r.bossStartNote("blocked", q.ID, c.ID, "no kit", "old line")
			out := buf.String()
			if n := strings.Count(out, "msg=\"boss start\""); n != 1 {
				t.Fatalf("want one record, got %d:\n%s", n, out)
			}
			for _, k := range []string{"kind=blocked", "why=\"no kit\"", "level=", "healing=", "portals=", "merc=", "word=", "gateLevel=", "gatePotions="} {
				if !strings.Contains(out, k) {
					t.Errorf("record lacks %s:\n%s", k, out)
				}
			}
			if strings.Contains(out, "old line") {
				t.Errorf("old line written beside the record:\n%s", out)
			}
			g.r.bossStartNote("run", q.ID, c.ID, "", "old line")
			if n := strings.Count(buf.String(), "msg=\"boss start\""); n != 2 {
				t.Fatalf("a changed verdict must log again, got %d", n)
			}
		})
	}
}
