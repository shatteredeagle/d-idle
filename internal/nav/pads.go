package nav

import (
	"context"
	"math"
	"sort"
	"time"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// teleportPadClasses are the objects.txt rows "Teleport Pad" of the Arcane Sanctuary: all OperateFn 27, click-operated, no
// skill needed (V read FUN_00581bf0, decomp66). Class 192 was seen live (V lab, tools/probes/objectlist.py level 74 seed 11);
// 304, 305 and 306 are the same pad in other platform sets (V run over 40 seeds: 16 of 40 pads are not class 192). The
// sanctuary is platforms over a void; a pad carries the hero to the twin, the other pad of the same class in the same 60 x 60
// subtile room (V run: 800 of 800 groups hold exactly two), which lets the hop pick the pad whose twin lies toward the goal.
var teleportPadClasses = []int{192, 304, 305, 306}

func isPadClass(c int) bool {
	for _, k := range teleportPadClasses {
		if k == c {
			return true
		}
	}
	return false
}

const (
	padJump    = 12.0 // subtiles: a move of the hero this far in one poll is a jump when the twin is not known
	padLand    = 3.0  // the hero lands on the twin or within 2 subtiles of it (V run, decomp66-padspot)
	padRoom    = 60.0 // subtiles: both pads of a pair lie in one room; the ends are 6 to 54 apart (V run)
	padWait    = 4 * time.Second
	padMaxHops = 12
	padReach   = 8.0 // subtiles: the walk ends this near a pad and the clicks do the rest
)

type padRef struct {
	pos   input.Point
	class int
}

// padTwin is the other pad of the same class nearest to p within one room's reach (U: room borders are not read, the 60
// subtile reach stands for them; pairs are unambiguous in 800 of 800 groups).
func padTwin(all []padRef, p padRef) (input.Point, bool) {
	best, bd := input.Point{}, padRoom+1
	for _, q := range all {
		if q.class == p.class && q.pos != p.pos {
			if d := chebyshev(p.pos, q.pos); d < bd {
				best, bd = q.pos, d
			}
		}
	}
	return best, bd <= padRoom
}

func chebyshev(a, b input.Point) float64 {
	return math.Max(math.Abs(float64(a.X-b.X)), math.Abs(float64(a.Y-b.Y)))
}

type padKey struct{ level, x, y int }

// padsUsed marks the pads this game already took (or landed on), so a hop search never goes round in a circle.
func (n *Navigator) usePad(level int, p input.Point) {
	if n.padsUsed == nil {
		n.padsUsed = map[padKey]bool{}
	}
	n.padsUsed[padKey{level, p.X, p.Y}] = true
}

// padApproach is a point the planner reaches in full and that lies within padReach of the pad: the pad itself, else a cell
// of the ring around it (V lab, level 74: a pad cell reads blocked, its neighbours belong to the platform).
func (n *Navigator) padApproach(o *obs, p input.Point) (input.Point, bool) {
	cands := []input.Point{p}
	for _, d := range [][2]int{{4, 0}, {-4, 0}, {0, 4}, {0, -4}, {3, 3}, {-3, 3}, {3, -3}, {-3, -3}, {7, 0}, {-7, 0}, {0, 7}, {0, -7}} {
		cands = append(cands, input.Point{X: p.X + d[0], Y: p.Y + d[1]})
	}
	for _, c := range cands {
		if res, err := n.plan(o.lm, o.pos, c, n.tune().ArriveTolerance, nil, 0); err == nil && !res.partial && len(res.wps) > 0 && dist(res.wps[len(res.wps)-1], p) <= padReach {
			return c, true
		}
	}
	return input.Point{}, false
}

// hopPad walks to the nearest unused pad that can be walked to and stands on it until the hero jumps. It returns true after
// a jump, false when no pad is left or the jump did not come. goal is the point the caller could not reach.
func (n *Navigator) hopPad(ctx context.Context, o *obs, goal input.Point) bool {
	if n.padHops >= padMaxHops {
		return false
	}
	// The snapshot lists only objects near the hero; the level map's presets list the whole level (V: d2dworld levelmap
	// level 74 carries the pads), so the search reaches pads on platforms far from here.
	seen := map[input.Point]bool{}
	var all []padRef
	collect := func(p input.Point, class int) {
		if !seen[p] {
			seen[p] = true
			all = append(all, padRef{p, class})
		}
	}
	for i := range o.snap.Objects {
		if u := &o.snap.Objects[i]; isPadClass(u.Class) {
			collect(input.Point{X: u.X, Y: u.Y}, u.Class)
		}
	}
	if o.lm != nil {
		for _, pr := range o.lm.Presets {
			if pr.Kind == d2map.PresetObject && isPadClass(pr.ID) {
				collect(input.Point{X: pr.Pos.X, Y: pr.Pos.Y}, pr.ID)
			}
		}
	}
	var pads []input.Point
	near := map[input.Point]input.Point{} // pad to the point the walk goes to
	twin := map[input.Point]input.Point{}
	for _, r := range all {
		if n.padsUsed[padKey{o.level, r.pos.X, r.pos.Y}] {
			continue
		}
		if at, ok := n.padApproach(o, r.pos); ok {
			pads = append(pads, r.pos)
			near[r.pos] = at
			if t, ok := padTwin(all, r); ok {
				twin[r.pos] = t
			}
		}
	}
	if len(pads) == 0 {
		if len(seen) > 0 {
			n.log.Info("nav teleport pad: none usable", "level", o.level, "known", len(seen), "used", len(n.padsUsed), "goal", goal)
		}
		return false
	}
	// A pad whose twin is known goes first, nearest twin to the goal first; the rest by distance from the hero.
	sort.SliceStable(pads, func(i, j int) bool {
		ti, oki := twin[pads[i]]
		tj, okj := twin[pads[j]]
		if oki != okj {
			return oki
		}
		if oki {
			if di, dj := dist(ti, goal), dist(tj, goal); di != dj {
				return di < dj
			}
		}
		return dist(o.pos, pads[i]) < dist(o.pos, pads[j])
	})
	pad := pads[0]
	n.usePad(o.level, pad)
	n.padHops++
	at := near[pad]
	n.log.Info("nav teleport pad", "level", o.level, "pad", pad, "goal", goal, "hop", n.padHops, "others", len(pads)-1)
	werr := n.walk(ctx, func(*obs) (input.Point, float64, error) { return at, 1.5, nil }, walkOpts{goal: &at})
	pre := n.posNow() // the jump is measured from here, beside the pad, not from where the hop began
	tw, hasTwin := twin[pad]
	if dist(pre, pad) > padReach {
		if werr == nil { // the walk reached its end and the hero is not at the pad: its last step stood on the pad and jumped
			if cur, err := n.observeWait(ctx); err == nil {
				n.markLanded(cur, all, tw, hasTwin)
			}
			return true
		}
		return false
	}
	end := n.clk.Now().Add(padWait)
	for n.clk.Now().Before(end) && ctx.Err() == nil {
		_ = n.in.ClickWorld(pad)
		n.clk.Sleep(5 * n.tune().Poll())
		cur, err := n.observeWait(ctx)
		if err != nil {
			return false
		}
		landed := hasTwin && dist(cur.pos, tw) <= padLand && dist(pre, tw) > padLand
		if landed || dist(cur.pos, pre) > padJump || cur.level != o.level {
			n.markLanded(cur, all, tw, hasTwin)
			return true
		}
	}
	return false
}

// posNow is the hero's position now (the origin when it cannot be read).
func (n *Navigator) posNow() input.Point {
	if o, err := n.observe(); err == nil {
		return o.pos
	}
	return input.Point{}
}

// markLanded marks the pair of the pad just taken so a hop search never goes back and forth.
func (n *Navigator) markLanded(cur *obs, all []padRef, tw input.Point, hasTwin bool) {
	if hasTwin {
		n.usePad(cur.level, tw)
	}
	// Without a known twin the pad the hero landed beside is its pair: the nearest one within reach (the walk may have
	// carried the hero a few subtiles on after the jump).
	best, bd := input.Point{}, padReach+1
	for _, r := range all {
		if d := dist(cur.pos, r.pos); d < bd {
			best, bd = r.pos, d
		}
	}
	if bd <= padReach {
		n.usePad(cur.level, best)
	}
}
