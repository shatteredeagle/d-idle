// Package reach is the offline reachability check (card reachtest): for a build table it computes max life, mana and
// the four stats at every character level from the class table and the table's stat rows (item bonuses ignored), and
// checks that each life floor the planner declares for a road is met by the level at which the plan first needs it.
// Why: the SoloLeveling Sorceress table held 51 max life at clvl 12 while the underground_passage road refuses a caster
// under 100, so the bot refused the road 1412 times (docs/probes/sorc-b-slow-2026-12-08.md). That is arithmetic.
package reach

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/admit"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/plandata"
)

//go:embed charstats.json
var charstatsJSON []byte

// MarginLevels is how many character levels late a floor may be met and still pass: 0, the plan wants the floor on the
// level its road opens (U: judgment, the admission rows are themselves U).
const MarginLevels = 0

// MaxClvl is how far the curve is scanned.
const MaxClvl = 99

// Class is one class row of charstats.json (gains in quarter points, as charstats.txt). Everything except StartLife and
// StartMana is generated from the extracted charstats.txt (V, gen.go); the start pools are S (Sorceress V).
type Class struct {
	StartLife     int `json:"startLife"`
	StartMana     int `json:"startMana"`
	LifePerLevel  int `json:"lifePerLevel"`
	LifePerVit    int `json:"lifePerVit"`
	ManaPerLevel  int `json:"manaPerLevel"`
	ManaPerEnergy int `json:"manaPerEnergy"`
	StatPerLevel  int `json:"statPerLevel"`
}

// Tables is charstats.json.
type Tables struct {
	Classes   map[string]Class  `json:"classes"`
	BaseStats map[string][4]int `json:"baseStats"` // str, dex, vit, ene
}

// LoadTables reads the embedded class table (strict).
func LoadTables() (*Tables, error) {
	dec := json.NewDecoder(bytes.NewReader(charstatsJSON))
	dec.DisallowUnknownFields()
	var raw struct {
		Tables
		Comment string `json:"_comment"`
	}
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("reach: charstats.json: %w", err)
	}
	return &raw.Tables, nil
}

// Stats is the hero at one character level.
type Stats struct {
	Clvl               int
	Str, Dex, Vit, Ene int
	Life, Mana         int
	Spent              int  // stat points put in
	Held               int  // stat points earned but not spent
	TableEnded         bool // the level is past the table's last row
}

// Curve computes Stats for clvl 1..maxClvl. A row's points are spent only once the hero has earned them (StatPerLevel
// per level above 1); a point the next row cannot take yet is HELD and goes in with it, never skipped (the same walk as
// statDrift in internal/leveler/drift.go, V by reading). After the last row nothing is spent (U: the planner's own
// auto-allocation is not modelled).
func (t *Tables) Curve(b *leveler.Build, maxClvl int) ([]Stats, error) {
	class := strings.ToLower(b.Class)
	c, ok := t.Classes[class]
	if !ok {
		return nil, fmt.Errorf("reach: no class row for %q (table %s)", b.Class, b.Name)
	}
	base, ok := t.BaseStats[class]
	if !ok {
		return nil, fmt.Errorf("reach: no base stats for class %q (table %s)", b.Class, b.Name)
	}
	lastRow := 0
	if n := len(b.Rows); n > 0 {
		lastRow = b.Rows[n-1].Clvl
	}
	out := make([]Stats, 0, maxClvl)
	for lv := 1; lv <= maxClvl; lv++ {
		earned := (lv - 1) * c.StatPerLevel
		avail := 0
		for _, r := range b.Rows {
			if r.Clvl <= lv {
				for _, a := range r.Attr {
					avail += a
				}
			}
		}
		n := min(avail, earned)
		var add [4]int
		left := n
	rows:
		for _, r := range b.Rows {
			for a := 0; a < 4; a++ {
				take := min(r.Attr[a], left)
				add[a] += take
				left -= take
				if left == 0 {
					break rows
				}
			}
		}
		s := Stats{Clvl: lv, Str: base[0] + add[0], Dex: base[1] + add[1], Vit: base[2] + add[2], Ene: base[3] + add[3],
			Spent: n, Held: earned - n, TableEnded: lv > lastRow}
		s.Life = c.StartLife + ((lv-1)*c.LifePerLevel+add[2]*c.LifePerVit)/4
		s.Mana = c.StartMana + ((lv-1)*c.ManaPerLevel+add[3]*c.ManaPerEnergy)/4
		out = append(out, s)
	}
	return out, nil
}

// Requirement is one declared floor: a max life the plan needs when it first uses Source at WantClvl.
type Requirement struct {
	Source    string // "admission road underground_passage (caster)"
	Table     string // "" = every table of the archetype; else only this table
	Archetype string
	WantClvl  int
	MinLife   int
}

