package bot

import (
	"context"
	"errors"
	"testing"
	"time"

	"d2lod-bot/internal/questboard"
)

type stubChoice struct {
	questboard.ChoiceSource
	spent []uint32
	err   error
}

func (s *stubChoice) Spend(_ context.Context, _ string, item uint32) error {
	s.spent = append(s.spent, item)
	return s.err
}

// Spend does not run on the caller's goroutine: it waits in the loop's mailbox until the loop serves it, and returns the
// loop's answer (a typed refusal stays typed).
func TestLoopChoiceSpendRunsWhenTheLoopServesIt(t *testing.T) {
	rt := &boardRT{jobs: make(chan boardJob, 4)}
	inner := &stubChoice{err: questboard.SpendError{Code: "not_in_range"}}
	lc := loopChoice{rt: rt, inner: inner}
	got := make(chan error, 1)
	go func() { got <- lc.Spend(context.Background(), "imbue", 7) }()
	var job boardJob
	select {
	case job = <-rt.jobs:
	case <-time.After(2 * time.Second):
		t.Fatal("the spend never reached the mailbox")
	}
	if len(inner.spent) != 0 {
		t.Fatal("the spend ran before the loop served it")
	}
	job.done <- job.fn(job.ctx)
	var se questboard.SpendError
	if err := <-got; !errors.As(err, &se) || se.Code != "not_in_range" || len(inner.spent) != 1 || inner.spent[0] != 7 {
		t.Fatalf("err %v spent %v", err, inner.spent)
	}
}

// A cancelled choice leaves the mailbox: the caller returns at once and the loop drops the job.
func TestLoopChoiceSpendCancel(t *testing.T) {
	rt := &boardRT{jobs: make(chan boardJob, 4)}
	lc := loopChoice{rt: rt, inner: &stubChoice{}}
	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan error, 1)
	go func() { got <- lc.Spend(ctx, "sockets", 3) }()
	job := <-rt.jobs
	cancel()
	if err := <-got; !errors.Is(err, context.Canceled) || job.ctx.Err() == nil {
		t.Fatalf("err %v jobctx %v", err, job.ctx.Err())
	}
}

// The notify hook is read at call time, once set; without it a new choice is silent and safe.
func TestChoiceWaitingHook(t *testing.T) {
	r := &Runner{}
	r.choiceWaiting(questboard.ChoiceEvent{}) // no hook: nothing happens
	var got []questboard.ChoiceEvent
	r.SetChoiceNotify(func(ev questboard.ChoiceEvent) { got = append(got, ev) })
	r.choiceWaiting(questboard.ChoiceEvent{Event: questboard.EventChoiceWaiting, Quest: "tools_of_the_trade", Service: "imbue"})
	if len(got) != 1 || got[0].Quest != "tools_of_the_trade" {
		t.Fatalf("%+v", got)
	}
}
