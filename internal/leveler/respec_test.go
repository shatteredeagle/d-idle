package leveler

import (
	"errors"
	"strings"
	"testing"
)

// buildJSON makes a minimal table of class with the given respec key text ("" for none).
func buildJSON(class, name, respec string) []byte {
	if respec != "" {
		respec = `,` + respec
	}
	return []byte(`{"build":"` + name + `","class":"` + class + `","combat":"x","rows":[
	 {"clvl":2,"vitality":5,"skills":[{"skill":"A","points":1}]},
	 {"clvl":3,"vitality":5,"skills":[{"skill":"A","points":1}]}]` + respec + `}`)
}

const goodStep = `"respec":{"enabled":true,"at_clvl":3,"to":"tgt","respend_pool":[{"skill":"B","points":2}],"stats":{"strength":4,"vitality":6}}`

func TestRespecStepParse(t *testing.T) {
	b, err := ParseBuild(buildJSON("sorceress", "src", goodStep))
	if err != nil {
		t.Fatal(err)
	}
	if len(b.RespecSteps) != 1 || b.Respec != 0 {
		t.Fatalf("steps %+v respec %d", b.RespecSteps, b.Respec)
	}
	s := b.RespecSteps[0]
	if s.Difficulty != "normal" || !s.Enabled || s.To != "tgt" || s.Stats != [numAttr]int{4, 0, 6, 0} || s.Pool[0].Points != 2 {
		t.Fatalf("step %+v", s)
	}
}

func TestRespecOldShapesUnchanged(t *testing.T) {
	for _, r := range []string{"", `"respec":null`, `"respec":{"enabled":false}`, `"respec":{"at_clvl":3,"respend_pool":[{"skill":"B","points":2}]}`} {
		b, err := ParseBuild(buildJSON("paladin", "old", r))
		if err != nil {
			t.Fatalf("%q: %v", r, err)
		}
		if len(b.RespecSteps) != 0 {
			t.Errorf("%q: old shape produced steps %+v", r, b.RespecSteps)
		}
	}
	b, _ := ParseBuild(buildJSON("paladin", "old", `"respec":{"at_clvl":3,"respend_pool":[{"skill":"B","points":2}]}`))
	if b.Respec != 3 || len(b.RespecPool) != 1 {
		t.Errorf("documented pool lost: %d %v", b.Respec, b.RespecPool)
	}
}

func TestRespecStepErrors(t *testing.T) {
	step := func(extra string) string {
		return `{"at_clvl":3,"to":"tgt","respend_pool":[{"skill":"B","points":2}]` + extra + `}`
	}
	cases := []struct {
		name, respec string
		want         error
	}{
		{"both", `"respec":` + step(``) + `,"respec_steps":[` + step(``) + `]`, ErrRespecBoth},
		{"duplicate difficulty", `"respec_steps":[` + step(``) + `,` + step(``) + `]`, ErrRespecDuplicate},
		{"unknown difficulty", `"respec":` + step(`,"difficulty":"first"`), ErrRespecBad},
		{"no clvl", `"respec":{"to":"tgt","respend_pool":[{"skill":"B","points":1}]}`, ErrRespecBad},
		{"enabled without pool", `"respec":{"enabled":true,"at_clvl":3,"to":"tgt"}`, ErrRespecBad},
		{"zero pool entry", `"respec":{"at_clvl":3,"to":"tgt","respend_pool":[{"skill":"B","points":0}]}`, ErrRespecBad},
		{"negative stat", `"respec":` + step(`,"stats":{"energy":-1}`), ErrRespecBad},
		{"list entry without to", `"respec_steps":[{"at_clvl":3}]`, ErrRespecBad},
	}
	for _, c := range cases {
		if _, err := ParseBuild(buildJSON("sorceress", "src", c.respec)); !errors.Is(err, c.want) {
			t.Errorf("%s: err %v, want %v", c.name, err, c.want)
		}
	}
	// two difficulties in the list form are fine
	ok := `"respec_steps":[` + step(``) + `,` + step(`,"difficulty":"nightmare"`) + `]`
	if b, err := ParseBuild(buildJSON("sorceress", "src", ok)); err != nil || len(b.RespecSteps) != 2 {
		t.Errorf("list form: %v %v", b, err)
	}
}

