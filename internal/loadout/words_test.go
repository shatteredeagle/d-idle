package loadout

import (
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/delivery"
)

func TestWordLabels(t *testing.T) {
	w, _ := ShippedWords()
	far, _ := w.Word("far")
	hurt, _ := w.Word("hurt")
	if l := far.Labels(); !slices.Contains(l, "Attack") || slices.Contains(l, "Keep up") {
		t.Errorf("far: %v", l)
	}
	if l := hurt.Labels(); !slices.Contains(l, "Keep up") || !slices.Contains(l, "Aura") || slices.Contains(l, "Curse") {
		t.Errorf("hurt: %v", l)
	}
}

func TestShippedWordsLoad(t *testing.T) {
	w, err := ShippedWords()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"tough", "groups", "hurt", "opening", "mana", "close", "far"} {
		d, ok := w.Word(id)
		if !ok {
			t.Errorf("the v1 word %q is missing", id)
			continue
		}
		if d.Active() {
			t.Errorf("%q is active: no executor reads a word yet", id)
		}
		if d.Reveal != "word."+id || d.Price <= 0 {
			t.Errorf("%q: reveal %q price %d", id, d.Reveal, d.Price)
		}
	}
}

func TestParseWordsRejects(t *testing.T) {
	row := func(s string) string {
		return `{"schema":"didle.words/1","words":[` + s + `]}`
	}
	ok := `{"id":"tough","label":"tough","phrase":"p","meaning":"One line.","applies":["damage"],"predicate":"targetIs","reveal":"word.tough","price":5}`
	if _, err := ParseWords([]byte(row(ok))); err != nil {
		t.Fatalf("a good row: %v", err)
	}
	for name, tc := range map[string]struct{ doc, want string }{
		"schema":    {`{"schema":"x","words":[]}`, "schema"},
		"unknown":   {row(strings.Replace(ok, `"price":5`, `"price":5,"color":1`, 1)), "color"},
		"duplicate": {row(ok + "," + ok), "duplicate"},
		"meaning":   {row(strings.Replace(ok, "One line.", "Two. Lines.", 1)), "meaning"},
		"applies":   {row(strings.Replace(ok, `["damage"]`, `["passive"]`, 1)), "passive"},
		"predicate": {row(strings.Replace(ok, "targetIs", "always", 1)), "always"},
		"reveal":    {row(strings.Replace(ok, "word.tough", "tough", 1)), "reveal"},
		"price":     {row(strings.Replace(ok, `"price":5`, `"price":-1`, 1)), "price"},
		"n":         {row(strings.Replace(ok, `"price":5`, `"price":5,"n":{"default":4,"choices":[3,5]}`, 1)), "default 4"},
		"trailing":  {row(ok) + "{}", "trailing"},
	} {
		_, err := ParseWords([]byte(tc.doc))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want an error naming %q, got %v", name, tc.want, err)
		}
	}
}

// The validator knows the words for two builds: a Paladin melee and aura list, a Sorceress missile list.
func TestValidateKnowsWords(t *testing.T) {
	c := caps(t)
	slot := func(skill, word string, n int) Slot { return Slot{Skill: skill, When: []Word{{Word: word, N: n}}} }
	for _, tc := range []struct {
		class string
		slot  Slot
		code  string
	}{
		{"paladin", slot("Zeal", "tough", 0), ""},
		{"paladin", slot("Might", "hurt", 25), ""},
		{"sorceress", slot("Ice Bolt", "far", 0), ""},
		{"sorceress", slot("Frozen Armor", "far", 0), CodeWordNotForUse},
		{"paladin", slot("Might", "far", 0), CodeWordNotForUse},
		{"sorceress", slot("Ice Bolt", "mana", 33), CodeWordNumber},
		{"paladin", slot("Zeal", "tough", 3), CodeWordNumber},
		{"paladin", slot("Zeal", "sometimes", 0), CodeWordUnknown},
	} {
		f := &File{Schema: Schema, Class: tc.class, Slots: []Slot{tc.slot}}
		got := codes(Validate(f, tc.class, c, lib(tc.class)))
		if tc.code == "" && len(got) > 0 || tc.code != "" && !slices.Contains(got, tc.code) {
			t.Errorf("%s %+v: want %q, got %v", tc.class, tc.slot, tc.code, got)
		}
	}
}

func TestCheckLocked(t *testing.T) {
	f := &File{Schema: Schema, Class: "paladin", Slots: []Slot{
		{Skill: "Zeal", When: []Word{{Word: "tough"}}},
		{Skill: "Smite", When: []Word{{Word: "groups"}}},
		{Skill: "Might", When: []Word{{Word: "hurt"}}, Sealed: true},
	}}
	usable := func(w string) bool { return w == "tough" }
	err := CheckLocked(f, usable)
	if got := codes(err); !slices.Equal(got, []string{CodeWordLocked}) || !strings.Contains(err.Error(), "groups") {
		t.Errorf("want one word_locked naming groups, got %v", err)
	}
	if err := CheckLocked(f, func(string) bool { return true }); err != nil {
		t.Errorf("all usable: %v", err)
	}
}

// Behaviour-neutral: a known word is "not active yet", so the slot compiles exactly as without it, for two builds;
// an unknown word still makes the slot never apply.
func TestCompileWordsNotActiveYet(t *testing.T) {
	c := caps(t)
	all := func(string) bool { return true }
	for _, tc := range []struct {
		class string
		plain []string
		word  string
	}{
		{"paladin", []string{"Holy Shield", "Zeal", "Might"}, "tough"},
		{"sorceress", []string{"Frozen Armor", "Ice Bolt", "Frost Nova"}, "groups"},
	} {
		base, err := Compile(own(tc.class, tc.plain...), tc.class, c, lib(tc.class), 30, all)
		if err != nil {
			t.Fatal(err)
		}
		f := own(tc.class, tc.plain...)
		for i := range f.Slots {
			f.Slots[i].When = []Word{{Word: tc.word}}
		}
		got, err := Compile(f, tc.class, c, lib(tc.class), 30, all)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.Rotation.Names(delivery.RoleAttack), base.Rotation.Names(delivery.RoleAttack)) ||
			!slices.Equal(got.Rotation.Names(delivery.RoleUpkeep), base.Rotation.Names(delivery.RoleUpkeep)) ||
			!slices.Equal(got.Rotation.Names(delivery.RoleAura), base.Rotation.Names(delivery.RoleAura)) {
			t.Errorf("%s: words changed the rotation: %+v vs %+v", tc.class, got.Rotation, base.Rotation)
		}
		if len(got.Notes) != len(tc.plain) || got.Notes[0].Code != NoteWordInactive {
			t.Errorf("%s: want one inactive note per slot, got %+v", tc.class, got.Notes)
		}
		f.Slots[0].When = []Word{{Word: "sometimes"}}
		got, _ = Compile(f, tc.class, c, lib(tc.class), 30, all)
		if slices.Contains(got.Rotation.Names(delivery.RoleUpkeep), tc.plain[0]) {
			t.Errorf("%s: an unknown word must keep the slot out", tc.class)
		}
	}
}
