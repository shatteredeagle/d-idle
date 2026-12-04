package bot

import (
	"errors"
	"time"

	"d2lod-bot/internal/nav"
)

// failCause is why a step failed, from the TYPE of its error (card navbot; it replaced a match on the text "nav: no
// exit to that level" in Runner.fail, so rewording a message cannot change the retry policy). The strings stay in the
// logs; the cause is what the policy reads.
type failCause int

const (
	causeNone    failCause = iota
	causeOther             // anything not listed below
	causeNoExit            // nav.ErrNoExit: no known way out of the level toward the wanted one
	causeNoPath            // nav.ErrNoPath: a goal on this level cannot be reached (not an empty path)
	causeStuck             // nav.ErrStuck: the walk made no progress
	causeBlocked           // nav.ErrBlockedByObjects: barrels or the like seal the way and could not be broken
	causeFarSide           // nav.ErrFarSideDoor: the gap is a door that belongs to the neighbour level and is shut
)

func (c failCause) String() string {
	switch c {
	case causeNone:
		return "none"
	case causeNoExit:
		return "no_exit"
	case causeNoPath:
		return "no_path"
	case causeStuck:
		return "stuck"
	case causeBlocked:
		return "blocked_by_objects"
	case causeFarSide:
		return "door_far_side"
	}
	return "other"
}

// causeOf classifies err by errors.Is; the most specific sentinel wins (ErrNoExit before ErrNoPath, as a no-exit error
// may wrap the path error that led to it).
func causeOf(err error) failCause {
	switch {
	case err == nil:
		return causeNone
	case errors.Is(err, nav.ErrFarSideDoor):
		return causeFarSide
	case errors.Is(err, nav.ErrBlockedByObjects):
		return causeBlocked
	case errors.Is(err, nav.ErrNoExit):
		return causeNoExit
	case errors.Is(err, nav.ErrStuck):
		return causeStuck
	case errors.Is(err, nav.ErrNoPath) && !errors.Is(err, nav.ErrAlreadyThere):
		return causeNoPath
	}
	return causeOther
}

// failWait is the pause before the next try of a failed step: the short ladder, or at least noExitCoolSec when
// immediate retries cannot find a new link (card navfix).
func (r *Runner) failWait(cause failCause, failures int) time.Duration {
	wait := min(time.Duration(failures)*500*time.Millisecond, 5*time.Second)
	if cause == causeNoExit {
		wait = max(wait, time.Duration(r.e.Tune.Bot.NoExitCoolSec)*time.Second)
	}
	return wait
}
