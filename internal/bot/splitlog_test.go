package bot

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

func TestSplitLines(t *testing.T) {
	g := newRig(t)
	var buf bytes.Buffer
	g.r.e.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	q := &fakeQuests{}
	g.r.d.Task = &TaskDeps{Quests: q}
	p := &d2.Player{Level: 9, Gold: 100, StashGold: 50}
	t0 := time.Unix(1000, 0)
	q.set(task.QDen, task.QuestState{Stage: task.StageDone})
	g.r.pollQuests(p, t0)
	if !strings.Contains(buf.String(), `"id":"den"`) || !strings.Contains(buf.String(), `"pre":true`) {
		t.Fatalf("first poll must log den as pre: %s", buf.String())
	}
	buf.Reset()
	g.r.ob.splits.Tick()
	q.set(task.QTools, task.QuestState{Stage: task.StageDone})
	p.Level = 10
	g.r.pollQuests(p, t0.Add(questPollEvery))
	out := buf.String()
	if !strings.Contains(out, `"msg":"split"`) || !strings.Contains(out, `"id":"smith"`) || !strings.Contains(out, `"pre":false`) || !strings.Contains(out, `"clvl":10`) || !strings.Contains(out, `"gold":150`) || strings.Contains(out, `"id":"den"`) {
		t.Fatalf("second poll: %s", out)
	}
}
