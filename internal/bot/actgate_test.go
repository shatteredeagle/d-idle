package bot

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
)

// The margin model calls Andariel safe at any level here; the act gate data (plandata actgates.json) still caps the word at
// risky below its level, with a reason, for a melee and a caster build.
func TestActGateCapsASafeBossWord(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			g.w.set(func(w *world) { w.level, w.maxL, w.life = 8, 1400, 1400 })
			g.r.SetQuestMargin(func(s *d2.Snapshot, boss, diff string, potions int) (questboard.Hero, *questboard.Encounter, bool) {
				h := questboard.Hero{Class: class.String(), Level: s.Player.Level, MercHired: true, MercAlive: true, Potions: 8}
				if boss == "" {
					return h, nil, true
				}
				return h, &questboard.Encounter{Name: boss, Kind: "boss", Best: 3, Low: 2, Known: true}, true
			})
			g.run()
			defer g.finish()
			g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
			q, c := sistersAndariel(t, g.r)
			rd, ok := g.r.QuestReadiness(q, c)
			if !ok || rd.Word != questboard.ReadyRisky {
				t.Fatalf("word %v ok=%v: %+v", rd.Word, ok, rd)
			}
			found := false
			for _, r := range rd.Reasons {
				found = found || r.Code == "gate_level"
			}
			if !found {
				t.Fatalf("no gate_level reason: %+v", rd.Reasons)
			}
		})
	}
}

func sistersAndariel(t *testing.T, r *Runner) (questboard.Quest, questboard.Chunk) {
	t.Helper()
	x, _ := r.QuestBoard()
	if x == nil {
		t.Fatal("no board")
	}
	rt := r.qbRT()
	q, err := rt.board.Quest("sisters_to_the_slaughter")
	if err != nil {
		t.Fatal(err)
	}
	c, err := q.ChunkByID("andariel")
	if err != nil {
		t.Fatal(err)
	}
	return q, c
}

// A gate that stays unmet logs again whenever the set of short items changes (torso, level, ...) and once more when it is met.
func TestActGateLogsEachChange(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			buf := &bytes.Buffer{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			rt := &boardRT{r: g.r}
			sh := func(codes ...string) []questboard.Reason {
				var out []questboard.Reason
				for _, c := range codes {
					out = append(out, questboard.Reason{Code: c, Text: "x " + c})
				}
				return out
			}
			rt.logGate("q", sh("gate_level", "gate_torso"))
			rt.logGate("q", sh("gate_level", "gate_torso")) // same set: silent
			rt.logGate("q", sh("gate_torso"))
			rt.logGate("q", nil)
			rt.logGate("q", nil)
			if n := strings.Count(buf.String(), "act gate"); n != 3 {
				t.Fatalf("%d lines, want 3:\n%s", n, buf)
			}
			if !strings.Contains(buf.String(), "gate_torso: x gate_torso") || !strings.Contains(buf.String(), "act gate met") {
				t.Fatalf("lines:\n%s", buf)
			}
		})
	}
}