func srcBuild(t *testing.T, enabled bool) *Build {
	t.Helper()
	r := strings.Replace(goodStep, `"enabled":true`, `"enabled":`+map[bool]string{true: "true", false: "false"}[enabled], 1)
	b, err := ParseBuild(buildJSON("sorceress", "src", r))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestNextRespecTokenRule(t *testing.T) {
	b := srcBuild(t, true)
	ready := RespecState{Clvl: 3, Difficulty: "normal", TokenOpen: true, Locked: true, AutoSpend: true}
	if d := b.NextRespec(ready); d.Step == nil || d.Step.To != "tgt" {
		t.Fatalf("ready: %+v", d)
	}
	for name, mut := range map[string]func(*RespecState){
		"below clvl":       func(s *RespecState) { s.Clvl = 2 },
		"token not open":   func(s *RespecState) { s.TokenOpen = false },
		"already done":     func(s *RespecState) { s.Status = map[string]string{"normal": RespecDone} },
		"already missed":   func(s *RespecState) { s.Status = map[string]string{"normal": RespecMissed} },
		"other difficulty": func(s *RespecState) { s.Difficulty = "nightmare"; s.Status = map[string]string{"normal": RespecDone} },
	} {
		s := ready
		mut(&s)
		if d := b.NextRespec(s); d.Step != nil {
			t.Errorf("%s: acted %+v", name, d)
		}
	}
	// D4: not locked or Auto-spend off: no action, but a question
	for _, mut := range []func(*RespecState){func(s *RespecState) { s.Locked = false }, func(s *RespecState) { s.AutoSpend = false }} {
		s := ready
		mut(&s)
		if d := b.NextRespec(s); d.Step != nil || !d.Ask {
			t.Errorf("agency: %+v", d)
		}
	}
	// the token rule never asks when the token is closed
	s := ready
	s.TokenOpen, s.Locked = false, false
	if d := b.NextRespec(s); d.Step != nil || d.Ask {
		t.Errorf("closed token asked: %+v", d)
	}
}

func TestNextRespecNeverGoesBack(t *testing.T) {
	b := srcBuild(t, true)
	// hero already in Nightmare with the Normal step unused: MISSED, and the Nightmare token is NOT used for it (D2)
	d := b.NextRespec(RespecState{Clvl: 40, Difficulty: "nightmare", TokenOpen: true, Locked: true, AutoSpend: true})
	if d.Step != nil || len(d.Missed) != 1 || d.Missed[0].Difficulty != "normal" {
		t.Fatalf("%+v", d)
	}
	if d := b.NextRespec(RespecState{Clvl: 5, Difficulty: "bogus", TokenOpen: true}); d.Step != nil || d.Why == "" {
		t.Errorf("unknown difficulty acted: %+v", d)
	}
}

func TestNextRespecDisabledOrAbsent(t *testing.T) {
	st := RespecState{Clvl: 50, Difficulty: "normal", TokenOpen: true, Locked: true, AutoSpend: true}
	if d := srcBuild(t, false).NextRespec(st); d.Step != nil || d.Ask || len(d.Missed) != 0 {
		t.Errorf("disabled step: %+v", d)
	}
	// Second build (Paladin) with no respec row: nothing happens, whatever the state.
	pal, err := ParseBuild(buildJSON("paladin", "pal", ""))
	if err != nil {
		t.Fatal(err)
	}
	if d := pal.NextRespec(st); d.Step != nil || d.Ask || len(d.Missed) != 0 || d.Why != "" {
		t.Errorf("no-respec build: %+v", d)
	}
	if d := pal.NextRespec(RespecState{Clvl: 50, Difficulty: "hell"}); d.Step != nil {
		t.Errorf("%+v", d)
	}
}

func TestRespecAfter(t *testing.T) {
	src := srcBuild(t, true)
	to, err := ParseBuild([]byte(`{"build":"tgt","class":"sorceress","combat":"x","rows":[
	 {"clvl":2,"skills":[{"skill":"B","points":1,"quest":"den_of_evil"}]},
	 {"clvl":3,"skills":[{"skill":"B","points":1}]},
	 {"clvl":4,"vitality":5}]}`))
	if err != nil {
		t.Fatal(err)
	}
	after, err := src.RespecSteps[0].After(to, "sorceress")
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Rows) != 2 || after.Rows[0].Clvl != 3 || after.Rows[1].Clvl != 4 || after.Rows[0].Attr != [numAttr]int{4, 0, 6, 0} {
		t.Fatalf("rows %+v", after.Rows)
	}
	// the tagged point rides in the pool row, so with no quest points it is not bought
	h := Have{Level: 3, StatPts: 10, SkillPts: 3}
	got := after.Plan(h, nil, nil)
	skills := 0
	for _, a := range got {
		if a.Kind == KindSkill {
			skills++
		}
	}
	if skills != 2 {
		t.Fatalf("skills bought %d, want the 2 pool points: %v", skills, got)
	}
	h.QuestPts = 1
	skills = 0
	for _, a := range after.Plan(h, nil, nil) {
		if a.Kind == KindSkill {
			skills++
		}
	}
	if skills != 3 {
		t.Fatalf("with a quest point: %d, want 3", skills)
	}
	if len(src.Rows) != 2 || len(src.RespecSteps) != 1 {
		t.Error("After changed the source build")
	}
	if _, err := src.RespecSteps[0].After(to, "paladin"); !errors.Is(err, ErrWrongClass) {
		t.Errorf("wrong class: %v", err)
	}
	short := *to
	short.Rows = to.Rows[:1]
	if _, err := src.RespecSteps[0].After(&short, "sorceress"); !errors.Is(err, ErrRespecBad) {
		t.Errorf("short target: %v", err)
	}
	if _, err := src.RespecSteps[0].After(nil, "sorceress"); !errors.Is(err, ErrRespecBad) {
		t.Errorf("nil target: %v", err)
	}
}

