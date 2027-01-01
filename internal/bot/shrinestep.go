package bot

import (
	"context"
	"math"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// shrineTries is how many times one shrine or well is walked to; an object with mode > 0 is used or opened (V docs/act2.md: opened objects read 2) and is skipped; mode 0 and the snapshot's -1 (unknown, V: all 1513 logged 'shrine seen' lines) stay candidates, a click
// that took nothing is not repeated forever.
const shrineTries = 2

// shrinePick is the nearest shrine or well within the table's reach that the rules want now: objs are the snapshot's
// objects, name gives the lower-case objects.txt name of a class ("" unknown), tries counts earlier walks by unit id.
// kind is the rule kind that made it worth taking. An unknown class or a table error is an error.
func shrinePick(objs []d2.Unit, name func(class int) string, tries map[uint32]int, hero input.Point, need ShrineNeed) (u d2.Unit, kind string, ok bool, err error) {
	t, err := loadShrineTable()
	if err != nil {
		return d2.Unit{}, "", false, err
	}
	best := math.MaxFloat64
	for _, o := range objs {
		kinds := t.KindsByObjectName[strings.ToLower(name(o.Class))]
		if len(kinds) == 0 || o.Mode > 0 || tries[o.ID] >= shrineTries {
			continue
		}
		d := math.Hypot(float64(o.X-hero.X), float64(o.Y-hero.Y))
		if d > float64(t.Reach) || d >= best {
			continue
		}
		for _, k := range kinds {
			want, werr := ShrineWanted(k, need)
			if werr != nil {
				return d2.Unit{}, "", false, werr
			}
			if want {
				u, kind, best, ok = o, k, d, true
				break
			}
		}
	}
	return u, kind, ok, nil
}

// shrineStep walks to a wanted shrine or well met on the sweep and uses it (card wiring, TASK-2028). It runs only in the
// field with no hostile in reach, after the loot pass; it reports whether it acted. Every first sight and every use is
// one log line, so the lab can count shrines per game.
func (r *Runner) shrineStep(ctx context.Context, radius int) bool {
	s := r.latest()
	if s == nil || s.Player == nil || s.Player.InTown() || r.e.Data == nil || r.d.Mover == nil || r.e.In == nil || ctx.Err() != nil {
		return false
	}
	name := func(class int) string {
		if o := r.e.Data.ObjectByID(class); o != nil {
			return o.Name
		}
		return ""
	}
	l := &r.loop
	for _, o := range s.Objects {
		if n := strings.ToLower(name(o.Class)); n == "well" || strings.Contains(n, "shrine") {
			if l.shrineSeen == nil {
				l.shrineSeen = map[uint32]bool{}
			}
			if !l.shrineSeen[o.ID] {
				l.shrineSeen[o.ID] = true
				r.e.Log.Info("shrine seen", "object", n, "class", o.Class, "area", s.Player.Area, "mode", o.Mode, "seenThisGame", len(l.shrineSeen))
			}
		}
	}
	if r.hostileNear(s, max(radius, 30)) > 0 {
		return false // nothing is taken with monsters about, a boss least of all
	}
	p := s.Player
	need := ShrineNeed{Class: p.Class, Level: p.Level, LifePct: p.LifePct(), ManaPct: pctOf(p.Mana, p.MaxMana)}
	u, kind, ok, err := shrinePick(s.Objects, name, l.shrineTries, input.Point{X: p.X, Y: p.Y}, need)
	if err != nil {
		r.e.Log.Warn("shrine: rule error", "err", err)
		return false
	}
	if !ok {
		return false
	}
	if l.shrineTries == nil {
		l.shrineTries = map[uint32]int{}
	}
	l.shrineTries[u.ID]++
	to := input.Point{X: u.X, Y: u.Y}
	if err := r.d.Mover.GoTo(ctx, to); err != nil && ctx.Err() == nil {
		r.e.Log.Info("shrine: walk failed", "kind", kind, "err", err)
		return true
	}
	if err := r.e.In.Interact(input.Target{Type: d2.TypeObject, ID: u.ID, Pos: to}); err != nil {
		r.e.Log.Info("shrine: interact failed", "kind", kind, "err", err)
		return true
	}
	l.shrineUsed++
	r.e.Log.Info("shrine used", "kind", kind, "life", need.LifePct, "mana", need.ManaPct, "area", p.Area, "usedThisGame", l.shrineUsed)
	return true
}

func pctOf(v, max int) int {
	if max <= 0 {
		return 100
	}
	return v * 100 / max
}
