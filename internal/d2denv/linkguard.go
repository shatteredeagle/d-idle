package d2denv

import (
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
)

// The arrival wait for neighbour levels (d2dworld.waitLinked) blocks the bot's own loop for up to LinkWait of env-clock time,
// about 6 to 7 virtual minutes under lockstep. On a seed whose Barracks never links the hero stood still among 9 to 17
// hostiles for that long and died when the wait returned (V logs, docs/research/pal-seed12-deaths-2026-11-30.md).
// linkDanger is asked once per poll: it reads a FRESH snapshot (not the guard's cached one) and ends the wait as soon
// as a hostile is near or life is low, so the bot's fight, safety and potion loops run with a current life value.

const (
	// Config.LinkIdle > 0 ends a wait whose neighbour list has not changed for that long (env-clock time). It ships dark
	// (0 = off): the old comments say a link can take 30 to 100 s on a loaded box, and cutting it could make nav report
	// "no exit" (U); a live Barracks run must show slow-link versus never-link first.
	// DefaultLinkHostileDist is how close (subtiles) a living hostile ends the wait.
	DefaultLinkHostileDist = 20
	// linkLifePct ends the wait when life is at or below this percent of the maximum.
	linkLifePct = 70
	// linkCheckEvery is the env-clock time between two danger snapshots (a snapshot costs a few hundred ms of wall time on the channel).
	linkCheckEvery = time.Second
)

// linkDanger names why the wait must end for this snapshot, or "".
func linkDanger(s *d2.Snapshot, cat combat.Catalog, dist float64) string {
	if s == nil || s.State != d2.StateInGame || s.Player == nil || s.Player.InTown() {
		return ""
	}
	p := s.Player
	if p.MaxLife > 0 && p.Life*100 <= p.MaxLife*linkLifePct {
		return "life low"
	}
	for _, h := range combat.Hostiles(s, combat.HostileCtx{Cat: cat, Diff: p.Difficulty, ClassLvl: p.Level}) {
		if h.Dist <= dist {
			return "hostile near"
		}
	}
	return ""
}

// linkThrottle reports true at most once per linkCheckEvery on the given clock.
func linkThrottle(now func() time.Time) func() bool {
	var last time.Time
	return func() bool {
		if !last.IsZero() && now().Sub(last) < linkCheckEvery {
			return false
		}
		last = now()
		return true
	}
}

// newLinkAbort builds the LinkAbort callback over the reader. Read errors never end the wait.
// now is the env clock (the Pacer's virtual time under lockstep); nil is the wall clock.
func newLinkAbort(r *Reader, cat combat.Catalog, dist float64, now func() time.Time) func() string {
	if now == nil {
		now = time.Now
	}
	due := linkThrottle(now)
	return func() string {
		if !due() {
			return ""
		}
		s, err := r.Snapshot()
		if err != nil {
			return ""
		}
		return linkDanger(s, cat, dist)
	}
}