// A second build with a step (synthetic fixture, not shipped data): the planner and After work for a Paladin the same way.
func TestRespecPaladinStep(t *testing.T) {
	src, err := ParseBuild(buildJSON("paladin", "pal_src", goodStep))
	if err != nil {
		t.Fatal(err)
	}
	st := RespecState{Clvl: 3, Difficulty: "normal", TokenOpen: true, Locked: true, AutoSpend: true}
	d := src.NextRespec(st)
	if d.Step == nil || d.Step.To != "tgt" || d.Ask {
		t.Fatalf("paladin step not planned: %+v", d)
	}
	to, err := ParseBuild(buildJSON("paladin", "tgt", ""))
	if err != nil {
		t.Fatal(err)
	}
	to.Rows = append(to.Rows, Row{Clvl: 4})
	after, err := d.Step.After(to, src.Class)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Rows) != 2 || after.Rows[0].Clvl != 3 || after.Rows[0].Attr != [numAttr]int{4, 0, 6, 0} {
		t.Fatalf("rows %+v", after.Rows)
	}
	if _, err := d.Step.After(to, "sorceress"); !errors.Is(err, ErrWrongClass) {
		t.Errorf("cross class: %v", err)
	}
}

// The refund key (card respecdriver): absent is the game's reset, skills and stats are the fork's split, anything else is an
// error. Two classes, so the rule is not a Sorceress one.
func TestRespecRefund(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		for _, c := range []struct{ key, want string }{{``, RefundBoth}, {`,"refund":"both"`, RefundBoth}, {`,"refund":"Skills"`, RefundSkills}, {`,"refund":"stats"`, RefundStats}} {
			r := strings.Replace(goodStep, `"to":"tgt"`, `"to":"tgt"`+c.key, 1)
			b, err := ParseBuild(buildJSON(class, "src", r))
			if err != nil {
				t.Fatalf("%s %q: %v", class, c.key, err)
			}
			if got := b.RespecSteps[0].Refund; got != c.want || b.RespecSteps[0].GameBehaviour() != (c.want == RefundBoth) {
				t.Errorf("%s %q: refund %q (game behaviour %v), want %q", class, c.key, got, b.RespecSteps[0].GameBehaviour(), c.want)
			}
		}
		bad := strings.Replace(goodStep, `"to":"tgt"`, `"to":"tgt","refund":"gold"`, 1)
		if _, err := ParseBuild(buildJSON(class, "src", bad)); !errors.Is(err, ErrRespecBad) {
			t.Errorf("%s: refund gold: %v", class, err)
		}
	}
}
