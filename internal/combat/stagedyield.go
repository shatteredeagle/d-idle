package combat

import "errors"

// ErrStagedYield ends a staged boss slice early: the boss runner's retreat line was crossed (card sorcstandoff). It is not a
// failure; the boss adapter maps it to the normal end of a slice and the runner takes its retreat at once.
var ErrStagedYield = errors.New("combat: staged retreat line crossed, the boss runner decides")

// StagedYieldFn answers whether the boss runner wants the slice to end now: lifePct is the hero's life percent, crowd counts
// the living hostiles (the boss left out) within a radius of the hero.
type StagedYieldFn func(lifePct int, crowd func(radius int) int) bool

// SetStagedYield installs the boss runner's retreat line for a staged fight; nil removes it. It only acts while SetStaged is on
// and knob boss.behaviour is on, the same switches the staged safety ladder reads. Safe from any goroutine.
func (f *Fighter) SetStagedYield(fn StagedYieldFn) {
	if fn == nil {
		f.stagedYield.Store(nil)
		return
	}
	f.stagedYield.Store(&fn)
}

// stagedYieldNow asks the installed line with the hostiles of this tick.
func (f *Fighter) stagedYieldNow(lifePct int, hs []Target) bool {
	fp := f.stagedYield.Load()
	if fp == nil || f.stagedLine.Load() <= 0 || f.e.Tune.Boss.Behaviour == 0 {
		return false
	}
	return (*fp)(lifePct, func(radius int) int { return crowdNoBoss(hs, float64(radius)) })
}

// crowdNoBoss counts the hostiles within radius that are not a boss (the encounter's crowd line counts the adds, not her).
func crowdNoBoss(hs []Target, radius float64) int {
	n := 0
	for _, h := range hs {
		if h.Dist <= radius && !h.Boss {
			n++
		}
	}
	return n
}
