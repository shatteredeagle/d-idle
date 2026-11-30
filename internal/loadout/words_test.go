package loadout

import (
	"slices"
	"strings"
	"testing"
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
		if !d.Active() {
			t.Errorf("%q is not active: the Fighter reads every v1 word (card wordsexec)", id)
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
	ok := `{"id":"tough","label":"tough","phrase":"p","meaning":"One line.","applies":["damage"],"predicate":"targetIs","kinds":["boss"],"reveal":"word.tough","price":5}`
	if _, err := ParseWords([]byte(row(ok))); err != nil {
		t.Fatalf("a good row: %v", err)
	}
	for name, tc := range map[string]struct{ doc, want string }{
		"schema":      {`{"schema":"x","words":[]}`, "schema"},
		"unknown":     {row(strings.Replace(ok, `"price":5`, `"price":5,"color":1`, 1)), "color"},
		"duplicate":   {row(ok + "," + ok), "duplicate"},
		"meaning":     {row(strings.Replace(ok, "One line.", "Two. Lines.", 1)), "meaning"},
		"applies":     {row(strings.Replace(ok, `["damage"]`, `["passive"]`, 1)), "passive"},
		"predicate":   {row(strings.Replace(ok, "targetIs", "always", 1)), "always"},
		"reveal":      {row(strings.Replace(ok, "word.tough", "tough", 1)), "reveal"},
		"price":       {row(strings.Replace(ok, `"price":5`, `"price":-1`, 1)), "price"},
		"n":           {row(strings.Replace(ok, `"price":5`, `"price":5,"n":{"default":4,"choices":[3,5]}`, 1)), "default 4"},
		"amountwords": {row(strings.Replace(ok, `"price":5`, `"price":5,"n":{"default":3,"choices":[3,5],"words":["few"]}`, 1)), "amount words"},
		"trailing":    {row(ok) + "{}", "trailing"},
		"nokinds":     {row(strings.Replace(ok, `"kinds":["boss"],`, "", 1)), "needs kinds"},
		"kind":        {row(strings.Replace(ok, `["boss"]`, `["rare"]`, 1)), "rare"},
		"noparam":     {row(strings.Replace(strings.Replace(ok, "targetIs", "enemyWithin", 1), `"kinds":["boss"],`, "", 1)), "needs a number"},
		"both":        {row(strings.Replace(strings.Replace(ok, "targetIs", "crowdAtLeast", 1), `"kinds":["boss"],`, `"param":3,"n":{"default":3,"choices":[3]},`, 1)), "not both"},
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
		f := &File{Schema: Schema, Class: tc.class, Slots: []Slot{tc.slot, {Skill: "Attack"}}} // Attack: the fallback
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

// Amount words say every number as words (card loadoutamounts); CheckAmounts refuses any amount but the default until
// the amounts unlock is earned, for a Paladin and a Sorceress list alike.
func TestAmountWordsAndLock(t *testing.T) {
	w, _ := ShippedWords()
	for _, id := range []string{"groups", "hurt", "mana"} {
		d, _ := w.Word(id)
		if d.N == nil || len(d.N.Words) != len(d.N.Choices) {
			t.Fatalf("%s: amount words %v for choices", id, d.N)
		}
		for _, x := range d.N.Words {
			if strings.ContainsAny(x, "0123456789") {
				t.Errorf("%s: %q holds a digit", id, x)
			}
		}
	}
	for _, skill := range []string{"Holy Bolt", "Ice Bolt"} {
		def := &File{Class: "x", Slots: []Slot{{Skill: skill, When: []Word{{Word: "hurt", N: 50}, {Word: "tough"}}}}}
		if err := CheckAmounts(w, def); err != nil {
			t.Errorf("%s: the default amount is always allowed: %v", skill, err)
		}
		pick := &File{Class: "x", Slots: []Slot{{Skill: skill, When: []Word{{Word: "hurt", N: 25}}}}}
		err := CheckAmounts(w, pick)
		e, ok := err.(*Error)
		if !ok || len(e.Problems) != 1 || e.Problems[0].Code != CodeAmountLocked || e.Problems[0].Slot != 0 {
			t.Errorf("%s: want word_amount_locked on slot 0, got %v", skill, err)
		}
	}
}
