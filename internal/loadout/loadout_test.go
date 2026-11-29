package loadout

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/delivery"
)

func caps(t *testing.T) *Caps {
	t.Helper()
	c, err := DefaultCaps()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func lib(class string) *Library {
	ex := &Preset{ID: class, Class: class, Stages: []Stage{{Slots: []delivery.Slot{{Skill: "Attack", Role: delivery.RoleAttack}}}}}
	return &Library{Class: class, Example: ex, Presets: map[string]*Preset{class + "/x": ex}}
}

func own(class string, skills ...string) *File {
	f := &File{Schema: Schema, Class: class}
	for _, s := range skills {
		f.Slots = append(f.Slots, Slot{Skill: s})
	}
	return f
}

func codes(err error) []string {
	var e *Error
	if !errors.As(err, &e) {
		return nil
	}
	var out []string
	for _, p := range e.Problems {
		out = append(out, p.Code)
	}
	return out
}

func TestDecodeIsStrict(t *testing.T) {
	good := `{"schema":"didle.loadout/1","class":"paladin","follow":"","slots":[{"skill":"Zeal"}]}`
	if _, err := Decode([]byte(good)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		`{"schema":"didle.loadout/2","class":"paladin","follow":""}`,
		`{"schema":"didle.loadout/1","class":"paladin","follow":"","extra":1}`,
		`{"schema":"didle.loadout/1","class":"paladin","follow":"","slots":[{"skill":"Zeal","id":106}]}`,
		good + `{}`,
	} {
		if _, err := Decode([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	f, _ := Decode([]byte(good))
	b, _ := f.Encode()
	if g, err := Decode(b); err != nil || g.Slots[0].Skill != "Zeal" {
		t.Errorf("round trip: %v %+v", err, g)
	}
}

// Every validation code of design 3.2 that v1 can raise, each by a crafted file; the text names the class or skill.
func TestValidateCodesNameTheClassOrSkill(t *testing.T) {
	c := caps(t)
	many := own("paladin")
	for range MaxSlots + 1 {
		many.Slots = append(many.Slots, Slot{Skill: "Zeal"})
	}
	for _, tc := range []struct {
		f    *File
		code string
		name string
	}{
		{own("sorceress", "Ice Bolt"), CodeClassMismatch, "sorceress"},
		{own("paladin", "Hammer Time"), CodeSkillUnknown, "Hammer Time"},
		{own("paladin", "Ice Bolt"), CodeSkillOtherClass, "Ice Bolt"},
		{own("sorceress", "Fire Wall"), CodeSkillUnsupported, "Fire Wall"}, // no driver
		{own("sorceress", "Warmth"), CodeSkillUnsupported, "Warmth"},       // passive
		{&File{Schema: Schema, Class: "paladin", Slots: []Slot{{Skill: "Zeal", When: []Word{{Word: "sometimes"}}}}}, CodeWordUnknown, "sometimes"},
		{many, CodeTooManySlots, "17"},
		{&File{Schema: Schema, Class: "paladin", Follow: "preset:nope"}, CodeFollowUnknown, "nope"},
		{&File{Schema: Schema, Class: "paladin", Follow: "whatever"}, CodeFollowUnknown, "whatever"},
		{&File{Schema: Schema, Class: "paladin", Follow: FollowAuto}, CodeFollowUnknown, "Auto"},
		{&File{Schema: Schema, Class: "paladin", Follow: FollowExample, Slots: []Slot{{Skill: "Zeal"}}}, CodeFollowWithSlots, "example"},
	} {
		hero := "paladin"
		if tc.f.Class == "sorceress" && tc.code != CodeClassMismatch {
			hero = "sorceress"
		}
		err := Validate(tc.f, hero, c, lib(hero))
		if !slices.Contains(codes(err), tc.code) || !strings.Contains(err.Error(), tc.name) {
			t.Errorf("%+v: want %s naming %q, got %v", tc.f.Slots, tc.code, tc.name, err)
		}
	}
	if err := Validate(own("paladin", "Zeal", "Might", "Holy Shield", "Teleport"), "paladin", c, lib("paladin")); !slices.Contains(codes(err), CodeSkillOtherClass) {
		t.Errorf("Teleport on a Paladin: %v", err)
	}
	if err := Validate(own("paladin", "Zeal", "Might", "Holy Shield", "Attack"), "paladin", c, lib("paladin")); err != nil {
		t.Errorf("a plain Paladin list: %v", err)
	}
	// a skill not learned yet is not an error: the list may be laid out ahead of the points
	if err := Validate(own("paladin", "Blessed Hammer"), "paladin", c, lib("paladin")); err != nil {
		t.Errorf("unlearned skill: %v", err)
	}
}

// An own list compiles to lanes by the delivery data, for two builds (Paladin melee and aura, Sorceress missile, nova,
// ground and buff) and a third class (Barbarian warcry buffs).
func TestCompileOwnListByDeliveryType(t *testing.T) {
	c := caps(t)
	for _, tc := range []struct {
		class                 string
		skills                []string
		attack, upkeep, auras []string
		notes                 []string
	}{
		{"paladin", []string{"Holy Shield", "Smite", "Zeal", "Holy Fire", "Might", "Attack"},
			[]string{"Smite", "Zeal", "Attack"}, []string{"Holy Shield"}, []string{"Holy Fire", "Might"}, nil},
		{"sorceress", []string{"Frozen Armor", "Frost Nova", "Blizzard", "Ice Bolt", "Teleport", "Fire Wall", "Warmth"},
			[]string{"Frost Nova", "Blizzard", "Ice Bolt"}, []string{"Frozen Armor"}, nil, []string{"Teleport", "Fire Wall", "Warmth"}},
		{"barbarian", []string{"Battle Orders", "Shout", "Frenzy", "Bash"},
			[]string{"Frenzy", "Bash"}, []string{"Battle Orders", "Shout"}, nil, nil},
	} {
		got, err := Compile(own(tc.class, tc.skills...), tc.class, c, lib(tc.class), 30, func(string) bool { return true })
		if err != nil {
			t.Fatalf("%s: %v", tc.class, err)
		}
		r := got.Rotation
		if !slices.Equal(r.Names(delivery.RoleAttack), tc.attack) || !slices.Equal(r.Names(delivery.RoleUpkeep), tc.upkeep) || !slices.Equal(r.Names(delivery.RoleAura), tc.auras) {
			t.Errorf("%s: attack %v upkeep %v aura %v", tc.class, r.Names(delivery.RoleAttack), r.Names(delivery.RoleUpkeep), r.Names(delivery.RoleAura))
		}
		if len(r.Groups()) != len(tc.upkeep) {
			t.Errorf("%s: every Keep-up slot is its own group: %v", tc.class, r.Groups())
		}
		var noted []string
		for _, n := range got.Notes {
			noted = append(noted, n.Skill)
		}
		if !slices.Equal(noted, tc.notes) || got.Origin != OriginOwn || !got.Origin.Experimental() {
			t.Errorf("%s: notes %+v origin %s", tc.class, got.Notes, got.Origin)
		}
	}
}

// Unsupported never: whatever a hand-edited file says, a skill with no driver, a passive, a side-loop skill or a
// skill of another class is never compiled, and the note says "not supported yet" (design 7).
func TestUnsupportedNeverCompiled(t *testing.T) {
	c := caps(t)
	for _, n := range c.Names() {
		r, _ := c.Row(n)
		if r.Class == "" {
			continue
		}
		got, err := Compile(own(r.Class, n), r.Class, c, lib(r.Class), 99, func(string) bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		u, why := c.Use(n)
		compiled := len(got.Rotation.Slots) == 1
		if want := why == "" && u.Lane != LaneMove; compiled != want {
			t.Errorf("%s (%s): compiled %v, use %+v why %q", n, r.Class, compiled, u, why)
		}
		if why != "" && (len(got.Notes) != 1 || !strings.HasPrefix(got.Notes[0].Text, "not supported yet")) {
			t.Errorf("%s: notes %+v", n, got.Notes)
		}
		if r.Delivery.Driver == "none" && why == "" {
			t.Errorf("%s has no driver and is not refused", n)
		}
	}
	got, _ := Compile(own("paladin", "Ice Bolt", "Zeal"), "paladin", c, lib("paladin"), 30, func(string) bool { return true })
	if names := got.Rotation.Names(delivery.RoleAttack); !slices.Equal(names, []string{"Zeal"}) {
		t.Errorf("another class's skill compiled: %v", names)
	}
}

func TestCompileNeverFallsBackToAnotherClass(t *testing.T) {
	c := caps(t)
	if _, err := Compile(own("sorceress", "Ice Bolt"), "paladin", c, lib("paladin"), 30, nil); err == nil || !strings.Contains(err.Error(), "sorceress") || !strings.Contains(err.Error(), "paladin") {
		t.Errorf("class mismatch: %v", err)
	}
	if _, err := Compile(Example("paladin"), "paladin", c, lib("sorceress"), 30, nil); err == nil || !strings.Contains(err.Error(), "paladin") {
		t.Errorf("library of another class: %v", err)
	}
	other := lib("paladin")
	other.Example = lib("sorceress").Example
	if _, err := Compile(Example("paladin"), "paladin", c, other, 30, func(string) bool { return true }); err == nil {
		t.Error("an example of another class must be refused")
	}
}

func TestPresetStagesFirstReachedWins(t *testing.T) {
	p := &Preset{ID: "x", Class: "paladin", Stages: []Stage{
		{FromLevel: 18, Requires: "Blessed Hammer", Slots: []delivery.Slot{{Skill: "Blessed Hammer", Role: delivery.RoleAttack}}},
		{FromLevel: 12, Requires: "Zeal", Slots: []delivery.Slot{{Skill: "Zeal", Role: delivery.RoleAttack}}},
		{Slots: []delivery.Slot{{Skill: "Attack", Role: delivery.RoleAttack}}},
	}}
	zeal := func(n string) bool { return n == "Zeal" }
	for _, tc := range []struct {
		clvl  int
		known func(string) bool
		want  string
	}{{11, zeal, "Attack"}, {12, zeal, "Zeal"}, {30, zeal, "Zeal"}, {30, func(string) bool { return true }, "Blessed Hammer"}} {
		if got := p.At(tc.clvl, tc.known).Names(delivery.RoleAttack); len(got) != 1 || got[0] != tc.want {
			t.Errorf("clvl %d: %v, want %s", tc.clvl, got, tc.want)
		}
	}
	r := p.At(30, zeal)
	r.Slots[0].Skill = "changed"
	if p.Stages[1].Slots[0].Skill != "Zeal" {
		t.Error("At must hand out a copy")
	}
}

func TestStoreMissingIsExampleAndSaveKeepsBak(t *testing.T) {
	dir := t.TempDir()
	if _, err := StoreFor(dir, "../x"); err == nil {
		t.Error("a path as hero name")
	}
	st, err := StoreFor(dir, "Palli")
	if err != nil {
		t.Fatal(err)
	}
	f, saved, err := st.Load("paladin")
	if err != nil || saved || f.Follow != FollowExample || f.Class != "paladin" {
		t.Fatalf("missing file: %+v %v %v", f, saved, err)
	}
	if err := st.Save(own("paladin", "Zeal")); err != nil {
		t.Fatal(err)
	}
	if err := st.Save(own("paladin", "Smite")); err != nil {
		t.Fatal(err)
	}
	f, saved, _ = st.Load("paladin")
	if !saved || f.Slots[0].Skill != "Smite" {
		t.Fatalf("saved %+v", f)
	}
	if err := st.Undo(); err != nil {
		t.Fatal(err)
	}
	if f, _, _ = st.Load("paladin"); f.Slots[0].Skill != "Zeal" {
		t.Fatalf("undo: %+v", f)
	}
	if err := os.WriteFile(st.Path, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Load("paladin"); err == nil || !strings.Contains(err.Error(), filepath.Base(st.Path)) {
		t.Errorf("a broken file must be an error naming the file: %v", err)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "*.tmp*")); len(m) != 0 {
		t.Errorf("temp files left: %v", m)
	}
}
