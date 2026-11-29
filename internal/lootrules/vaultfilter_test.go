package lootrules

import (
	"encoding/json"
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
	f := VaultFilter{Grid: map[string][]string{"weapons": {}}, Gems: map[string][]string{"sapphire": {}}, Never: []string{"Sword"}}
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

func TestVaultFilterGridGemsAndNames(t *testing.T) {
	c := filterSet(t, VaultFilter{On: true,
		Grid:   map[string][]string{"weapons": {"magic", "rare", "set", "unique"}}, // plain weapons unticked
		Gems:   map[string][]string{"sapphire": {"flawless", "perfect"}},           // sapphire below flawless unticked, other gems untouched
		Always: []string{"Crystal"}, Never: []string{"Monarch"}})
	for _, tc := range []struct {
		label string
		it    Item
		want  string
	}{
		{"always beats the grid", whiteSword, Vault},
		{"plain sword other name", Item{Name: "Long Sword", Types: []string{"swor", "weap"}, Quality: "superior"}, Ignore},
		{"magic sword other name", Item{Name: "Long Sword", Types: []string{"swor", "weap"}, Quality: "magic"}, Vault},
		{"never beats the grid", Item{Name: "Monarch", Types: []string{"shld"}, Quality: "unique"}, Ignore},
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
		`{"f":"type","op":"in","v":["weap"]}`, `{"f":"quality","op":"eq","v":"rare"}`, `{"f":"name","op":"contains","v":"ring"}`,
		`{"f":"grade","op":"le","v":2}`, `{"f":"group","op":"in","v":["gems"]}`,
		`{"all":[{"f":"type","op":"in","v":["weap"]},{"not":{"f":"quality","op":"eq","v":"normal"}}]}`,
	}
	bad := []string{
		`{"f":"stat:life","op":"ge","v":20}`, `{"f":"stat:ressum","op":"ge","v":40}`, `{"f":"ilvl","op":"ge","v":80}`,
		`{"f":"sockets","op":"ge","v":4}`, `{"f":"ethereal","op":"eq","v":true}`, `{"f":"usable_by","op":"eq","v":"hero"}`,
		`{"f":"hero_usable_from","op":"le","v":30}`, `{"f":"class_restricted","op":"in","v":["Amazon"]}`, `{"f":"code","op":"in","v":["7cr"]}`,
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
		{V: 2}, {V: 1, Grid: map[string][]string{"nope": {}}}, {V: 1, Grid: map[string][]string{"runes": {"magic"}}},
		{V: 1, Gems: map[string][]string{"ruby": {"huge"}}}, {V: 1, Always: []string{""}}, {V: 1, Never: []string{strings.Repeat("x", 41)}},
		{V: 1, Always: make([]string, 41)},
	} {
		if len(f.Check()) == 0 {
			t.Errorf("accepted %+v", f)
		}
	}
	if es := (&VaultFilter{V: 1, Grid: map[string][]string{"rings": {"rare"}}, Gems: map[string][]string{"ruby": {"perfect"}}, Always: []string{"Jewel"}}).Check(); len(es) != 0 {
		t.Error(es)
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
