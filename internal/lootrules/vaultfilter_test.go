package lootrules

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func filterSet(t *testing.T, f VaultFilter) *Compiled {
	t.Helper()
	rs := Starter()
	f.V = FilterVersion
	ApplyFilter(rs, &f)
	c, err := Compile(rs, "", "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func door(c *Compiled, it Item) Decision {
	it.Place = PlaceVault
	return c.Decide(&it, &Ctx{})
}

var (
	magicSword = Item{Name: "Crystal Sword", Types: []string{"swor", "weap"}, Quality: "magic"}
	whiteSword = Item{Name: "Crystal Sword", Types: []string{"swor", "weap"}, Quality: "normal"}
	chippedSap = Item{Name: "Chipped Sapphire", Types: []string{"gems", "gem"}, Quality: "normal", Grade: 1}
	perfectSap = Item{Name: "Perfect Sapphire", Types: []string{"gems", "gem"}, Quality: "normal", Grade: 5}
	chippedRub = Item{Name: "Chipped Ruby", Types: []string{"gemr", "gem"}, Quality: "normal", Grade: 1}
)

// Off, and no filter at all, let everything pass whatever is ticked; two item classes (a weapon and a gem).
func TestVaultFilterOffLetsEverythingPass(t *testing.T) {
	f := VaultFilter{Grid: map[string][]string{"weapons": {}}, Gems: map[string][]string{"sapphire": {}}, Bases: map[string]string{"crs": BaseSkip}}
	f.On = false
	c := filterSet(t, f)
	for _, it := range []Item{magicSword, whiteSword, chippedSap, perfectSap} {
		if d := door(c, it); d.Action != Vault || d.Rule != "filter-off" {
			t.Errorf("%s with the filter off: %+v", it.Name, d)
		}
	}
	f.On = true
	c = filterSet(t, f)
	for _, it := range []Item{magicSword, whiteSword, chippedSap, perfectSap} {
		if d := door(c, it); d.Action != Ignore {
			t.Errorf("%s with the filter on and its row unticked: %+v", it.Name, d)
		}
	}
	// no filter object at all is the state before the reveal: off
	c, _ = Compile(Starter(), "", "")
	if d := door(c, magicSword); d.Action != Vault {
		t.Errorf("no filter: %+v", d)
	}
}

func TestVaultFilterGridGemsAndBases(t *testing.T) {
	c := filterSet(t, VaultFilter{On: true,
		Grid:  map[string][]string{"weapons": {"magic", "rare", "set", "unique"}}, // plain weapons unticked
		Gems:  map[string][]string{"sapphire": {"flawless", "perfect"}},           // sapphire below flawless unticked, other gems untouched
		Bases: map[string]string{"crs": BaseKeep, "mon": BaseSkip, "lsd": BaseKeep}})
	for _, tc := range []struct {
		label string
		it    Item
		want  string
	}{
		{"a Keep base does not override an unticked rarity box", whiteSword, Ignore},
		{"plain sword other base", Item{Code: "lsd", Name: "Long Sword", Types: []string{"swor", "weap"}, Quality: "superior"}, Ignore},
		{"magic sword other base", Item{Code: "lsd", Name: "Long Sword", Types: []string{"swor", "weap"}, Quality: "magic"}, Vault},
		{"a skipped base blocks a unique", Item{Code: "mon", Name: "Monarch", Types: []string{"shld"}, Quality: "unique"}, Ignore},
		{"a base the filter does not list is Default and keeps", Item{Code: "kit", Name: "Kite Shield", Types: []string{"shld"}, Quality: "unique"}, Vault},
		{"chipped sapphire", chippedSap, Ignore},
		{"perfect sapphire", perfectSap, Vault},
		{"chipped ruby is another gem type", chippedRub, Vault},
		{"unknown quality records", Item{Name: "Long Sword", Types: []string{"swor", "weap"}, Hidden: HQuality}, Vault},
		{"a type no row covers falls to everything else", Item{Name: "Strange", Types: []string{"xyz"}, Quality: "normal"}, Vault},
	} {
		if d := door(c, tc.it); d.Action != tc.want {
			t.Errorf("%s: got %+v want %s", tc.label, d, tc.want)
		}
	}
	// the "Everything else" row ignores what no row covers, but never a known type or a gem
	c = filterSet(t, VaultFilter{On: true, Grid: map[string][]string{"other": {}}})
	if d := door(c, Item{Name: "Strange", Types: []string{"xyz"}, Quality: "normal"}); d.Action != Ignore {
		t.Errorf("other row unticked: %+v", d)
	}
	for _, it := range []Item{magicSword, chippedSap} {
		if d := door(c, it); d.Action != Vault {
			t.Errorf("%s under an unticked other row: %+v", it.Name, d)
		}
	}
}

// The door never drops an unreadable item: the compiled ignore rules carry no onUnknown match, a hand-written one is refused.
func TestVaultFilterUnknownRecords(t *testing.T) {
	c := filterSet(t, VaultFilter{On: true, Grid: map[string][]string{"weapons": {"magic"}}})
	d := door(c, Item{Name: "?", Types: []string{"weap"}, Hidden: HQuality})
	if d.Action != Vault || !d.Pending {
		t.Errorf("unreadable quality must record and mark pending: %+v", d)
	}
	rs := Starter()
	rs.Rules = append(rs.Rules, Rule{ID: "x", Scope: []string{PlaceVault}, Action: Ignore, OnUnknown: "match", Reason: "r"})
	if es := rs.Validate(); len(es) == 0 || !strings.Contains(es[0].Msg, "unreadable") {
		t.Errorf("an ignore rule with onUnknown match must be refused: %v", es)
	}
}

// The field allowlist: affix, usability, item level and every other field is refused in scope vault, in any nesting.
func TestVaultScopeFieldAllowlist(t *testing.T) {
	ok := []string{
		`{"f":"type","op":"in","v":["weap"]}`, `{"f":"quality","op":"eq","v":"rare"}`, `{"f":"name","op":"contains","v":"ring"}`, `{"f":"code","op":"in","v":["7cr"]}`,
		`{"f":"grade","op":"le","v":2}`, `{"f":"group","op":"in","v":["gems"]}`,
		`{"all":[{"f":"type","op":"in","v":["weap"]},{"not":{"f":"quality","op":"eq","v":"normal"}}]}`,
	}
	bad := []string{
		`{"f":"stat:life","op":"ge","v":20}`, `{"f":"stat:ressum","op":"ge","v":40}`, `{"f":"ilvl","op":"ge","v":80}`,
		`{"f":"sockets","op":"ge","v":4}`, `{"f":"ethereal","op":"eq","v":true}`, `{"f":"usable_by","op":"eq","v":"hero"}`,
		`{"f":"hero_usable_from","op":"le","v":30}`, `{"f":"class_restricted","op":"in","v":["Amazon"]}`,
		`{"f":"identified","op":"eq","v":true}`, `{"f":"owned","op":"eq","v":0}`, `{"f":"need","op":"eq","v":"potion"}`,
		`{"any":[{"f":"name","op":"contains","v":"x"},{"all":[{"f":"stat:fcr","op":"ge","v":10}]}]}`,
		`{"not":{"f":"reqlvl","op":"le","v":10}}`,
	}
	mk := func(when string) string {
		return `{"schema":"lootrules/1","limits":{"maxActions":5},"rules":[{"id":"v","scope":["vault"],"action":"ignore","reason":"r","when":` + when + `}]}`
	}
	for _, w := range ok {
		if _, err := Parse([]byte(mk(w))); err != nil {
			t.Errorf("allowed %s refused: %v", w, err)
		}
	}
	for _, w := range bad {
		_, err := Parse([]byte(mk(w)))
		if err == nil || !strings.Contains(err.Error(), "not available to the player's filter") {
			t.Errorf("%s must be refused by the allowlist, got %v", w, err)
		}
	}
	// the same fields stay legal in the other scopes
	if _, err := Parse([]byte(strings.Replace(mk(bad[0]), `"vault"`, `"pack"`, 1))); err != nil {
		t.Errorf("the allowlist is for scope vault only: %v", err)
	}
	// actions and defaults of scope vault
	for _, s := range []string{
		`{"schema":"lootrules/1","limits":{"maxActions":5},"rules":[{"id":"v","scope":["vault"],"action":"sell","reason":"r"}]}`,
		`{"schema":"lootrules/1","limits":{"maxActions":5},"defaults":{"vault":"ignore"},"rules":[]}`,
	} {
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("must be refused: %s", s)
		}
	}
}

