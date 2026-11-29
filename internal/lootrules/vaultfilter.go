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

// FilterVersion is the version of the editor object. Version 2 (card vaultfilterbase) replaces the Always and Never name
// lists with the base item list (Bases); a version 1 document is migrated on load by migrateFilter, which drops its names.
const FilterVersion = 2

// Base item states. A base that is absent from VaultFilter.Bases is Default, which counts as keep.
const (
	BaseKeep = "keep"
	BaseSkip = "skip"
)

// maxFilterBases bounds the base list (the game has fewer than 400 spawnable weapon and armor bases).
const maxFilterBases = 600

// baseCodeOK is the shape of an item code: 3 or 4 lower case letters or digits. The code is an exact match, never a glob.
func baseCodeOK(c string) bool {
	if len(c) < 3 || len(c) > 4 {
		return false
	}
	for _, r := range c {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// filterRulePrefix marks the rules compiled from the editor object; ApplyFilter replaces exactly these.
const filterRulePrefix = "vf-"

// Allowlist is the field set a scope-vault rule may read in version 1: item type (with groups), the ground label, the
// real quality and the gem grade. No affix, item level, socket, ethereal, usability or true-name field is allowed to the
// player; a later meta unlock widens this list (V: the rule language has the finer fields, `Fields()`).
var Allowlist = []string{"code", "group", "grade", "name", "quality", "type"}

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
// rarities. A gem type that is absent is fully ticked; a present one lists the ticked grades. Bases maps an item code to
// "keep" or "skip"; a code that is absent is Default. An item is kept only when its base row AND its rarity box both say
// keep, so Default and Keep are the same to the door and differ only in what the page shows and what a bulk set does.
type VaultFilter struct {
	V     int                 `json:"v"`
	On    bool                `json:"on"` // false: the door lets everything pass; ticks and lists are kept
	Grid  map[string][]string `json:"grid,omitempty"`
	Gems  map[string][]string `json:"gems,omitempty"`
	Bases map[string]string   `json:"bases,omitempty"`
	// Always and Never are the version 1 name lists. They are read only so that an old document parses; a version 2
	// document may not carry them (Check) and the migration drops them.
	Always []string `json:"always,omitempty"`
	Never  []string `json:"never,omitempty"`
	// Migrated is the one-time note of a migration from version 1: the names that were dropped. The store sets it, the
	// player's next save clears it, and a PUT body cannot carry it (PutFilter).
	Migrated *FilterMigration `json:"migrated,omitempty"`
}

// FilterMigration records what the version 1 to 2 migration dropped (the old names are never mapped to bases).
type FilterMigration struct {
	From          int      `json:"from"`
	DroppedAlways []string `json:"droppedAlways,omitempty"`
	DroppedNever  []string `json:"droppedNever,omitempty"`
}

// migrateFilter brings a stored version 1 filter to version 2: the Always and Never names are dropped (they matched ground
// labels, the new list matches base items, and a name is not silently mapped to a base) and the note says what went.
// Rows, gems and the toggle carry over unchanged. A version 2 filter is left as it is.
func migrateFilter(f *VaultFilter) {
	if f == nil || f.V >= FilterVersion {
		return
	}
	if len(f.Always) > 0 || len(f.Never) > 0 {
		f.Migrated = &FilterMigration{From: f.V, DroppedAlways: f.Always, DroppedNever: f.Never}
	}
	f.V, f.Always, f.Never = FilterVersion, nil, nil
}

// FilterRows and GemRows are the editor's data (GET /api/lootfilter).
func FilterRows() []FilterRow { return append([]FilterRow(nil), filterRows...) }
func GemRows() []GemRow       { return append([]GemRow(nil), gemRows...) }

// Normalized returns f with every row and gem type spelled out (absent = all ticked), so the editor reads back one shape.
func (f VaultFilter) Normalized() VaultFilter {
	g := VaultFilter{V: FilterVersion, On: f.On, Grid: map[string][]string{}, Gems: map[string][]string{}, Bases: map[string]string{}, Migrated: f.Migrated}
	for c, st := range f.Bases {
		g.Bases[c] = st
	}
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
	if len(f.Always) > 0 || len(f.Never) > 0 {
		add("always", "the name lists were removed in filter version 2; use the base item list")
	}
	if len(f.Bases) > maxFilterBases {
		add("bases", "more than %d bases", maxFilterBases)
	}
	for _, c := range sortedMapKeys(f.Bases) {
		if !baseCodeOK(c) {
			add("bases."+c, "not an item code (3 or 4 lower case letters or digits)")
		} else if st := f.Bases[c]; st != BaseKeep && st != BaseSkip {
			add("bases."+c, "%q is not keep or skip (Default is the absence of the code)", st)
		}
	}
	return es
}

func sortedMapKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// Rules compiles the object into scope-vault rules in the fixed, invisible order: one ignore rule for the skipped bases,
// then one ignore rule per unticked cell; the engine's default (record) follows. Ignore rules never carry onUnknown
// match, so an unreadable field records the item (design D6). A row and a base both only ever ignore, so an item is kept
// only when both say keep (Default counts as keep).
func (f VaultFilter) Rules() []Rule {
	n := f.Normalized()
	var out []Rule
	vs := []string{PlaceVault}
	ignore := func(id, why string, c Cond) {
		out = append(out, Rule{ID: filterRulePrefix + id, Scope: vs, Action: Ignore, Reason: why, When: &c})
	}
	var skipped []string
	for _, c := range sortedMapKeys(n.Bases) {
		if n.Bases[c] == BaseSkip {
			skipped = append(skipped, c)
		}
	}
	if len(skipped) > 0 {
		ignore("bases", "your filter skips this base item", Cond{F: "code", Op: "in", V: mustRaw(skipped)})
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