// Requirements lists the life floors of the planner's data: the admission roads (minLevel is the level the road opens,
// V admission.json) and the Act 2 plan slices (entry level, act2plan.json, for the class's own plan table). Mana floors
// are declared nowhere in the plan data (V: only minMaxLife exists in admission.json and act2plan.json).
func Requirements(rows admit.Rows, a2 *plandata.Act2Plan) []Requirement {
	var out []Requirement
	for _, r := range rows.Roads {
		for arch, life := range r.MinMaxLife {
			if life > 0 {
				out = append(out, Requirement{Source: fmt.Sprintf("admission road %s (%s)", r.ID, arch), Archetype: arch, WantClvl: r.MinLevel[arch], MinLife: life})
			}
		}
	}
	for k, cl := range a2.Classes {
		for _, s := range cl.Slices {
			if s.MinMaxLife > 0 {
				out = append(out, Requirement{Source: fmt.Sprintf("act2 plan %s slice %s", k, s.ID), Table: cl.Build, Archetype: cl.Archetype, WantClvl: s.Entry, MinLife: s.MinMaxLife})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Source < out[j].Source })
	return out
}

// Statuses of a check.
const (
	OK      = "OK"
	Fail    = "FAIL"
	Unknown = "UNKNOWN"
)

// Result is one table against one requirement.
type Result struct {
	Table, Class string
	Req          Requirement
	FirstMet     int // 0 = never within MaxClvl
	LifeAtWant   int
	Status       string
	Msg          string
}

// Check runs the requirements that apply to the table (its class's archetype; a slice row names its own table).
// archetypes maps class name to archetype; an unknown class is an error naming it. A floor not met by the wanted level
// is FAIL when the table still allocates stats then, UNKNOWN when the table's rows have ended (later spending is the
// auto-allocator's, not modelled).
func (t *Tables) Check(b *leveler.Build, reqs []Requirement, archetypes map[string]string) ([]Result, error) {
	arch, ok := archetypes[strings.ToLower(b.Class)]
	if !ok {
		return nil, fmt.Errorf("reach: no archetype for class %q (table %s)", b.Class, b.Name)
	}
	curve, err := t.Curve(b, MaxClvl)
	if err != nil {
		return nil, err
	}
	var out []Result
	for _, rq := range reqs {
		if rq.Archetype != arch || (rq.Table != "" && rq.Table != b.Name) {
			continue
		}
		r := Result{Table: b.Name, Class: b.Class, Req: rq}
		for _, s := range curve {
			if s.Life >= rq.MinLife {
				r.FirstMet = s.Clvl
				break
			}
		}
		at := min(max(rq.WantClvl, 1), len(curve)) - 1
		r.LifeAtWant = curve[at].Life
		switch {
		case r.FirstMet > 0 && r.FirstMet <= rq.WantClvl+MarginLevels:
			r.Status = OK
		case curve[at].TableEnded:
			r.Status = Unknown
			r.Msg = "table rows end before the plan wants it; the planner's later stat spending is not modelled"
		default:
			r.Status = Fail
		}
		out = append(out, r)
	}
	return out, nil
}

// Key identifies a result in the known-flags baseline: table and source.
func (r Result) Key() string { return r.Table + "|" + r.Req.Source }

// Line is the one-line report of a result.
func (r Result) Line() string {
	met := "never"
	if r.FirstMet > 0 {
		met = fmt.Sprintf("clvl %d", r.FirstMet)
	}
	s := fmt.Sprintf("%-7s table %s: %s needs max life %d by clvl %d (margin %d levels): first met %s, life at clvl %d = %d",
		r.Status, r.Table, r.Req.Source, r.Req.MinLife, r.Req.WantClvl, MarginLevels, met, r.Req.WantClvl, r.LifeAtWant)
	if r.Msg != "" {
		s += " [" + r.Msg + "]"
	}
	return s
}

// Archetypes maps class name to archetype from act2plan.json (the one data place that names it per class).
func Archetypes(a2 *plandata.Act2Plan) map[string]string {
	m := map[string]string{}
	for k, c := range a2.Classes {
		m[strings.ToLower(k)] = c.Archetype
	}
	return m
}

// CheckAll loads every table the leveler knows and checks it.
func CheckAll() ([]Result, error) {
	t, err := LoadTables()
	if err != nil {
		return nil, err
	}
	rows, err := admit.Load()
	if err != nil {
		return nil, err
	}
	a2, err := plandata.LoadAct2Plan()
	if err != nil {
		return nil, err
	}
	reqs := Requirements(rows, a2)
	arch := Archetypes(a2)
	var out []Result
	for _, name := range leveler.TableNames() {
		b, err := leveler.LoadBuild(name, "")
		if err != nil {
			return nil, fmt.Errorf("reach: table %s: %w", name, err)
		}
		rs, err := t.Check(b, reqs, arch)
		if err != nil {
			return nil, err
		}
		out = append(out, rs...)
	}
	return out, nil
}