func TestVaultFilterCheck(t *testing.T) {
	for _, f := range []VaultFilter{
		{V: 1}, {V: 2, Grid: map[string][]string{"nope": {}}}, {V: 2, Grid: map[string][]string{"runes": {"magic"}}},
		{V: 2, Gems: map[string][]string{"ruby": {"huge"}}}, {V: 2, Always: []string{"Jewel"}}, {V: 2, Never: []string{"x"}},
		{V: 2, Bases: map[string]string{"crs": "default"}}, {V: 2, Bases: map[string]string{"": BaseSkip}},
		{V: 2, Bases: map[string]string{"7*r": BaseSkip}}, {V: 2, Bases: map[string]string{"CRS": BaseSkip}},
	} {
		if len(f.Check()) == 0 {
			t.Errorf("accepted %+v", f)
		}
	}
	if es := (&VaultFilter{V: 2, Grid: map[string][]string{"rings": {"rare"}}, Gems: map[string][]string{"ruby": {"perfect"}},
		Bases: map[string]string{"crs": BaseSkip, "7cr": BaseKeep}}).Check(); len(es) != 0 {
		t.Error(es)
	}
	big := VaultFilter{V: 2, Bases: map[string]string{}}
	for i := 0; i <= maxFilterBases; i++ {
		big.Bases[fmt.Sprintf("a%03x", i)] = BaseKeep
	}
	if len(big.Check()) == 0 {
		t.Error("too many bases accepted")
	}
}

