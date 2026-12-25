package bot

import (
	"encoding/json"
	"os"
	"sort"
	"strconv"
	"strings"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
)

// Lifetime counters for the "minute" line. observer.kills counts since the bot process started; the minute line's
// `kills` is a per-character running total that also survives bot restarts: it is kept in a small file next to the
// death log and reloaded when the character name matches (a new character starts at 0). Game restarts never reset
// the observer, so within one bot process the total only grows.

type counterFile struct {
	Name  string `json:"name"`
	Kills int64  `json:"kills"`
}

func (r *Runner) counterPath() string {
	p := r.cfg.DeathLogPath
	if p == "" {
		return ""
	}
	return strings.TrimSuffix(p, ".json") + ".counters.json"
}

// lifetimeKills returns the per-character kill total and persists it. Caller holds obMu.
func (r *Runner) lifetimeKills(name string) int64 {
	o := &r.ob
	if !o.cInit || o.cName != name {
		o.cBase, o.cMark = 0, 0
		if o.cInit { // the character changed mid-run: earlier kills belonged to the old one
			o.cMark = o.kills
		}
		o.cInit, o.cName = true, name
		if path := r.counterPath(); path != "" {
			if b, err := os.ReadFile(path); err == nil {
				var c counterFile
				if json.Unmarshal(b, &c) == nil && c.Name == name {
					o.cBase = c.Kills
				}
			}
		}
	}
	total := o.cBase + int64(o.kills-o.cMark)
	if path := r.counterPath(); path != "" && total != o.cSaved {
		if b, err := json.Marshal(counterFile{Name: name, Kills: total}); err == nil && os.WriteFile(path, b, 0o644) == nil {
			o.cSaved = total
		}
	}
	return total
}

// refusalTally turns the explain ring's per-reason refusal counts (explain.go; they restart when a refusal changes or
// is pruned) into cumulative totals for the minute line, so a per-hour rate is the difference of two lines. Counts
// that happen and vanish inside one minute are missed, so the totals are a lower bound (U, not checked live).
type refusalTally struct {
	seen  map[string]refusalSeen // last ring state per ring key
	total map[string]int         // cumulative by ring key ("step:<need>", "hold:<need>")
}

type refusalSeen struct {
	code  string
	need  string
	count int
}

// update folds the ring into the totals. Same key and same reason with a count that did not drop adds the difference;
// anything else is a new refusal run and adds its whole count.
func (t *refusalTally) update(refs map[string]*ExplainRefusal) {
	if t.seen == nil {
		t.seen, t.total = map[string]refusalSeen{}, map[string]int{}
	}
	for k, e := range refs {
		if !strings.HasPrefix(k, "step:") && !strings.HasPrefix(k, "hold:") {
			continue
		}
		prev, ok := t.seen[k]
		add := e.Count
		if ok && prev.code == e.Code && prev.need == e.Need && e.Count >= prev.count {
			add = e.Count - prev.count
		}
		t.seen[k] = refusalSeen{code: e.Code, need: e.Need, count: e.Count}
		if add > 0 {
			t.total[k] += add
		}
	}
}

// minuteKV is "refusedStep", "refusedHold" (cumulative sums) and "refusedBy" (sorted "step:<need>:n,hold:<need>:n", no spaces or equals so slog never quotes it),
// nothing before the first refusal so a quiet line is unchanged.
func (t *refusalTally) minuteKV() []any {
	if len(t.total) == 0 {
		return nil
	}
	keys := make([]string, 0, len(t.total))
	step, hold := 0, 0
	for k, n := range t.total {
		keys = append(keys, k)
		if strings.HasPrefix(k, "step:") {
			step += n
		} else {
			hold += n
		}
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + ":" + strconv.Itoa(t.total[k])
	}
	return []any{"refusedStep", step, "refusedHold", hold, "refusedBy", strings.Join(parts, ",")}
}

// weaponStater is the optional part of a Fighter that classifies the worn weapon (combat.Fighter.WeaponState).
type weaponStater interface {
	WeaponState(snap *d2.Snapshot) combat.WeaponState
}

// escapeCounter is the optional part of a Fighter that counts "escape blocked" notes since the process started. No
// Fighter has it yet (the counter belongs in internal/combat/escapelog.go, hero lane); the minute line shows
// "escBlocked" as soon as one does.
type escapeCounter interface{ EscapeBlockedTotal() int }

// weaponKV is "weapon" and "ammo" for the minute line (UNKNOWN when the Fighter cannot say, never a guess).
func (r *Runner) weaponKV(s *d2.Snapshot) []any {
	ws := combat.WeaponState{Kind: combat.WeaponUnknown}
	if w, ok := r.d.Fighter.(weaponStater); ok {
		ws = w.WeaponState(s)
	}
	return []any{"weapon", ws.Kind, "ammo", ws.AmmoText()}
}

// refusalKV adds the refusal totals and the escape-blocked total to the minute line. Caller holds obMu.
func (r *Runner) refusalKV() []any {
	x := &r.explain
	x.mu.Lock()
	r.ob.refTally.update(x.refs)
	x.mu.Unlock()
	kv := r.ob.refTally.minuteKV()
	if c, ok := r.d.Fighter.(escapeCounter); ok {
		kv = append(kv, "escBlocked", c.EscapeBlockedTotal())
	}
	return kv
}
