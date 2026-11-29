package lootrules

import (
	"fmt"
	"sort"
	"strings"
)

// The player's loot filter (docs/lootrules.md "Scope vault", docs/design/vault-tabs-2026-11-28.md section 8). It is the
// door of the main vault tab: a rule set of scope `vault` compiled from a small editor object, run by the same engine.

// PlaceVault is the scope the main-tab door asks (ground units only; the adapter fills an Item with Place vault).
const PlaceVault = "vault"

// FilterVersion is the version of the editor object.
const FilterVersion = 1

// Limits of the name lists (design 5.3, U).
const (
	maxFilterNames   = 40
	maxFilterNameLen = 40
)

// filterRulePrefix marks the rules compiled from the editor object; ApplyFilter replaces exactly these.
const filterRulePrefix = "vf-"

// Allowlist is the field set a scope-vault rule may read in version 1: item type (with groups), the ground label, the
// real quality and the gem grade. No affix, item level, socket, ethereal, usability or true-name field is allowed to the
// player; a later meta unlock widens this list (V: the rule language has the finer fields, `Fields()`).
var Allowlist = []string{"group", "grade", "name", "quality", "type"}

// FilterRow is one row of the grid: a display name, the item types it covers and the rarity columns that exist for it.
type FilterRow struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Types    []string `json:"types"`
	Rarities []string `json:"rarities"` // plain magic rare set unique, or "any" for a row with one tick
}

var rarAll = []string{"plain", "magic", "rare", "set", "unique"}

// Item type codes are S (ItemTypes.txt, the repo's own tables); U against the worker host's tables.
var filterRows = []FilterRow{
	{"weapons", "Weapons", []string{"weap"}, rarAll},
	{"body", "Body armor", []string{"tors"}, rarAll},
	{"helms", "Helms", []string{"helm", "circ"}, rarAll},
	{"shields", "Shields", []string{"shld"}, rarAll},
	{"gloves", "Gloves", []string{"glov"}, rarAll},
	{"boots", "Boots", []string{"boot"}, rarAll},
	{"belts", "Belts", []string{"belt"}, rarAll},
	{"rings", "Rings", []string{"ring"}, []string{"magic", "rare", "set", "unique"}},
	{"amulets", "Amulets", []string{"amul"}, []string{"magic", "rare", "set", "unique"}},
	{"charms", "Charms", []string{"scha", "mcha", "lcha"}, []string{"magic", "unique"}},
	{"jewels", "Jewels", []string{"jewl"}, []string{"magic", "rare", "unique"}},
	{"runes", "Runes", []string{"rune"}, []string{"any"}},
	{"other", "Everything else", nil, []string{"any"}}, // Types nil: whatever no other row and no gem row covers
}

// rarityQuality maps a rarity column to the real qualities it covers (crafted counts as rare: U, orange items).
var rarityQuality = map[string][]string{
	"plain": {"low", "normal", "superior"}, "magic": {"magic"}, "rare": {"rare", "crafted"}, "set": {"set"}, "unique": {"unique"},
}

// GemRow is one gem type of the sub-grid; grades are the columns.
type GemRow struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

// GemGrades are the column ids in grade order (the grade number is the index plus one).
var GemGrades = []string{"chipped", "flawed", "normal", "flawless", "perfect"}

// Gem type codes: S (ItemTypes.txt from memory); U until read from the tables on the worker host.
var gemRows = []GemRow{
	{"amethyst", "Amethyst", "gema"}, {"topaz", "Topaz", "gemt"}, {"sapphire", "Sapphire", "gems"},
	{"emerald", "Emerald", "geme"}, {"ruby", "Ruby", "gemr"}, {"diamond", "Diamond", "gemd"}, {"skull", "Skull", "skul"},
}