// Skip blocks even when the rarity box says keep; Default and Keep are the same to the door; a base that is Keep but whose
// rarity box is unticked is blocked: kept only when the base row AND the rarity box both say keep. Two item classes (a
// sorceress orb, an amazon javelin) so a rule that only passes for one class does not pass.
func TestVaultFilterBaseRows(t *testing.T) {
	orbMagic := Item{Code: "orb", Name: "Eagle Orb", Types: []string{"orb", "weap"}, Quality: "magic", ClassOnly: "Sorceress"}
	javRare := Item{Code: "ajv", Name: "Maiden Javelin", Types: []string{"ajav", "jave", "weap"}, Quality: "rare", ClassOnly: "Amazon"}
	for _, tc := range []struct {
		label string
		f     VaultFilter
		it    Item
		want  string
	}{
		{"skip beats a ticked rarity (orb)", VaultFilter{Bases: map[string]string{"orb": BaseSkip}}, orbMagic, Ignore},
		{"skip beats a ticked rarity (javelin)", VaultFilter{Bases: map[string]string{"ajv": BaseSkip}}, javRare, Ignore},
		{"skip of another base is no matter", VaultFilter{Bases: map[string]string{"ajv": BaseSkip}}, orbMagic, Vault},
		{"default and a ticked box keep", VaultFilter{}, javRare, Vault},
		{"keep and a ticked box keep", VaultFilter{Bases: map[string]string{"ajv": BaseKeep}}, javRare, Vault},
		{"keep does not rescue an unticked box", VaultFilter{Bases: map[string]string{"orb": BaseKeep}, Grid: map[string][]string{"weapons": {"rare"}}}, orbMagic, Ignore},
		{"default with an unticked box is blocked", VaultFilter{Grid: map[string][]string{"weapons": {"magic"}}}, javRare, Ignore},
	} {
		tc.f.On = true
		if d := door(filterSet(t, tc.f), tc.it); d.Action != tc.want {
			t.Errorf("%s: got %+v want %s", tc.label, d, tc.want)
		}
	}
	// an unreadable code is not blocked: no code, no skip
	f := VaultFilter{On: true, Bases: map[string]string{"orb": BaseSkip}}
	if d := door(filterSet(t, f), Item{Name: "?", Types: []string{"weap"}, Quality: "magic"}); d.Action != Vault {
		t.Errorf("an item without a code: %+v", d)
	}
	// the bases compile to exactly one ignore rule, sorted
	rs := Starter()
	f.Bases = map[string]string{"zzz": BaseSkip, "aaa": BaseSkip, "mmm": BaseKeep}
	ApplyFilter(rs, &f)
	var n int
	for _, r := range rs.Rules {
		if r.ID == "vf-bases" {
			n++
			if string(r.When.V) != `["aaa","zzz"]` {
				t.Errorf("codes %s", r.When.V)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d base rules", n)
	}
}

// Version 1 documents (name lists) migrate on load: the names are dropped, never mapped, the note says which, rows, gems
// and the toggle carry over, and the old always and never rules leave the compiled set.
func TestVaultFilterMigratesV1(t *testing.T) {
	rs := Starter()
	old := VaultFilter{V: 1, On: true, Grid: map[string][]string{"belts": {}}, Always: []string{"Crystal"}, Never: []string{"Monarch", "Arrows"}}
	rs.Filter = &old
	rs.Rules = append(rs.Rules, Rule{ID: "vf-always-0", Scope: []string{PlaceVault}, Action: Vault, Reason: "old", OnUnknown: "match",
		When: &Cond{F: "name", Op: "contains", V: mustRaw("Crystal")}},
		Rule{ID: "vf-never-0", Scope: []string{PlaceVault}, Action: Ignore, Reason: "old", When: &Cond{F: "name", Op: "contains", V: mustRaw("Monarch")}})
	b, err := json.Marshal(rs)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "lr.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	s := OpenStore(p, nil)
	if s.LoadErr != "" {
		t.Fatal(s.LoadErr)
	}
	f := s.Filter()
	if f.V != FilterVersion || !f.On || len(f.Always)+len(f.Never) != 0 || len(f.Bases) != 0 {
		t.Errorf("migrated filter %+v", f)
	}
	if f.Migrated == nil || f.Migrated.From != 1 || strings.Join(f.Migrated.DroppedAlways, ",") != "Crystal" || strings.Join(f.Migrated.DroppedNever, ",") != "Monarch,Arrows" {
		t.Errorf("note %+v", f.Migrated)
	}
	for _, r := range s.Active().Rules {
		if strings.HasPrefix(r.ID, "vf-always") || strings.HasPrefix(r.ID, "vf-never") {
			t.Errorf("old rule %s survived", r.ID)
		}
	}
	c, err := Compile(s.Active(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if d := door(c, Item{Name: "Monarch", Code: "mon", Types: []string{"shld"}, Quality: "unique"}); d.Action != Vault {
		t.Errorf("a dropped Never name still blocks: %+v", d)
	}
	if d := door(c, Item{Name: "Belt", Code: "mbl", Types: []string{"belt"}, Quality: "rare"}); d.Action != Ignore {
		t.Errorf("the unticked row must carry over: %+v", d)
	}
	// the next save by the player clears the note; a body cannot bring one in; an old page's version 1 body is refused
	if _, err := s.PutFilter(VaultFilter{V: 1, On: true}, s.Active().Seq); err == nil || !strings.Contains(err.Error(), "filter.v") {
		t.Errorf("version 1 body: %v", err)
	}
	g := f
	g.Migrated = &FilterMigration{From: 1, DroppedNever: []string{"forged"}}
	if _, err := s.PutFilter(g, s.Active().Seq); err != nil {
		t.Fatal(err)
	}
	if s.Filter().Migrated != nil {
		t.Error("the note must clear on the next save")
	}
	// a version 2 document is untouched by the migration
	h := VaultFilter{V: 2, On: true}
	migrateFilter(&h)
	if h.Migrated != nil {
		t.Error("v2 migrated")
	}
}

// The catalog groups by slot, family (1-hand, 2-hand, a family per class) and type, with the tiers in order; two classes.
func TestBuildCatalog(t *testing.T) {
	wc := []string{"weap"}
	in := []BaseIn{
		{Code: "ssd", Name: "Short Sword", Type: "swor", TypeName: "Sword", Chain: append([]string{"swor"}, wc...), Tier: "normal"},
		{Code: "scm", Name: "Scimitar", Type: "swor", TypeName: "Sword", Chain: append([]string{"swor"}, wc...), Tier: "normal"},
		{Code: "9sc", Name: "Phase Blade", Type: "swor", TypeName: "Sword", Chain: append([]string{"swor"}, wc...), Tier: "exceptional"},
		{Code: "2hs", Name: "Claymore", Type: "swor", TypeName: "Sword", Chain: append([]string{"swor"}, wc...), Tier: "normal", TwoHanded: true},
		{Code: "orb", Name: "Eagle Orb", Type: "orb", TypeName: "Orb", Chain: []string{"orb", "weap"}, Tier: "normal", Class: "Sorceress"},
		{Code: "ajv", Name: "Maiden Javelin", Type: "ajav", TypeName: "Amazon Javelin", Chain: []string{"ajav", "jave", "weap"}, Tier: "normal", Class: "Amazon"},
		{Code: "pel", Name: "Wolf Head", Type: "pelt", TypeName: "Druid Pelt", Chain: []string{"pelt", "helm"}, Tier: "normal", Class: "Druid"},
		{Code: "cap", Name: "Cap", Type: "helm", TypeName: "Helm", Chain: []string{"helm"}, Tier: "normal"},
		{Code: "rin", Name: "Ring", Type: "ring", TypeName: "Ring", Chain: []string{"ring"}},
		{Code: "", Name: "No code", Type: "swor", Chain: wc},
	}
	c := BuildCatalog(in)
	var got []string
	for _, s := range c.Slots {
		for _, f := range s.Families {
			for _, ty := range f.Types {
				for _, ti := range ty.Tiers {
					var cs []string
					for _, b := range ti.Bases {
						cs = append(cs, b.Code)
					}
					got = append(got, s.ID+"/"+f.ID+"/"+ty.ID+"/"+ti.ID+"="+strings.Join(cs, ","))
				}
			}
		}
	}
	want := []string{
		"weapons/1h/swor/normal=ssd,scm", "weapons/1h/swor/exceptional=9sc", "weapons/2h/swor/normal=2hs",
		"weapons/class-Amazon/ajav/normal=ajv", "weapons/class-Sorceress/orb/normal=orb",
		"helms/all/helm/normal=cap", "helms/class-Druid/pelt/normal=pel",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("catalog\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if codes := c.Codes(); len(codes) != 8 || codes["rin"] {
		t.Errorf("codes %v", codes)
	}
	f := &VaultFilter{Bases: map[string]string{"ssd": BaseSkip, "nope": BaseSkip}}
	if es := f.CheckBases(&c); len(es) != 1 || es[0].Path != "filter.bases.nope" {
		t.Errorf("unknown base: %v", es)
	}
	if es := f.CheckBases(nil); len(es) != 0 {
		t.Errorf("no catalog checks nothing: %v", es)
	}
}

// The store keeps the filter across a preset PUT and an older client's PUT without a filter, keeps it on undo of
// nothing else, refuses a stale seq, and round-trips through disk.
func TestStorePutFilter(t *testing.T) {
	p := filepath.Join(t.TempDir(), "lr.json")
	s := OpenStore(p, []string{"Sorceress", "Paladin"})
	seq := s.Active().Seq
	if _, err := s.PutFilter(VaultFilter{On: true, Grid: map[string][]string{"belts": {}}}, seq+7); err == nil {
		t.Fatal("a stale seq must conflict")
	}
	rs, err := s.PutFilter(VaultFilter{On: true, Grid: map[string][]string{"belts": {}}}, seq)
	if err != nil || rs.Seq != seq+1 || rs.Filter == nil || !rs.Filter.On {
		t.Fatalf("put: %v %+v", err, rs)
	}
	n := 0
	for _, r := range rs.Rules {
		if strings.HasPrefix(r.ID, "vf-") {
			n++
		}
	}
	if n == 0 || len(Starter().Rules)+n != len(rs.Rules) {
		t.Errorf("the other rules must stay and the vf- rules be added: %d of %d", n, len(rs.Rules))
	}
	body, _ := json.Marshal(RuleSet{Schema: Schema, Seq: rs.Seq, Preset: "class:Paladin", Name: "x", Limits: Limits{MaxActions: 5}})
	rs2, err := s.Put(body)
	if err != nil || rs2.Filter == nil || !rs2.Filter.On {
		t.Fatalf("a preset PUT must keep the filter: %v %+v", err, rs2)
	}
	if rs3 := OpenStore(p, nil).Active(); rs3.Filter == nil || len(rs3.Rules) != len(rs2.Rules) {
		t.Errorf("reload: %+v", rs3.Filter)
	}
	f := s.Filter()
	f.On = false
	if rs4, err := s.PutFilter(f, rs2.Seq); err != nil || rs4.Filter.On {
		t.Fatalf("toggle off: %v", err)
	}
	// the starter bytes stay untouched by the new field
	b, _ := Starter().Marshal()
	if strings.Contains(string(b), `"filter"`) {
		t.Error("the Starter must not carry a filter")
	}
}
