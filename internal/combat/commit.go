package combat

import (
	"sort"
	"time"
)

// Target commitment (card engagefix, docs/research/combat-flow-review-2026-12-04.md E3/E4): the fight used to rank from
// scratch on every 60 ms poll, so two monsters at similar distance swapped first place as they shuffled, a kill-first
// shaman behind its pack outranked the Fallen hitting the hero, and a melee click at a blocked target counted as a cast
// for 45 s. The profile block `commit` carries the rules as data; a profile without the block keeps today's ranking.

// CommitParams is the profile block `commit`.
type CommitParams struct {
	StickBonus     float64 `json:"stickBonus"`     // rank bonus of the current target while it is alive, in scope and not demoted
	MinCommitMs    int     `json:"minCommitMs"`    // the current target stays first at least this long (unless dead, demoted or avoided)
	KillFirstReach int     `json:"killFirstReach"` // the kill-first bonus only applies within this many subtiles; 0 = the old rule (melee profiles 8, others none)
	AdjacentDist   float64 `json:"adjacentDist"`   // while a hostile is within this many subtiles, targets beyond it lose the kill-first and elite bonus; 0 = off
	BlockedSwings  int     `json:"blockedSwings"`  // attacks at a target whose life did not fall before it is demoted; 0 = off
	DemoteSec      int     `json:"demoteSec"`      // seconds a demoted target ranks last (requeue instead of the 90 s ignore); 0 = off
}

// maxRequeues is how often one unit is requeued before the old ignore applies.
const maxRequeues = 3

// commitState lives on the Fighter so it survives the short Clear calls of a walk's pack fight.
type commitState struct {
	cur      uint32
	curSince time.Time
	demoted  map[uint32]time.Time
	requeues map[uint32]int
	switches int
	// swings counts the attacks at a unit whose life percentage did not fall. The count has to outlive one Clear call:
	// a pack fight is called again every 2 to 3 s, and a per-call count never reached BlockedSwings (card navstall,
	// docs/probes/nav-stall-2026-12-05.md: 120 s of Zeal at an Afflicted behind a wall, 2 swings per call).
	swings map[uint32]swingMem
}

type swingMem struct{ n, life int }

// swingsAt is the blocked-swing count of a unit that stands at this life percentage (0 once its life has fallen).
func (c *commitState) swingsAt(id uint32, life int) int {
	if m, ok := c.swings[id]; ok && m.life == life {
		return m.n
	}
	return 0
}

// noteSwing adds one attack at a unit and returns the count.
func (c *commitState) noteSwing(id uint32, life int) int {
	if c.swings == nil {
		c.swings = map[uint32]swingMem{}
	}
	n := c.swingsAt(id, life) + 1
	c.swings[id] = swingMem{n: n, life: life}
	return n
}

// RankOpts is the part of the class profile and the fight that RankWith reads.
type RankOpts struct {
	Melee   bool
	Commit  *CommitParams
	Current uint32               // the committed target, 0 = none
	Held    time.Duration        // how long it has been the target
	Demoted map[uint32]time.Time // unit id to the time the demotion ends
	Now     time.Time
}

// RankWith is RankFor with the commitment rules of the profile.
func RankWith(ts []Target, quality int, roll float64, o RankOpts) []Target {
	c := o.Commit
	if c == nil {
		return RankFor(ts, quality, roll, o.Melee)
	}
	out := make([]Target, 0, len(ts))
	adjacent := false
	for _, t := range ts {
		if t.Avoid {
			continue
		}
		out = append(out, t)
		if c.AdjacentDist > 0 && t.Dist <= c.AdjacentDist {
			adjacent = true
		}
	}
	reach := float64(0)
	switch {
	case c.KillFirstReach > 0:
		reach = float64(c.KillFirstReach)
	case o.Melee:
		reach = meleeKillFastReach
	}
	demoted := func(t *Target) bool { return o.Demoted[t.Unit.ID].After(o.Now) }
	score := func(t *Target) float64 {
		s := -t.Dist
		far := adjacent && t.Dist > c.AdjacentDist
		if t.KillFast && !(reach > 0 && t.Dist > reach) && !far {
			s += 3000
		}
		if t.Elite && t.Dist < 25 && !far {
			s += 600
		}
		s += t.Danger * 400
		if t.Dist <= 6 {
			s += 1500
		}
		if o.Current != 0 && t.Unit.ID == o.Current {
			s += c.StickBonus
		}
		if demoted(t) {
			s -= 10000
		}
		return s
	}
	sort.SliceStable(out, func(i, j int) bool {
		si, sj := score(&out[i]), score(&out[j])
		if si != sj {
			return si > sj
		}
		return out[i].Unit.ID < out[j].Unit.ID
	})
	// minimum commit: the current target stays first for MinCommitMs unless something is already on us and it is not
	if o.Current != 0 && c.MinCommitMs > 0 && o.Held < time.Duration(c.MinCommitMs)*time.Millisecond && len(out) > 1 && out[0].Unit.ID != o.Current {
		for i := range out {
			if out[i].Unit.ID == o.Current && !demoted(&out[i]) && (!adjacent || out[i].Dist <= c.AdjacentDist) {
				cur := out[i]
				copy(out[1:i+1], out[:i])
				out[0] = cur
				break
			}
		}
	}
	if quality < 100 && len(out) > 1 && roll*100 >= float64(quality) {
		best := 0
		for i := range out {
			if out[i].Dist < out[best].Dist {
				best = i
			}
		}
		out[0], out[best] = out[best], out[0]
	}
	return out
}

// commitFor returns the profile's commit block (nil = today's rules).
func (f *Fighter) commitFor(pr *Profile) *CommitParams {
	if pr == nil {
		return nil
	}
	return pr.Commit
}

// noteTarget records the chosen target: a change is a switch.
func (f *Fighter) noteTarget(id uint32) {
	if f.commit.cur == id {
		return
	}
	if f.commit.cur != 0 {
		f.commit.switches++
	}
	f.commit.cur, f.commit.curSince = id, f.now()
}

// demote puts the unit last in the ranking for c.DemoteSec; the unit is requeued, not ignored. It reports false when the
// unit was requeued maxRequeues times already (the caller then ignores it as before).
func (f *Fighter) demote(c *CommitParams, tg Target, why string) bool {
	if c == nil || c.DemoteSec <= 0 {
		return false
	}
	if f.commit.demoted == nil {
		f.commit.demoted, f.commit.requeues = map[uint32]time.Time{}, map[uint32]int{}
	}
	id := tg.Unit.ID
	if f.commit.requeues[id] >= maxRequeues {
		return false
	}
	f.commit.requeues[id]++
	f.commit.demoted[id] = f.now().Add(time.Duration(c.DemoteSec) * time.Second)
	if f.commit.cur == id {
		f.commit.cur = 0
	}
	f.info("requeue target", "monster", tg.Name, "id", id, "why", why, "dist", int(tg.Dist), "n", f.commit.requeues[id], "sec", c.DemoteSec)
	return true
}

// ForgetCommit clears the commitment memory (the bot calls it with ForgetIgnored when it changes area).
func (f *Fighter) ForgetCommit() { f.commit = commitState{} }
