package leveler

import (
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// Build drift (owner direction 2026-12-07): a hero stays on its table exactly. Only a skill's required level and its
// prerequisites decide when a point can go in, item +skills change neither, so the base points a hero has spent are
// always a prefix of the table's rows; a point the next row cannot take yet is HELD (unspent), never spent on a later
// row. Drift names the first place where that does not hold; the runner's invariant row build-drift logs it at a
// level-up (internal/bot/invariants.go).

// Drift returns "" when the base skill and stat points of h are what the table's rows say for that many spent points,
// else the first divergence. Held (unspent) points are not drift. h.Skills must hold skill-tree skills only (base
// levels, item bonuses never count); h.Free is not counted as spent (the starting skill).
func (b *Build) Drift(h Have) string {
	if d := b.skillDrift(h); d != "" {
		return d
	}
	return b.statDrift(h)
}

type tableEntry struct {
	skill string
	clvl  int
}

// skillSeq is the table's skill points in the order the planner buys them, quest-tagged points only for the quest
// points the hero holds (the same walk as PlanWhy). A table skill whose prerequisite is not owned yet gets the
// prerequisite first, as the planner buys it (a prerequisite the table does not list, or lists only on a quest point the
// hero has not got yet, takes one level point: Howl for Taunt before the Radament point); the table's own later point
// for that prerequisite is then already paid and is skipped, as PlanWhy counts it owned.
func (b *Build) skillSeq(h Have, questPts int) []tableEntry {
	var seq []tableEntry
	lv := map[string]int{}
	for k, v := range h.Free {
		lv[k] = v
	}
	credit := map[string]int{}
	var buyReqs func(name string, clvl, depth int)
	buyReqs = func(name string, clvl, depth int) {
		if h.Req == nil || depth > 4 {
			return
		}
		for _, rq := range h.Req(name) {
			if lv[rq] > 0 {
				continue
			}
			buyReqs(rq, clvl, depth+1)
			seq = append(seq, tableEntry{rq, clvl})
			lv[rq]++
			credit[rq]++
		}
	}
	for _, r := range b.Rows {
		for _, sp := range r.Skills {
			for i := 0; i < sp.Points; i++ {
				if sp.Quest != "" {
					if questPts <= 0 {
						continue
					}
					questPts--
				}
				if credit[sp.Skill] > 0 {
					credit[sp.Skill]--
					continue
				}
				buyReqs(sp.Skill, r.Clvl, 0)
				seq = append(seq, tableEntry{sp.Skill, r.Clvl})
				lv[sp.Skill]++
			}
		}
	}
	return seq
}

// skillDrift compares the spent points with the table. A quest point reaches the hero when the quest is done, which
// can be after the next row's level came (Den of Evil at clvl 6 with the row at clvl 5): the planner then rightly
// spends that row's point first. So the spent points may follow the table with any number of the held quest points
// counted, from all of them down to none (a point the hero has not got yet cannot be spent); only a spend that fits
// none of those walks is drift, and the line names the first one.
func (b *Build) skillDrift(h Have) string {
	first := ""
	for q := h.QuestPts; q >= 0; q-- {
		d := b.skillDriftWith(h, q)
		if d == "" {
			return ""
		}
		if first == "" {
			first = d
		}
	}
	return first
}

func (b *Build) skillDriftWith(h Have, questPts int) string {
	spent := map[string]int{}
	n := 0
	for k, v := range h.Skills {
		if v -= h.Free[k]; v > 0 {
			spent[k] = v
			n += v
		}
	}
	seq := b.skillSeq(h, questPts)
	want := map[string]int{}
	for i := 0; i < n && i < len(seq); i++ {
		want[seq[i].skill]++
	}
	names := make([]string, 0, len(spent)+len(want))
	for k := range spent {
		names = append(names, k)
	}
	for k := range want {
		if _, ok := spent[k]; !ok {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	var diffs []string
	for _, k := range names {
		if spent[k] != want[k] {
			diffs = append(diffs, fmt.Sprintf("%s %d (table %d)", k, spent[k], want[k]))
		}
	}
	if len(diffs) == 0 && n <= len(seq) {
		return ""
	}
	next := "none (table exhausted)"
	if n < len(seq) {
		next = fmt.Sprintf("clvl %d %s", seq[n].clvl, seq[n].skill)
	}
	if len(diffs) == 0 {
		diffs = append(diffs, fmt.Sprintf("%d points spent, the table has %d", n, len(seq)))
	}
	return fmt.Sprintf("table %s: skills off the first %d table points: %s; next table point %s", b.Name, n, strings.Join(diffs, ", "), next)
}

// statDrift: the stat points spent per attribute stay within the table's first N stat points (N = points spent), or
// within the gear floor (h.Floor) where that is higher.
func (b *Build) statDrift(h Have) string {
	n := 0
	var spent [numAttr]int
	for a := range spent {
		spent[a] = max(0, h.Attr[a]-h.Start[a])
		n += spent[a]
	}
	var cum [numAttr]int
	left := n
rows:
	for _, r := range b.Rows {
		for a := 0; a < numAttr; a++ {
			for i := 0; i < r.Attr[a]; i++ {
				if left == 0 {
					break rows
				}
				cum[a]++
				left--
			}
		}
	}
	var diffs []string
	for a := 0; a < numAttr; a++ {
		if allow := max(cum[a], h.Floor[a]-h.Start[a]); spent[a] > allow {
			diffs = append(diffs, fmt.Sprintf("%s +%d (table %d)", attrNames[a], spent[a], allow))
		}
	}
	if len(diffs) == 0 {
		return ""
	}
	return fmt.Sprintf("table %s: stats off the first %d table points: %s", b.Name, n, strings.Join(diffs, ", "))
}

// DriftFor is Drift for a player read from memory: base skill levels of skill-tree skills only (item +skills and the
// Attack and scroll skills never count), the starting skill free. base is the item-free attributes (nil: panel values).
func DriftFor(db *data.DB, p *d2.Player, base *[4]int, floor [numAttr]int, b *Build) string {
	if db == nil || p == nil || b == nil {
		return ""
	}
	h := HaveFor(db, p, base)
	h.Floor = floor
	if base == nil {
		h.Attr = h.Start // panel values carry gear bonuses: no stat check without the base stat list
	}
	tree := map[string]int{}
	for k, v := range h.Skills {
		if sk := db.SkillByName(k); sk != nil && sk.Page > 0 {
			tree[k] = v
		}
	}
	h.Skills = tree
	return b.Drift(h)
}

// Drift is DriftFor for the hero's own table (configured, class default or free-respec target), "" when there is none.
func (l *Leveler) Drift(p *d2.Player) string {
	if p == nil {
		return ""
	}
	b, err := l.buildFor(p)
	if err != nil {
		return ""
	}
	var base *[4]int
	if a, ok := l.BaseAttrs(p); ok {
		base = &a
	}
	return DriftFor(l.e.Data, p, base, l.floor(p), b)
}
