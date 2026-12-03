package bot

import (
	"bytes"
	"context"
	"errors"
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

type fakeSaver struct {
	calls int
	err   error
}

func (f *fakeSaver) Save(context.Context) error { f.calls++; return f.err }

// splitSaveRun fires the "smith" split (not pre) with the given saver and knob and returns the log. The second class
// stands in for another build: nothing in the path reads the class.
func splitSaveRun(t *testing.T, class d2.Class, sv Saver, knob int) string {
	t.Helper()
	g := newRig(t)
	var buf bytes.Buffer
	g.r.e.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	g.r.e.Tune.Bot.SaveAtSplit = knob
	g.r.d.Saver = sv
	q := &fakeQuests{}
	g.r.d.Task = &TaskDeps{Quests: q}
	p := &d2.Player{Level: 9, Class: class}
	t0 := time.Unix(1000, 0)
	q.set(task.QDen, task.QuestState{Stage: task.StageDone})
	g.r.pollQuests(p, t0)
	buf.Reset()
	q.set(task.QTools, task.QuestState{Stage: task.StageDone})
	g.r.pollQuests(p, t0.Add(questPollEvery))
	return buf.String()
}

func TestSplitSave(t *testing.T) {
	for _, class := range []d2.Class{0, 1} {
		ok := &fakeSaver{}
		out := splitSaveRun(t, class, ok, 1)
		if ok.calls != 1 || !strings.Contains(out, `"saved":true`) || !strings.Contains(out, "split save ok") {
			t.Errorf("class %d: calls %d: %s", class, ok.calls, out)
		}
		bad := &fakeSaver{err: errors.New("err not in a game")}
		out = splitSaveRun(t, class, bad, 1)
		if bad.calls != 1 || !strings.Contains(out, `"saved":false`) || !strings.Contains(out, "split save failed") {
			t.Errorf("class %d failing saver: %s", class, out)
		}
	}
	off := &fakeSaver{}
	if out := splitSaveRun(t, 0, off, 0); off.calls != 0 || !strings.Contains(out, `"saved":false`) {
		t.Errorf("knob 0 must not save: %d %s", off.calls, out)
	}
	if out := splitSaveRun(t, 0, nil, 1); !strings.Contains(out, "no d2d control channel") || !strings.Contains(out, `"saved":false`) {
		t.Errorf("nil saver: %s", out)
	}
	// A pre split (earned save) is not this run's moment: no save.
	pre := &fakeSaver{}
	g := newRig(t)
	g.r.d.Saver = pre
	q := &fakeQuests{}
	g.r.d.Task = &TaskDeps{Quests: q}
	q.set(task.QDen, task.QuestState{Stage: task.StageDone})
	g.r.pollQuests(&d2.Player{Level: 9}, time.Unix(1000, 0))
	if pre.calls != 0 {
		t.Errorf("pre split saved %d times", pre.calls)
	}
}
