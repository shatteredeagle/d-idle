package questboard

import (
	"context"
	"strings"
	"testing"
)

// staleBlock models the task executor's block of a group: once set, every slice of the chunk fails with the old reason
// until Unpark lifts it (internal/task Executor.Unpark through the bot's boardActions).
type staleBlock struct {
	*Fake
	why      string
	unparked []string
}

func (s *staleBlock) Unpark(q Quest, c Chunk) {
	s.unparked = append(s.unparked, ChunkKey(q.ID, c.ID))
	s.why = ""
}

func (s *staleBlock) step(ctx context.Context, q Quest, c Chunk) StepResult {
	if s.why != "" {
		return StepResult{Outcome: StepFailed, Why: s.why}
	}
	return s.Fake.Step(ctx, q, c)
}

// A Stop then a Start of a chunk the executor parked is a fresh try: the Start lifts the executor's block, so the first
// slice runs the chunk instead of parking it again with the old reason (V earned Paladin seed 2602, job
// 20261207-025828-37a37b-47b8c1: eight Start taps on Andariel each re-parked within a second, nothing ran).
func TestStopStartLiftsExecutorBlock(t *testing.T) {
	const stale = "needs_attention: quest.den/to-den: no progress: quest.den/to-den ran 12 times with nothing after it"
	for _, class := range smClasses {
		for _, sm := range []bool{true, false} {
			t.Run(class, func(t *testing.T) {
				r := parkRig(t, class, sm)
				sb := &staleBlock{Fake: r.f, why: stale}
				r.x.act = sb
				if err := r.x.Cancel(den, clr); err != nil {
					t.Fatal(err)
				}
				if len(sb.unparked) != 0 {
					t.Fatalf("sm=%v: a Stop alone lifted the block: %v", sm, sb.unparked)
				}
				if err := r.x.Accept(den, clr); err != nil {
					t.Fatalf("sm=%v: Start after Stop: %v", sm, err)
				}
				if len(sb.unparked) == 0 || sb.unparked[len(sb.unparked)-1] != ChunkKey(den, clr) {
					t.Fatalf("sm=%v: the Start did not lift the executor's block: %v", sm, sb.unparked)
				}
				for i := 0; i < 3; i++ {
					if _, err := r.x.Tick(context.Background(), sb.step); err != nil {
						t.Fatal(err)
					}
				}
				if d := r.next(); d.Kind == DecBlocked && strings.Contains(d.Why, "ran 12 times") {
					t.Fatalf("sm=%v: parked again with the stale reason: %+v", sm, d)
				}
				if r.f.Count("step "+ChunkKey(den, clr)) == 0 {
					t.Fatalf("sm=%v: no slice ran after the Start: %v", sm, r.f.Calls)
				}
			})
		}
	}
}

// Without the fix the same Stop and Start parks again: the contrast that pins what the test above guards.
func TestStopStartStaleBlockParksWithoutUnpark(t *testing.T) {
	const stale = "needs_attention: no progress: ran 12 times with nothing after it"
	r := parkRig(t, "Paladin", true)
	sb := &staleBlock{Fake: r.f, why: stale}
	r.x.act = r.f // no unparker: the executor's block stays
	if err := r.x.Cancel(den, clr); err != nil {
		t.Fatal(err)
	}
	if err := r.x.Accept(den, clr); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := r.x.Tick(context.Background(), sb.step); err != nil {
			t.Fatal(err)
		}
	}
	if d := r.next(); d.Kind != DecBlocked || !strings.Contains(d.Why, "ran 12 times") {
		t.Fatalf("the stale block no longer parks without an unparker (model drifted): %+v", d)
	}
}
