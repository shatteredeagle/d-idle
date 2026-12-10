package task_test

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/task"
)

// pickRec records the one Talk the item service steps make; any other action panics on the nil embedded Actions.
type pickRec struct {
	task.Actions
	npc, pick string
}

func (r *pickRec) Talk(_ context.Context, npc, pick string) error {
	r.npc, r.pick = npc, pick
	return nil
}

// The three one-time item rewards are the player's choice (docs/design/imbue-socket-ui-2026-12-07.md): no hand-in step of
// them picks an item itself ("imbue:best" and a bare "sockets" are gone), each carries its choice word.
func TestItemServiceStepsNeverPickAnItem(t *testing.T) {
	want := map[string]string{task.QTools: task.PickImbueChoice, task.QSiege: task.PickSocketsChoice, task.QBetrayal: task.PickPersonalizeChoice}
	for q, pick := range want {
		found := false
		for _, n := range task.Handler(q) {
			if !strings.HasSuffix(n.Step.ID, "/reward") {
				continue
			}
			rec := &pickRec{}
			if err := n.Step.Do(context.Background(), rec); err != nil {
				t.Fatalf("%s: %v", q, err)
			}
			found = true
			if rec.pick != pick || strings.Contains(rec.pick, "best") || rec.pick == "sockets" || rec.pick == "personalize" {
				t.Errorf("%s: the hand-in step picks %q, want %q", q, rec.pick, pick)
			}
		}
		if !found {
			t.Errorf("%s: no reward step", q)
		}
	}
}