// VaultFilter is the editor's object. A grid row that is absent is fully ticked (record); a present row lists the ticked
// rarities. A gem type that is absent is fully ticked; a present one lists the ticked grades.
type VaultFilter struct {
	V      int                 `json:"v"`
	On     bool                `json:"on"` // false: the door lets everything pass; ticks and lists are kept
	Grid   map[string][]string `json:"grid,omitempty"`
	Gems   map[string][]string `json:"gems,omitempty"`
	Always []string            `json:"always,omitempty"` // name contains: record, wins over the grid
	Never  []string            `json:"never,omitempty"`  // name contains: skip, wins over the grid
}

// FilterRows and GemRows are the editor's data (GET /api/lootfilter).
func FilterRows() []FilterRow { return append([]FilterRow(nil), filterRows...) }
func GemRows() []GemRow       { return append([]GemRow(nil), gemRows...) }

// Normalized returns f with every row and gem type spelled out (absent = all ticked), so the editor reads back one shape.
func (f VaultFilter) Normalized() VaultFilter {
	g := VaultFilter{V: FilterVersion, On: f.On, Grid: map[string][]string{}, Gems: map[string][]string{}, Always: f.Always, Never: f.Never}
	for _, r := range filterRows {
		if t, ok := f.Grid[r.ID]; ok {
			g.Grid[r.ID] = sortedAs(t, r.Rarities)
		} else {
			g.Grid[r.ID] = append([]string(nil), r.Rarities...)
		}
	}
	for _, r := range gemRows {
		if t, ok := f.Gems[r.ID]; ok {
			g.Gems[r.ID] = sortedAs(t, GemGrades)
		} else {
			g.Gems[r.ID] = append([]string(nil), GemGrades...)
		}
	}
	return g
}

func sortedAs(got, order []string) []string {
	out := []string{}
	for _, o := range order {
		if has(got, o) {
			out = append(out, o)
		}
	}
	return out
}

// Check validates the object; paths are relative to the object.
func (f *VaultFilter) Check() Errors {
	var es Errors
	add := func(p, m string, a ...any) { es = append(es, Error{Path: p, Msg: fmt.Sprintf(m, a...)}) }
	if f.V != FilterVersion {
		add("v", "got %d, this build reads %d", f.V, FilterVersion)
	}
	rows := map[string]FilterRow{}
	for _, r := range filterRows {
		rows[r.ID] = r
	}
	for _, id := range sortedMapKeys(f.Grid) {
		r, ok := rows[id]
		if !ok {
			add("grid."+id, "unknown row")
			continue
		}
		for _, x := range f.Grid[id] {
			if !has(r.Rarities, x) {
				add("grid."+id, "%q is not a column of this row", x)
			}
		}
	}
	gems := map[string]bool{}
	for _, r := range gemRows {
		gems[r.ID] = true
	}
	for _, id := range sortedMapKeys(f.Gems) {
		if !gems[id] {
			add("gems."+id, "unknown gem type")
			continue
		}
		for _, x := range f.Gems[id] {
			if !has(GemGrades, x) {
				add("gems."+id, "%q is not a gem grade", x)
			}
		}
	}
	for _, l := range []struct {
		p string
		v []string
	}{{"always", f.Always}, {"never", f.Never}} {
		if len(l.v) > maxFilterNames {
			add(l.p, "more than %d names", maxFilterNames)
		}
		for i, n := range l.v {
			if strings.TrimSpace(n) == "" || len(n) > maxFilterNameLen {
				add(fmt.Sprintf("%s[%d]", l.p, i), "a name is 1 to %d characters", maxFilterNameLen)
			}
		}
	}
	return es
}

