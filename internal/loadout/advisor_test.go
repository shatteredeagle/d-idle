package loadout

import (
	"slices"
	"strings"
	"testing"
)

func advisorTable(t *testing.T) *AdvisorTable {
	t.Helper()
	a, err := ShippedAdvisor()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func ids(as []Advice) []string {
	out := make([]string, len(as))
	for i, a := range as {
		out[i] = a.ID
	}
	return out
}

func TestAdvisePaladin(t *testing.T) {
	at, c := advisorTable(t), caps(t)
	f := own("paladin", "Zeal", "Holy Bolt", "Might", "Holy Fire", "Zeal")
	got := Advise(at, f, "paladin", c, knows("Zeal", "Holy Bolt", "Might", "Holy Fire"))
	want := []string{"redundant:Zeal", "unreachable:Might:Holy Fire", "melee_first:Zeal:Holy Bolt", "all_mana"}
	if !slices.Equal(ids(got), want) {
		t.Fatalf("notes %v, want %v", ids(got), want)
	}
	for _, a := range got {
		if strings.ContainsAny(a.Text, "0123456789{}") || a.Text == "" {
			t.Errorf("%s: text %q must be plain words", a.ID, a.Text)
		}
	}
	// the edits do what their label says
	mf := got[2].Apply
	if mf == nil || mf.Op != ApplyMove || mf.Label != "Move Holy Bolt above Zeal" {
		t.Fatalf("melee_first apply %+v", mf)
	}
	s, err := ApplyAdvice(f.Slots, *mf)
	if err != nil || s[0].Skill != "Holy Bolt" || s[1].Skill != "Zeal" || len(s) != 5 {
		t.Fatalf("move: %v %v", s, err)
	}
	r, err := ApplyAdvice(f.Slots, *got[0].Apply)
	if err != nil || len(r) != 4 || r[3].Skill != "Holy Fire" {
		t.Fatalf("remove: %v %v", r, err)
	}
	if len(f.Slots) != 5 || f.Slots[0].Skill != "Zeal" {
		t.Fatal("ApplyAdvice must not change the input")
	}
	if got[3].Apply != nil {
		t.Error("all_mana is a hint only: no edit")
	}
	// a word on the first row lifts melee_first; a learned free attack lifts all_mana
	f2 := own("paladin", "Zeal", "Holy Bolt", "Attack")
	f2.Slots[0].When = []Word{{Word: "close"}}
	if g := ids(Advise(at, f2, "paladin", c, knows("Zeal", "Holy Bolt"))); slices.Contains(g, "all_mana") || slices.ContainsFunc(g, func(s string) bool { return strings.HasPrefix(s, "melee_first") }) {
		t.Errorf("notes %v", g)
	}
}

// The Sorceress names Lightning and Chain Lightning, both blocked: one note each, with Remove.
func TestAdviseSorceressBlocked(t *testing.T) {
	at, c := advisorTable(t), caps(t)
	f := own("sorceress", "Ice Bolt", "Lightning", "Chain Lightning")
	got := Advise(at, f, "sorceress", c, knows("Ice Bolt", "Lightning", "Chain Lightning"))
	want := []string{"blocked:Lightning", "blocked:Chain Lightning", "all_mana"}
	if !slices.Equal(ids(got), want) {
		t.Fatalf("notes %v, want %v", ids(got), want)
	}
	if a := got[0].Apply; a == nil || a.Op != ApplyRemove || a.Slot != 1 || !strings.Contains(got[0].Text, "not supported yet") {
		t.Fatalf("blocked note %+v", got[0])
	}
	if n := Advise(at, Example("sorceress"), "sorceress", c, nil); n != nil {
		t.Errorf("a followed list gets no notes: %v", n)
	}
}

func TestAdvisorTableIsStrict(t *testing.T) {
	for _, bad := range []struct{ doc, want string }{
		{`{"schema":"didle.advisor/1","rules":[{"rule":"guess","text":"x"}]}`, `"guess"`},
		{`{"schema":"didle.advisor/1","rules":[{"rule":"all_mana","text":"x","apply":"remove","label":"y"}]}`, "cannot apply"},
		{`{"schema":"didle.advisor/1","rules":[{"rule":"blocked","text":"x 3","apply":"remove","label":"y"}]}`, "no numbers"},
		{`{"schema":"didle.advisor/1","rules":[{"rule":"blocked","text":"x","apply":"remove"}]}`, "label"},
	} {
		if _, err := ParseAdvisor([]byte(bad.doc)); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("%s: err %v, want %s", bad.doc, err, bad.want)
		}
	}
	if _, err := ApplyAdvice(nil, AdviceApply{Op: ApplyRemove, Slot: 0}); err == nil {
		t.Error("an edit outside the list must fail")
	}
}
