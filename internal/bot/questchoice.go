package bot

import (
	"context"
	"errors"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
)

// The item choice on the bot side (docs/design/imbue-socket-ui-2026-12-07.md, card C2). The board's Desk asks a
// ChoiceSource for candidates and the spend; the source is the dialog adapter's (talk.Adapter.ChoiceSource) over the town
// and the fork's item service verbs. The reads run on the caller's goroutine; the spend walks and clicks, so it goes
// through the runner loop like a hand-in tap: a one-slot mailbox the loop serves, in town, inside its guard.

// choiceSourcer is what the dialog adapter offers (talk.Adapter).
type choiceSourcer interface {
	ChoiceSource() questboard.ChoiceSource
}

// boardJob is one piece of work the loop runs for the board: the spend of an item reward.
type boardJob struct {
	ctx  context.Context // the caller's bound; a job whose ctx ended is dropped, never served
	name string
	fn   func(ctx context.Context) error
	done chan error
}

// SetChoiceNotify sets the hook of the one push and feed line when an item choice first appears (the Exec option
// OnChoiceWaiting). It is read at call time, so it may be set after the board was built. It runs under the executor lock:
// it must not block.
func (r *Runner) SetChoiceNotify(f func(questboard.ChoiceEvent)) {
	r.qbMu.Lock()
	r.qbChoiceNotify = f
	r.qbMu.Unlock()
}

func (r *Runner) choiceWaiting(ev questboard.ChoiceEvent) {
	r.qbMu.Lock()
	f := r.qbChoiceNotify
	r.qbMu.Unlock()
	if f != nil {
		f(ev)
	}
}

// QuestChoice is DeskConfig.Choice: the item choice source of this hero, nil while the dialog adapter has none.
func (r *Runner) QuestChoice() questboard.ChoiceSource {
	rt := r.qbRT()
	if rt == nil || r.d.Task == nil {
		return nil
	}
	cs, ok := r.d.Task.Dialog.(choiceSourcer)
	if !ok {
		return nil
	}
	inner := cs.ChoiceSource()
	if inner == nil {
		return nil
	}
	return loopChoice{rt: rt, inner: inner}
}

// loopChoice runs Spend on the loop's goroutine; the reads pass through.
type loopChoice struct {
	rt    *boardRT
	inner questboard.ChoiceSource
}

func (l loopChoice) Candidates(service string) (questboard.CandidateList, error) {
	return l.inner.Candidates(service)
}

func (l loopChoice) Reward(service string) (questboard.RewardState, error) {
	return l.inner.Reward(service)
}

// Spend queues the spend for the loop and waits for its answer. The caller's ctx bounds the wait (the desk cancels it when
// the player cancels the choice); the job waits for a tick in town.
func (l loopChoice) Spend(ctx context.Context, service string, item uint32) error {
	job := boardJob{ctx: ctx, name: service, done: make(chan error, 1),
		fn: func(ctx context.Context) error { return l.inner.Spend(ctx, service, item) }}
	select {
	case l.rt.jobs <- job:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-job.done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// boardServeJob runs one waiting job on the loop's goroutine. It reports true when it used the tick. A job stays queued
// while the hero is out in the field: the verb and the walk need a town.
func (r *Runner) boardServeJob(ctx context.Context, snap *d2.Snapshot, c control) bool {
	rt := r.qbRT()
	if rt == nil || snap == nil || snap.Player == nil || !snap.Player.InTown() {
		return false
	}
	select {
	case job := <-rt.jobs:
		if job.ctx.Err() != nil {
			r.e.Log.Info("quest board: reward job dropped (caller gone)", "service", job.name)
			return false
		}
		r.e.Log.Info("quest board: reward job served", "service", job.name)
		var derr error
		ok := r.do(ctx, c, StateResupplying, "Quest: using a reward", 3*time.Minute, "quest reward", func(ctx context.Context) error {
			// The game's refusals (not in range, no such item) are answers, not failures of the loop: the error travels to
			// the desk and the action ends clean.
			derr = job.fn(job.ctx)
			return nil
		})
		if !ok && derr == nil {
			derr = errors.New("the reward spend did not finish")
		}
		rt.mu.Lock()
		rt.snap = nil // the spend changed the item: rebuild the cached world before the next read
		rt.mu.Unlock()
		rt.worldLoop()
		job.done <- derr
		return true
	default:
		return false
	}
}
