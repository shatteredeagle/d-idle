package bot

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// The board's boss start or refusal is one `boss start` record with the decision inputs; it repeats only when the verdict
// changes, and a chunk without a boss keeps its old line. A melee and a caster build.
func TestBossStartRecord(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			g.run()
			defer g.finish()
			g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
			buf := &bytes.Buffer{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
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
