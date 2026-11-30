package loadout

import (
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/delivery"
)

func previewTable(t *testing.T) *PreviewTable {
	t.Helper()
	p, err := ShippedPreview()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func knows(names ...string) func(string) bool {
	return func(n string) bool { return n == "Attack" || slices.Contains(names, n) }
}

type previewCase struct {
	class string
	file  *File
	known func(string) bool
	// preset -> "cast pick|aura pick|row:state ..." (the plain attack and no aura are "")
	want map[string]string
}

func previewCases() []previewCase {
	pal := &File{Schema: Schema, Class: "paladin", Slots: []Slot{
		{Skill: "Prayer", When: []Word{{Word: "hurt", N: 50}}}, {Skill: "Holy Fire", When: []Word{{Word: "tough"}}}, {Skill: "Might"},
		{Skill: "Zeal"}, {Skill: "Holy Bolt"}, {Skill: "Blessed Hammer", When: []Word{{Word: "groups", N: 5}}}, {Skill: "Charge"}}}
	sor := &File{Schema: Schema, Class: "sorceress", Slots: []Slot{
		{Skill: "Frozen Armor"}, {Skill: "Frost Nova", When: []Word{{Word: "groups", N: 5}}}, {Skill: "Ice Blast", When: []Word{{Word: "tough"}}},
		{Skill: "Ice Bolt"}, {Skill: "Lightning"}, {Skill: "Chain Lightning"}}}
	return []previewCase{
		{"paladin", pal, knows("Zeal", "Holy Bolt", "Holy Fire", "Might", "Prayer", "Charge"), map[string]string{
			"boss":    "Zeal|Holy Fire|Prayer:skipped, Blessed Hammer:skipped, Charge:skipped, Holy Bolt:later, Might:later",
			"pack":    "Zeal|Might|Holy Fire:skipped, Prayer:skipped",
			"lowlife": "Zeal|Prayer|Holy Fire:later",
			"lowmana": "|Might|Zeal:skipped, Holy Bolt:skipped",
			"caster":  "Zeal*|Might|",
			"melee":   "Zeal|Might|",
		}},
		{"sorceress", sor, knows("Frozen Armor", "Frost Nova", "Ice Blast", "Ice Bolt", "Lightning", "Chain Lightning"), map[string]string{
			"boss":    "Ice Blast||Frozen Armor:kept, Frost Nova:skipped, Ice Bolt:later, Lightning:skipped, Chain Lightning:skipped",
			"pack":    "Frost Nova||Ice Blast:later",
			"lowlife": "Ice Bolt||Frost Nova:skipped, Ice Blast:skipped",
			"lowmana": "||Ice Bolt:skipped, Frozen Armor:kept",
			"caster":  "Ice Bolt||",
			"melee":   "Ice Bolt||",
		}},
	}
}

// One table row per preset and class: the pick of each lane and the state of the named rows, every reason plain.
func TestPreviewPerPresetTwoClasses(t *testing.T) {
	pt, c := previewTable(t), caps(t)
	for _, tc := range previewCases() {
		for _, p := range pt.Presets {
			t.Run(tc.class+"/"+p.ID, func(t *testing.T) {
				want, ok := tc.want[p.ID]
				if !ok {
					t.Fatalf("no expectation for preset %q", p.ID)
				}
				s, _, err := pt.Situation(p.ID, nil)
				if err != nil {
					t.Fatal(err)
				}
				r, err := Preview(pt, tc.file, tc.class, c, lib(tc.class), 20, tc.known, s)
				if err != nil {
					t.Fatal(err)
				}
				parts := strings.SplitN(want, "|", 3)
				cast, approach := strings.CutSuffix(parts[0], "*")
				if got := r.Pick(LaneCast); got != cast {
					t.Errorf("cast pick %q, want %q", got, cast)
				}
				if got := r.Pick(LaneAura); got != parts[1] {
					t.Errorf("aura pick %q, want %q", got, parts[1])
				}
				if r.Lanes[0].Approach != approach {
					t.Errorf("approach %v, want %v", r.Lanes[0].Approach, approach)
				}
				states := map[string]string{}
				for _, l := range r.Lanes {
					for _, row := range l.Rows {
						states[row.Skill] = row.State
						if row.Why == "" || strings.ContainsAny(row.Why, "0123456789") {
							t.Errorf("%s: reason %q must be plain words", row.Skill, row.Why)
						}
					}
				}
				for _, w := range strings.Split(parts[2], ", ") {
					if w == "" {
						continue
					}
					sk, st, _ := strings.Cut(w, ":")
					if states[sk] != st {
						t.Errorf("%s: state %q, want %q (%v)", sk, states[sk], st, r.Lanes)
					}
				}
			})
		}
	}
}

// The preview's pick is what the executor plays: the rotation Compile writes, narrowed by the Fighter's word test, and
// the first known attack (with mana in the pool) of what remains.
func TestPreviewAgreesWithTheExecutorPath(t *testing.T) {
	pt, c := previewTable(t), caps(t)
	for _, tc := range previewCases() {
		for _, p := range pt.Presets {
			s, _, _ := pt.Situation(p.ID, nil)
			comp, err := Compile(tc.file, tc.class, c, lib(tc.class), 20, tc.known)
			if err != nil {
				t.Fatal(err)
			}
			want := ""
			for _, sl := range Narrow(comp.Rotation, s).Slots {
				row, _ := c.Row(sl.Skill)
				if sl.Role == delivery.RoleAttack && tc.known(sl.Skill) && !(row.Mana != nil && s.ManaPct == 0) {
					want = sl.Skill
					break
				}
			}
			r, _ := Preview(pt, tc.file, tc.class, c, lib(tc.class), 20, tc.known, s)
			if got := r.Pick(LaneCast); got != want {
				t.Errorf("%s/%s: preview picks %q, the executor path %q", tc.class, p.ID, got, want)
			}
		}
	}
}

func TestPreviewSituationTweaksAndErrors(t *testing.T) {
	pt := previewTable(t)
	s, ch, err := pt.Situation("boss", map[string]string{"distance": "far"})
	if err != nil || !s.TargetBoss || s.TargetDist <= 20 || ch["distance"] != "far" || ch["target"] != "boss" {
		t.Fatalf("boss with far: %+v %v %v", s, ch, err)
	}
	for _, bad := range []struct {
		preset string
		tw     map[string]string
		want   string
	}{{"nope", nil, `"nope"`}, {"boss", map[string]string{"life": "dead"}, `"dead"`}, {"", map[string]string{"life": "low"}, "nothing chosen"}} {
		if _, _, err := pt.Situation(bad.preset, bad.tw); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("%v %v: err %v, want %s", bad.preset, bad.tw, err, bad.want)
		}
	}
	if _, err := ParsePreview([]byte(`{"schema":"didle.preview/1","intro":"x","tweaks":[{"id":"a","label":"A","options":[{"id":"o","label":"o","set":{"gold":1}}]}],"presets":[{"id":"p","label":"P","tweaks":{"a":"o"}}]}`)); err == nil || !strings.Contains(err.Error(), `"gold"`) {
		t.Errorf("an unknown situation field must be refused: %v", err)
	}
}

// Every option value sits clearly on one side of every line a word can draw, so no preset is a coin toss.
func TestPreviewOptionsAreClear(t *testing.T) {
	pt := previewTable(t)
	words, _ := ShippedWords()
	field := map[string]string{"crowdAtLeast": "crowd", "heroLifeBelowPct": "life", "manaAbovePct": "mana",
		"castsOnTargetBelow": "casts", "enemyWithin": "nearest", "targetDistAbove": "dist"}
	for _, d := range words.List {
		f, ok := field[d.Predicate]
		if !ok {
			continue
		}
		lines := []int{d.Param}
		if d.N != nil {
			lines = d.N.Choices
		}
		for _, tw := range pt.Tweaks {
			for _, o := range tw.Options {
				v, set := o.Set[f]
				if set && slices.Contains(lines, int(v)) {
					t.Errorf("%s option %s sets %s=%v on the line of the word %q", tw.ID, o.ID, f, v, d.ID)
				}
			}
		}
	}
	if len(pt.Presets) != 6 || pt.Intro != "This shows which skill your loadout would pick. It does not predict how the fight goes." {
		t.Errorf("six presets and the agreed intro line: %d %q", len(pt.Presets), pt.Intro)
	}
}
