package delivery

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	capdata "d2lod-bot/data/capabilities"
)

func load(t *testing.T) *Table {
	t.Helper()
	tb, err := Load(capdata.JSON)
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

// The generated views must equal the checked-in files: the CI check of the card (go run ./tools/capgen -check).
func TestGeneratedViewsAreCheckedIn(t *testing.T) {
	tb := load(t)
	want, err := SkillsJSON(tb)
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile("../combat/classdata/skills.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, want) {
		t.Error("classdata/skills.json differs from the table: run go run ./tools/capgen")
	}
	old, err := os.ReadFile("../power/profiles.json")
	if err != nil {
		t.Fatal(err)
	}
	prof, err := ProfilesJSON(old, tb)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(old, prof) {
		t.Error("power/profiles.json skillKinds differs from the table: run go run ./tools/capgen")
	}
}

// Rows of two classes keep the aiming kind the old hand-typed table gave them (it was the combat engine's input).
func TestCombatKindKeepsOldValues(t *testing.T) {
	tb := load(t)
	v, err := tb.CombatView()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]CombatSkill{}
	for _, s := range v {
		got[s.Name] = s
	}
	for _, c := range []struct{ skill, kind, hand string }{
		{"Fire Bolt", "bolt", ""}, {"Blizzard", "ground", ""}, {"Frost Nova", "self", ""}, {"Frozen Armor", "buff", ""}, // Sorceress
		{"Zeal", "melee", "left"}, {"Might", "aura", ""}, {"Blessed Hammer", "ground", "left"}, // Paladin
	} {
		s, ok := got[c.skill]
		if !ok || s.Kind != c.kind || s.Hand != c.hand {
			t.Errorf("%s: %+v (ok %v), want kind %s hand %q", c.skill, s, ok, c.kind, c.hand)
		}
	}
	if !got["Zeal"].Hold {
		t.Error("Zeal holds the button")
	}
}

func TestTierRule(t *testing.T) {
	tb := load(t)
	none := map[string]bool{}
	tiers := tb.Tiers(none)
	// Sorceress row with a driver, one with none, a passive of the Paladin.
	for skill, want := range map[string]string{"Fire Bolt": Experimental, "Inferno": Unsupported, "Natural Resistance": Supported} {
		if tiers[skill] != want {
			t.Errorf("%s tier %s, want %s", skill, tiers[skill], want)
		}
	}
	if got := tb.Tiers(map[string]bool{"Fire Bolt": true})["Fire Bolt"]; got != Supported {
		t.Errorf("a proven row must be supported, got %s", got)
	}
	// a proven skill with no driver stays unsupported: the scenario cannot lift a missing loop.
	if got := tb.Tiers(map[string]bool{"Inferno": true})["Inferno"]; got != Unsupported {
		t.Errorf("proof without a driver must stay unsupported, got %s", got)
	}
}

func TestLoadNamesTheBadRow(t *testing.T) {
	good := string(capdata.JSON)
	for name, c := range map[string]struct{ from, to string }{
		"purpose": {`"purpose": "damage"`, `"purpose": "bash"`},
		"driver":  {`"driver": "attack"`, `"driver": "wizard"`},
		"target":  {`"target": "unit"`, `"target": "sky"`},
	} {
		bad := strings.Replace(good, c.from, c.to, 1)
		if bad == good {
			t.Fatalf("%s: marker not found", name)
		}
		if _, err := Load([]byte(bad)); err == nil || !strings.Contains(err.Error(), c.to[strings.LastIndex(c.to, " ")+2:len(c.to)-1]) {
			t.Errorf("%s: want an error that names the value, got %v", name, err)
		}
	}
	if _, err := Load([]byte(strings.Replace(good, "didle.cap/2", "didle.cap/1", 1))); err == nil {
		t.Error("an old schema must be refused")
	}
}

func TestProvenSkillsNeedAScenario(t *testing.T) {
	if _, err := ProvenSkills([]byte(`{"rows":[{"skill":"Fire Bolt"}]}`), "d2d"); err == nil {
		t.Error("a proven row without a scenario must be refused")
	}
	m, err := ProvenSkills([]byte(`{"rows":[{"skill":"A","scenario":"s","backend":"d2d"},{"skill":"B","scenario":"s","backend":"other"}]}`), "d2d")
	if err != nil || !m["A"] || m["B"] {
		t.Errorf("backend filter: %v %v", m, err)
	}
}

// Golden parity (Q11): the views generated from the table equal, entry by entry, the two hand-typed tables they
// replace as they were at the card's base. The list of listed corrections is empty: the card changes no decision.
func TestGoldenParityWithTheOldTables(t *testing.T) {
	tb := load(t)
	b, err := os.ReadFile("testdata/skills.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var old struct{ Skills []CombatSkill }
	if err := json.Unmarshal(b, &old); err != nil {
		t.Fatal(err)
	}
	v, err := tb.CombatView()
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != len(old.Skills) {
		t.Errorf("combat view has %d skills, old table %d", len(v), len(old.Skills))
	}
	got := map[string]CombatSkill{}
	for _, s := range v {
		got[s.Name] = s
	}
	for _, o := range old.Skills {
		g := got[o.Name]
		g.RangeByLevel = nil // card slotwhen: the scale is new data, the old tables never had it
		g.Blocked = false    // card blockedtier adds the flag; the aiming stays the old table's
		if g != o {
			t.Errorf("%s: generated %+v, old %+v", o.Name, got[o.Name], o)
		}
	}
	b, err = os.ReadFile("testdata/skillkinds.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var kinds map[string]string
	if err := json.Unmarshal(b, &kinds); err != nil {
		t.Fatal(err)
	}
	if gk := tb.PowerKinds(); !reflect.DeepEqual(gk, kinds) {
		t.Errorf("power skillKinds differ from the golden: generated %d entries, golden %d", len(gk), len(kinds))
	}
}

// Card slotwhen: reach.rangeByLevel is data, floor((lvl+base)*mul/div); a bad row is a load error naming the skill.
func TestRangeByLevelCarriedAndValidated(t *testing.T) {
	good := string(capdata.JSON)
	tb := load(t)
	v, err := tb.CombatView()
	if err != nil {
		t.Fatal(err)
	}
	var sf *CombatSkill
	for i := range v {
		if v[i].Name == "Static Field" {
			sf = &v[i]
		}
	}
	if sf == nil || sf.RangeByLevel == nil || *sf.RangeByLevel != (RangeScale{Base: 4, Mul: 2, Div: 3}) {
		t.Fatalf("Static Field must carry rangeByLevel 4/2/3, got %+v", sf)
	}
	// a bad scale is a load error that names the skill.
	for name, scale := range map[string]string{"zero div": `{"base": 1, "mul": 1, "div": 0}`, "zero mul": `{"base": 1, "mul": 0, "div": 1}`} {
		bad := strings.Replace(good, `"rangeByLevel": {"base": 4, "mul": 2, "div": 3}`, `"rangeByLevel": `+scale, 1)
		if bad == good {
			t.Fatalf("%s: marker not found", name)
		}
		if _, err := Load([]byte(bad)); err == nil || !strings.Contains(err.Error(), "Static Field") {
			t.Errorf("%s: want an error naming Static Field, got %v", name, err)
		}
	}
	// no rangeByLevel on a skill without one
	for _, s := range v {
		if s.Name == "Smite" && s.RangeByLevel != nil {
			t.Errorf("Smite must not carry rangeByLevel")
		}
	}
}