func sortedMapKeys(m map[string][]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// Rules compiles the object into scope-vault rules in the fixed, invisible order: always names, never names, one ignore
// rule per unticked cell; the engine's default (record) follows. Ignore rules never carry onUnknown match, so an
// unreadable field records the item (design D6).
func (f VaultFilter) Rules() []Rule {
	n := f.Normalized()
	var out []Rule
	vs := []string{PlaceVault}
	name := func(act, id, word, why string) Rule {
		return Rule{ID: id, Scope: vs, Action: act, Reason: why, When: &Cond{F: "name", Op: "contains", V: mustRaw(word)}}
	}
	for i, w := range f.Always {
		r := name(Vault, fmt.Sprintf("%salways-%d", filterRulePrefix, i), w, "your filter always lets in names with "+w)
		r.OnUnknown = "match"
		out = append(out, r)
	}
	for i, w := range f.Never {
		out = append(out, name(Ignore, fmt.Sprintf("%snever-%d", filterRulePrefix, i), w, "your filter never lets in names with "+w))
	}
	ignore := func(id, why string, c Cond) {
		out = append(out, Rule{ID: filterRulePrefix + id, Scope: vs, Action: Ignore, Reason: why, When: &c})
	}
	var known []string
	for _, r := range filterRows {
		known = append(known, r.Types...)
	}
	for _, g := range gemRows {
		known = append(known, g.Type)
	}
	known = append(known, "gold")
	for _, r := range filterRows {
		for _, rar := range r.Rarities {
			if has(n.Grid[r.ID], rar) {
				continue
			}
			why := "your filter does not let in " + strings.ToLower(r.Label) + " (" + rar + ")"
			switch {
			case r.ID == "other":
				ignore("grid-other", why, Cond{Not: &Cond{F: "type", Op: "in", V: mustRaw(known)}})
			case rar == "any":
				ignore("grid-"+r.ID, why, Cond{F: "type", Op: "in", V: mustRaw(r.Types)})
			default:
				ignore("grid-"+r.ID+"-"+rar, why, Cond{All: []Cond{
					{F: "type", Op: "in", V: mustRaw(r.Types)}, {F: "quality", Op: "in", V: mustRaw(rarityQuality[rar])}}})
			}
		}
	}
	for _, g := range gemRows {
		for i, gr := range GemGrades {
			if !has(n.Gems[g.ID], gr) {
				ignore("gem-"+g.ID+"-"+gr, "your filter does not let in "+gr+" "+strings.ToLower(g.Label), Cond{All: []Cond{
					{F: "type", Op: "in", V: mustRaw([]string{g.Type})}, {F: "grade", Op: "eq", V: mustRaw(i + 1)}}})
			}
		}
	}
	return out
}

// ApplyFilter sets rs.Filter and replaces the compiled rules (the ones with the vf- id prefix) with its rules; every
// other rule stays. nil clears the filter and its rules.
func ApplyFilter(rs *RuleSet, f *VaultFilter) {
	kept := rs.Rules[:0:0]
	for _, r := range rs.Rules {
		if !strings.HasPrefix(r.ID, filterRulePrefix) {
			kept = append(kept, r)
		}
	}
	rs.Filter = nil
	if f != nil {
		c := *f
		c.V = FilterVersion
		rs.Filter = &c
		kept = append(kept, c.Rules()...)
	}
	rs.Rules = kept
}

// checkVaultRule enforces the allowlist and the unknown rule on a rule that is asked in scope vault.
func checkVaultRule(r Rule, p string, add func(string, string, ...any)) {
	if r.Action == Ignore && r.OnUnknown == "match" {
		add(p+".onUnknown", "an ignore rule in scope vault may not match unreadable items: they are recorded")
	}
	if r.When != nil {
		walkFields(*r.When, func(f string) {
			if !has(Allowlist, f) {
				add(p+".when", "field %q is not available to the player's filter (allowed: %s)", f, strings.Join(Allowlist, ", "))
			}
		})
	}
}

func walkFields(c Cond, fn func(string)) {
	for _, x := range c.All {
		walkFields(x, fn)
	}
	for _, x := range c.Any {
		walkFields(x, fn)
	}
	if c.Not != nil {
		walkFields(*c.Not, fn)
	}
	if c.F != "" {
		fn(c.F)
	}
}
