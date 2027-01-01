package points

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

func TestRespecPrice(t *testing.T) {
	p := RespecParams{BaseGold: 500, PerLevel: 100, PerRespecPct: 50, FirstFree: 1, MinGold: 1000, MaxGold: 5000}
	for _, c := range []struct{ clvl, respecs, want int }{
		{10, 0, 0},     // the first one is free
		{10, 1, 1500},  // 500 + 100x10, no escalation yet (first paid)
		{10, 2, 2250},  // + 50% of one paid respec
		{3, 1, 1000},   // floor
		{90, 1, 5000},  // cap
		{90, 3, 10000}, // cap, then +100%
	} {
		if got := RespecPrice(p, c.clvl, c.respecs); got != c.want {
			t.Errorf("clvl %d respecs %d: %d, want %d", c.clvl, c.respecs, got, c.want)
		}
	}
	p.MaxGold, p.FirstFree = 0, 0
	if got := RespecPrice(p, 90, 0); got != 9500 {
		t.Errorf("no cap: %d", got)
	}
}

// allocFake is a two-class hero with build tables as plain skill-name lists.
type allocFake struct {
	p        d2.Player
	logs     []string
	busy     bool
	builds   map[string][]string
	late     string // tier of the endgame tables when set (a test makes them experimental)
	prereq   map[string]bool
	defaults map[string]string // class -> default table; nil keeps the default plan off
}

func (f *allocFake) lateTier(def string) string {
	if f.late != "" {
		return f.late
	}
	return def
}

func (f *allocFake) desk(t *testing.T, dir string) *Desk {
	tb := tables()
	return NewDesk(Config{
		Hero: "Palli", T: tb, Dir: dir, Now: func() time.Time { return time.Unix(1000, 0) },
		Player: func() *d2.Player { q := f.p; return &q },
		Fresh:  func(context.Context) (*d2.Player, error) { q := f.p; return &q, nil },
		Busy:   func() bool { return f.busy },
		Verbs:  func() Verbs { return Verbs{Stat: true, Skill: true, Via: "d2d verbs"} },
		SpendStat: func(_ context.Context, id int) error {
			f.p.StatPoints--
			return nil
		},
		SpendSkill: func(_ context.Context, idx int) error {
			c := tb.Class(f.p.Class.String())
			for _, s := range tb.Skills {
				if i, ok := ClassSkillIndex(tb, c.Code, s.ID); ok && i == idx && s.Class == c.Code {
					f.p.SkillPoints--
					for k := range f.p.Skills {
						if f.p.Skills[k].ID == s.ID {
							f.p.Skills[k].Level++
							return nil
						}
					}
					f.p.Skills = append(f.p.Skills, d2.Skill{ID: s.ID, Level: 1})
					return nil
				}
			}
			return nil
		},
		Playable: func(n string) bool { return n != "Blessed Hammer" && n != "Fire Ball" },
		Attack:   func(n string) bool { return n != "Warmth" && n != "Might" },
		Respec:   func() RespecParams { return RespecParams{BaseGold: 500, PerLevel: 100, MinGold: 1000} },
		Builds: func() []BuildInfo {
			return []BuildInfo{
				{Name: "pal_a", Class: "paladin", Tier: BuildSupported, Label: "pal a"},
				{Name: "pal_x", Class: "paladin", Tier: BuildExperimental, Label: "pal x"},
				{Name: "sor_a", Class: "sorceress", Tier: BuildSupported, Label: "sor a"},
				{Name: "necromancer_summoner_normal30", Class: "necromancer", Tier: BuildSupported},
				{Name: "necromancer_summoner_endgame90", Class: "necromancer", Tier: f.lateTier(BuildSupported)},
				{Name: "paladin-normal30-v2", Class: "paladin", Tier: BuildSupported},
				{Name: "paladin_hammerdin_endgame90", Class: "paladin", Tier: f.lateTier(BuildSupported)},
			}
		},
		Next: func(build, active string, p *d2.Player) ([]Step, error) {
			var out []Step
			for _, n := range f.builds[build] {
				if n == "+vit" {
					out = append(out, Step{Kind: "stat", Stat: "vit", Name: n})
					continue
				}
				for _, s := range tb.Skills {
					if s.Name == n {
						have := 0
						for _, k := range p.Skills {
							if k.ID == s.ID {
								have = k.Level
							}
						}
						if have == 0 {
							out = append(out, Step{Kind: "skill", Skill: s.ID, Name: n, Prereq: f.prereq[n]})
						}
					}
				}
			}
			return out, nil
		},
		Logf: func(msg string, kv ...any) { f.logs = append(f.logs, msg) },
		DefaultPlan: func() func(string, int) (string, error) {
			if f.defaults == nil {
				return nil
			}
			return func(class string, _ int) (string, error) {
				if t, ok := f.defaults[class]; ok {
					return t, nil
				}
				return "", fmt.Errorf("no default plan for class %q", class)
			}
		}(),
	})
}

func newAllocFake(class d2.Class) *allocFake {
	return &allocFake{p: d2.Player{Class: class, Level: 2}, builds: map[string][]string{
		"pal_a": {"Might", "Sacrifice", "Blessed Hammer"},
		"pal_x": {"Blessed Hammer"},
		"sor_a": {"Fire Bolt", "Warmth", "Fire Ball"},
	}}
}

func TestSetBuildLocksAndRefusesSwitch(t *testing.T) {
	dir := t.TempDir()
	f := newAllocFake(d2.Paladin)
	d := f.desk(t, dir)
	if r := d.SetBuild("nope", false); r.OK || r.Status != 400 || r.Code != "unknown_build" || !strings.Contains(r.Reason, `"nope"`) {
		t.Errorf("unknown: %+v", r)
	}
	if r := d.SetBuild("sor_a", false); r.OK || r.Code != "other_class" {
		t.Errorf("other class: %+v", r)
	}
	if r := d.SetBuild("pal_x", false); r.OK || !r.NeedsConfirm || d.store.Get().Locked {
		t.Errorf("experimental without confirm: %+v", r)
	}
	if r := d.SetBuild("pal_a", false); !r.OK || r.Already {
		t.Errorf("lock: %+v", r)
	}
	if r := d.SetBuild("pal_a", false); !r.OK || !r.Already {
		t.Errorf("idempotent: %+v", r)
	}
	r := d.SetBuild("pal_x", true)
	if r.OK || r.Status != 409 || r.Code != "locked" || strings.Contains(r.Reason, "pal_a") || !strings.Contains(r.Reason, "respec") {
		t.Errorf("switch while locked: %+v", r)
	}
	// the lock survives a restart (new desk, same state dir)
	if s := f.desk(t, dir).store.Get(); !s.Locked || s.Build != "pal_a" || s.LockedAtLevel != 2 {
		t.Errorf("stored %+v", s)
	}
	// a paid respec (a later card) clears the lock, counts, and the pick is free again
	if err := d.store.ClearBuild(time.Unix(2000, 0)); err != nil {
		t.Fatal(err)
	}
	if s := d.store.Get(); s.Locked || s.Build != "" || s.Respecs != 1 {
		t.Errorf("after respec %+v", s)
	}
	if r := d.SetBuild("pal_x", true); !r.OK || r.Tier != BuildExperimental {
		t.Errorf("experimental with confirm: %+v", r)
	}
}

func TestAutoAllocFollowsBuildTwoClasses(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		class d2.Class
		build string
		want  []string
	}{
		{d2.Paladin, "pal_a", []string{"Might", "Sacrifice"}},
		{d2.Sorceress, "sor_a", []string{"Fire Bolt", "Warmth"}},
	} {
		f := newAllocFake(c.class)
		d := f.desk(t, t.TempDir())
		f.p.Level, f.p.SkillPoints = 5, 1
		if got := d.AutoAllocOnce(ctx); got != "" {
			t.Fatalf("%s: spent without a lock: %q", c.build, got)
		}
		if r := d.SetBuild(c.build, false); !r.OK {
			t.Fatal(r)
		}
		if r := d.SetAutoSpend(false, d.BuildView().State.Rev); !r.OK {
			t.Fatal(r)
		}
		if got := d.AutoAllocOnce(ctx); got != "" || f.p.SkillPoints != 1 {
			t.Fatalf("%s: paused still spent: %q", c.build, got)
		}
		if r := d.SetAutoSpend(true, d.BuildView().State.Rev); !r.OK {
			t.Fatal(r)
		}
		f.busy = true
		if got := d.AutoAllocOnce(ctx); got != "" || f.p.SkillPoints != 1 {
			t.Fatalf("%s: spent in a fight: %q", c.build, got)
		}
		f.busy = false
		for i, w := range c.want {
			if i > 0 {
				f.p.Level++
				f.p.SkillPoints++
			}
			if got := d.AutoAllocOnce(ctx); got != "skill "+w {
				t.Fatalf("%s level %d: got %q, want skill %s", c.build, f.p.Level, got, w)
			}
		}
		// a second run in the same state spends nothing (no points left): idempotent
		if got := d.AutoAllocOnce(ctx); got != "" {
			t.Errorf("%s: spent with no points: %q", c.build, got)
		}
		last := f.logs[len(f.logs)-1]
		if !strings.HasPrefix(last, "auto-alloc: clvl 6 -> skill "+c.want[1]) || !strings.HasSuffix(last, "(build "+c.build+")") {
			t.Errorf("%s: trace line %q", c.build, last)
		}
	}
}

// The unattended allocator buys the row of the owner-locked build even when the hero cannot use the attack yet (the
// NeedsConfirm refusal is a guard for a human on the Skills page, not for the bot; 75856, deliberately changed from
// "held for a confirmation"). A Charge-like row is spent first, the Zeal-like row after it, in table order.
func TestAutoAllocSpendsUnsupportedAttackRowInOrder(t *testing.T) {
	for _, c := range []struct {
		class        d2.Class
		build        string
		first, later string
	}{
		{d2.Paladin, "pal_a", "Blessed Hammer", "Might"},
		{d2.Sorceress, "sor_a", "Fire Ball", "Warmth"},
	} {
		f := newAllocFake(c.class)
		f.p.Level, f.p.SkillPoints = 18, 2
		if c.class == d2.Sorceress {
			f.p.Skills = []d2.Skill{{ID: 36, Level: 1}} // Fire Bolt, the prerequisite of Fire Ball
		}
		f.builds[c.build] = []string{c.first, c.later}
		d := f.desk(t, "")
		d.SetBuild(c.build, false)
		for _, want := range []string{c.first, c.later} {
			if got := d.AutoAllocOnce(context.Background()); got != "skill "+want {
				t.Fatalf("%s: got %q, want skill %s", c.build, got, want)
			}
		}
		if v := d.BuildView(); len(v.Held) != 0 {
			t.Errorf("%s: held %+v", c.build, v.Held)
		}
		// The human path keeps its guard: the desk still asks for the confirmation.
		if v := d.CheckSkill(skillID(t, d, c.first), false); c.first == "Blessed Hammer" && !v.NeedsConfirm && v.OK {
			t.Errorf("%s: human guard gone: %+v", c.build, v)
		}
	}
}

func skillID(t *testing.T, d *Desk, name string) int {
	for _, s := range d.c.T.Skills {
		if s.Name == name {
			return s.ID
		}
	}
	t.Fatalf("no skill %q", name)
	return 0
}

// A row the game's rule refuses (here a missing prerequisite) holds the later skill rows of the call; stat steps still
// go; the later rows follow once the prerequisite is met. Two classes.
func TestAutoAllocRuleHoldHoldsLaterSkillRows(t *testing.T) {
	for _, c := range []struct {
		class        d2.Class
		build        string
		held, later  string
		prereqSkills []d2.Skill
	}{
		{d2.Sorceress, "sor_a", "Fire Ball", "Warmth", []d2.Skill{{ID: 36, Level: 1}}}, // Fire Bolt
		{d2.Paladin, "pal_a", "Blessed Hammer", "Might", nil},
	} {
		f := newAllocFake(c.class)
		f.p.Level, f.p.SkillPoints = 18, 1
		f.builds[c.build] = []string{c.held, "+vit", c.later}
		d := f.desk(t, "")
		d.SetBuild(c.build, false)
		if c.class == d2.Paladin {
			// No rule refusal exists for this row in the fake: make the held row a rule hold by level.
			f.p.Level = 1
		}
		if got := d.AutoAllocOnce(context.Background()); got != "" {
			t.Fatalf("%s: a later row took the point of a row held by rule: %q", c.build, got)
		}
		if v := d.BuildView(); len(v.Held) != 1 || v.Held[0].Skill != c.held {
			t.Errorf("%s: held %+v", c.build, v.Held)
		}
		f.p.StatPoints = 1
		if got := d.AutoAllocOnce(context.Background()); got != "stat vit" {
			t.Fatalf("%s: stat step: %q", c.build, got)
		}
		f.p.Level = 18
		f.p.Skills = append(f.p.Skills, c.prereqSkills...)
		for _, want := range []string{c.held} {
			if got := d.AutoAllocOnce(context.Background()); got != "skill "+want {
				t.Fatalf("%s: released: %q", c.build, got)
			}
		}
	}
}

func TestAutoAllocStatThenSkill(t *testing.T) {
	f := newAllocFake(d2.Sorceress)
	f.p.StatPoints, f.p.SkillPoints = 1, 1
	f.builds["sor_a"] = []string{"+vit", "Fire Bolt"}
	d := f.desk(t, "")
	d.SetBuild("sor_a", false)
	if got := d.AutoAllocOnce(context.Background()); got != "stat vit" {
		t.Fatalf("got %q", got)
	}
	if got := d.AutoAllocOnce(context.Background()); got != "skill Fire Bolt" {
		t.Fatalf("got %q", got)
	}
}

func TestLockedGate(t *testing.T) {
	f := newAllocFake(d2.Paladin)
	d := f.desk(t, "")
	if d.Locked() {
		t.Fatal("locked without a build")
	}
	d.SetBuild("pal_a", false)
	if !d.Locked() {
		t.Fatal("not locked")
	}
	d.SetAutoSpend(false, d.BuildView().State.Rev)
	if !d.Locked() {
		t.Error("a paused build must keep the leveler closed, so the points bank")
	}
}

// The per-hero Auto-spend switch (user decision 2026-11-29): a lock turns it on, a pause banks every point with a
// visible reason, a resume spends again, and the switch survives a restart. Two classes.
func TestAutoSpendToggleTwoClasses(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		class d2.Class
		build string
		first string
	}{{d2.Paladin, "pal_a", "Might"}, {d2.Sorceress, "sor_a", "Fire Bolt"}} {
		dir := t.TempDir()
		f := newAllocFake(c.class)
		d := f.desk(t, dir)
		f.p.Level, f.p.SkillPoints = 5, 1
		// one switch for a hero with or without a build: no refusal without a lock (card planroad)
		if r := d.SetAutoSpend(false, 0); !r.OK || !r.Already {
			t.Errorf("%s: toggle without a lock: %+v", c.build, r)
		}
		d.SetBuild(c.build, false)
		v := d.BuildView()
		if !v.State.AutoSpend || v.State.Rev == 0 {
			t.Fatalf("%s: a lock must turn Auto-spend on: %+v", c.build, v.State)
		}
		if r := d.SetAutoSpend(false, v.State.Rev+7); r.OK || r.Status != 409 || r.Code != "conflict" || r.Rev != v.State.Rev {
			t.Errorf("%s: stale rev: %+v", c.build, r)
		}
		r := d.SetAutoSpend(false, v.State.Rev)
		if !r.OK || r.Already || r.Rev != v.State.Rev+1 {
			t.Fatalf("%s: pause: %+v", c.build, r)
		}
		if again := d.SetAutoSpend(false, r.Rev); !again.OK || !again.Already || again.Rev != r.Rev {
			t.Errorf("%s: pause again: %+v", c.build, again)
		}
		if got := d.AutoAllocOnce(ctx); got != "" || f.p.SkillPoints != 1 {
			t.Fatalf("%s: paused spent %q", c.build, got)
		}
		// a restart keeps the pause and says why nothing is spent
		d2nd := f.desk(t, dir)
		if v := d2nd.BuildView(); v.State.AutoSpend || !v.State.Locked || v.Waiting != PausedWaiting {
			t.Errorf("%s: after restart %+v waiting %q", c.build, v.State, v.Waiting)
		}
		if got := d2nd.AutoAllocOnce(ctx); got != "" || f.p.SkillPoints != 1 {
			t.Fatalf("%s: paused after restart spent %q", c.build, got)
		}
		if r := d2nd.SetAutoSpend(true, d2nd.BuildView().State.Rev); !r.OK || r.Already {
			t.Fatalf("%s: resume: %+v", c.build, r)
		}
		if got := d2nd.AutoAllocOnce(ctx); got != "skill "+c.first {
			t.Errorf("%s: resumed got %q", c.build, got)
		}
		if v := d2nd.BuildView(); !v.State.AutoSpend || v.Waiting != "" {
			t.Errorf("%s: resumed view %+v waiting %q", c.build, v.State, v.Waiting)
		}
	}
}

// An old <hero>.points.json (locked, no autoSpendPaused, no rev) reads as Auto-spend on.
func TestAutoSpendOldFileIsOn(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Palli.points.json"), []byte(`{"autopilot":false,"build":"pal_a","locked":true,"lockedAtLevel":2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	f := newAllocFake(d2.Paladin)
	f.p.Level, f.p.SkillPoints = 5, 1
	d := f.desk(t, dir)
	if v := d.BuildView(); !v.State.AutoSpend || v.State.Rev != 0 {
		t.Fatalf("%+v", v.State)
	}
	if got := d.AutoAllocOnce(context.Background()); got != "skill Might" {
		t.Errorf("got %q", got)
	}
}

// The Points page must say what the allocator did and why it waits (user report 2026-11-23: a necromancer showed
// nothing for minutes while points were pending behind a fight).
func TestBuildViewSaysUnspentSpentAndWaiting(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		build string
	}{{d2.Sorceress, "sor_a"}, {d2.Paladin, "pal_a"}} {
		f := newAllocFake(c.class)
		f.p.Level, f.p.SkillPoints, f.p.StatPoints = 4, 1, 1
		d := f.desk(t, "")
		d.SetBuild(c.build, false)
		f.busy = true
		d.AutoAllocOnce(context.Background())
		v := d.BuildView()
		if v.Unspent.Skill != 1 || v.Unspent.Stat != 1 || v.Spent != 0 || !strings.Contains(v.Waiting, "fight") {
			t.Fatalf("%s busy view: %+v", c.build, v)
		}
		f.busy = false
		d.AutoAllocOnce(context.Background())
		v = d.BuildView()
		if v.Spent != 1 || v.Waiting != "" {
			t.Errorf("%s after a spend: spent %d waiting %q", c.build, v.Spent, v.Waiting)
		}
	}
}

// The horizon handoff: a locked 30-level table continues with the build's next SUPPORTED table (catalogue fromLevel),
// loudly, never into an experimental one.
func TestAutoAllocHandoffTwoClasses(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		class        d2.Class
		first, later string
		want         string
	}{
		{d2.Necromancer, "necromancer_summoner_normal30", "necromancer_summoner_endgame90", "handoff normal30 -> endgame90 at clvl 30"},
		{d2.Paladin, "paladin-normal30-v2", "paladin_hammerdin_endgame90", "handoff paladin-normal30-v2 -> endgame90 at clvl 30"},
	} {
		f := newAllocFake(c.class)
		f.builds[c.first] = []string{"+vit"}
		f.builds[c.later] = []string{"+vit"}
		dir := t.TempDir()
		d := f.desk(t, dir)
		f.p.Level, f.p.StatPoints = 29, 1
		if r := d.SetBuild(c.first, false); !r.OK {
			t.Fatal(r)
		}
		if got := d.AutoAllocOnce(ctx); got != "stat vit" || d.store.Get().Plan != "" {
			t.Fatalf("%s clvl 29: %q plan %q", c.first, got, d.store.Get().Plan)
		}
		if v := d.BuildView(); !strings.Contains(v.Plan, "moves on to the full plan") {
			t.Errorf("%s plan line before: %q", c.first, v.Plan)
		}
		f.p.Level, f.p.StatPoints = 31, 1
		if got := d.AutoAllocOnce(ctx); got != "stat vit" {
			t.Fatalf("%s clvl 31: %q", c.first, got)
		}
		if s := d.store.Get(); s.Plan != c.later || s.PlanAtLevel != 31 {
			t.Errorf("%s stored %+v", c.first, s)
		}
		found := false
		for _, l := range f.logs {
			found = found || strings.HasSuffix(l, strings.TrimSuffix(c.want, "30")+"31") && strings.Contains(l, "auto-alloc: handoff")
		}
		if !found {
			t.Errorf("%s: no handoff trace in %v", c.first, f.logs)
		}
		if v := d.BuildView(); !strings.Contains(v.Plan, "now following the full plan from level 30") {
			t.Errorf("%s plan line after: %q", c.first, v.Plan)
		}
		if f.p.StatPoints = 1; true {
			d.AutoAllocOnce(ctx)
		}
		n := 0
		for _, l := range f.logs {
			if strings.Contains(l, "auto-alloc: handoff") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: handoff logged %d times", c.first, n)
		}
		if s := f.desk(t, dir).store.Get(); s.Plan != c.later {
			t.Errorf("%s: handoff lost over a restart: %+v", c.first, s)
		}
	}
}

func TestAutoAllocNoHandoffIntoExperimental(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		first string
	}{{d2.Necromancer, "necromancer_summoner_normal30"}, {d2.Paladin, "paladin-normal30-v2"}} {
		f := newAllocFake(c.class)
		f.late = BuildExperimental
		f.builds[c.first] = []string{"+vit"}
		d := f.desk(t, "")
		f.p.Level, f.p.StatPoints = 35, 1
		d.SetBuild(c.first, false)
		d.AutoAllocOnce(context.Background())
		if d.store.Get().Plan != "" {
			t.Errorf("%s: handed off into an experimental table", c.first)
		}
		if v := d.BuildView(); !strings.Contains(v.Plan, "not supported yet") {
			t.Errorf("%s plan line: %q", c.first, v.Plan)
		}
	}
}

// A table with no step left for unspent points hands off early to the nearest later supported table.
func TestAutoAllocHandoffWhenTableExhausted(t *testing.T) {
	f := newAllocFake(d2.Necromancer)
	f.builds["necromancer_summoner_endgame90"] = []string{"+vit"}
	d := f.desk(t, "")
	f.p.Level, f.p.StatPoints = 27, 1
	d.SetBuild("necromancer_summoner_normal30", false)
	if got := d.AutoAllocOnce(context.Background()); got != "stat vit" || d.store.Get().Plan != "necromancer_summoner_endgame90" {
		t.Fatalf("got %q plan %q", got, d.store.Get().Plan)
	}
}

func TestDefaultPlanTwoClasses(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		class d2.Class
		table string
		want  string
	}{
		{d2.Paladin, "pal_a", "Might"},
		{d2.Sorceress, "sor_a", "Fire Bolt"},
	} {
		f := newAllocFake(c.class)
		f.defaults = map[string]string{"Paladin": "pal_a", "Sorceress": "sor_a"}
		d := f.desk(t, t.TempDir())
		f.p.Level, f.p.SkillPoints = 3, 1
		if got := d.AutoAllocOnce(ctx); got != "skill "+c.want {
			t.Fatalf("%s: no plan -> %q, want the default plan's first skill", c.table, got)
		}
		s := d.store.Get()
		if !s.Locked || s.Build != c.table || s.Source != "default" || !s.AutoOn() {
			t.Errorf("%s: stored %+v", c.table, s)
		}
		st := d.BuildView().State
		if st.Source != "default" || !st.Locked {
			t.Errorf("%s: view %+v", c.table, st)
		}
		n := 0
		for _, l := range f.logs {
			if strings.HasPrefix(l, "plan: no plan chosen, using the class default") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: %d default lines in %q", c.table, n, f.logs)
		}
		// the road says so and the page's gold line is the free-choice one
		v := d.BuildView()
		if rd, ok := d.Road(&v); !ok || !rd.Default || !strings.Contains(rd.Gold.Text, "Using the default plan: change anytime") {
			t.Errorf("%s: road %+v", c.table, rd.Gold)
		}
		// a later player choice replaces it without a respec; it is then the player's lock
		other := map[string]string{"pal_a": "pal_x", "sor_a": "sor_a"}[c.table]
		if r := d.SetBuild(other, true); !r.OK {
			t.Fatalf("%s: replace default: %+v", c.table, r)
		}
		if s := d.store.Get(); s.Build != other || s.Source != "" || !s.Locked {
			t.Errorf("%s: after the player's choice %+v", c.table, s)
		}
		if r := d.SetBuild("pal_a", true); c.class == d2.Paladin && (r.OK || r.Code != "locked") {
			t.Errorf("a player's lock must still refuse a switch: %+v", r)
		}
		if got := d.AutoAllocOnce(ctx); strings.Contains(strings.Join(f.logs[n:], ";"), "using the class default") {
			t.Errorf("default re-adopted: %q", got)
		}
	}
}

func TestDefaultPlanLeavesChosenAndUnknown(t *testing.T) {
	ctx := context.Background()
	f := newAllocFake(d2.Paladin)
	f.defaults = map[string]string{"Paladin": "pal_a"}
	d := f.desk(t, t.TempDir())
	f.p.Level, f.p.SkillPoints = 3, 1
	if r := d.SetBuild("pal_x", true); !r.OK {
		t.Fatal(r)
	}
	d.AutoAllocOnce(ctx)
	if s := d.store.Get(); s.Build != "pal_x" || s.Source != "" {
		t.Errorf("a chosen plan was touched: %+v", s)
	}
	// a hero whose player paused or set the switch, or respecced, has had a say: never given a default
	for name, prep := range map[string]func(*Desk){
		"respecced": func(d *Desk) { _ = d.store.ClearBuild(time.Unix(2000, 0)) },
		"switch":    func(d *Desk) { _, _ = d.store.SetAutopilot(true, time.Unix(2000, 0)) },
	} {
		g := newAllocFake(d2.Paladin)
		g.defaults = f.defaults
		d := g.desk(t, t.TempDir())
		prep(d)
		g.p.Level, g.p.SkillPoints = 3, 1
		d.AutoAllocOnce(ctx)
		if s := d.store.Get(); s.Locked {
			t.Errorf("%s: default set anyway %+v", name, s)
		}
	}
	// unknown class: error naming it, nothing locked, one log line however often the allocator asks
	u := newAllocFake(d2.Druid)
	u.defaults = map[string]string{"Paladin": "pal_a"}
	du := u.desk(t, t.TempDir())
	u.p.Level, u.p.SkillPoints = 3, 1
	for range 3 {
		du.AutoAllocOnce(ctx)
	}
	if s := du.store.Get(); s.Locked || s.Build != "" {
		t.Errorf("unknown class locked %+v", s)
	}
	n := 0
	for _, l := range u.logs {
		if strings.Contains(l, "no class default") && strings.Contains(l, "Druid") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("want one line naming the class, got %q", u.logs)
	}
}

// TASK-76290: the leveler's gate closes on OwnsPoints, which is true before the allocator's first tick for a hero that
// the next tick will give a default plan. Before the fix the gate read Locked only, the leveler spent the banked points
// from its own plan and the allocator spent the same table rows again (Axe Mastery 6 for a table of 3, Frenzy 0).
func TestOwnsPointsBeforeFirstTickTwoClasses(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		f := newAllocFake(class)
		f.defaults = map[string]string{"Barbarian": "bar_a", "Sorceress": "sor_a"}
		d := f.desk(t, t.TempDir())
		f.p.Level, f.p.SkillPoints = 30, 7
		if d.Locked() {
			t.Fatalf("%v: locked before any tick", class)
		}
		if !d.OwnsPoints() {
			t.Errorf("%v: the leveler gate would be open before the default plan is adopted", class)
		}
		d.AutoAllocOnce(context.Background())
		if !d.Locked() || !d.OwnsPoints() {
			t.Errorf("%v: after the tick locked=%v owns=%v", class, d.Locked(), d.OwnsPoints())
		}
	}
	// no claim when the allocator will not adopt: no default for the class, or the hero already had a say
	u := newAllocFake(d2.Druid)
	u.defaults = map[string]string{"Barbarian": "bar_a"}
	if u.desk(t, t.TempDir()).OwnsPoints() {
		t.Error("a class with no default is claimed")
	}
	g := newAllocFake(d2.Barbarian)
	g.defaults = map[string]string{"Barbarian": "bar_a"}
	dg := g.desk(t, t.TempDir())
	_, _ = dg.store.SetAutopilot(true, time.Unix(2000, 0))
	if dg.OwnsPoints() {
		t.Error("a hero with its own Auto-spend switch is claimed")
	}
	h := newAllocFake(d2.Barbarian)
	if h.desk(t, t.TempDir()).OwnsPoints() {
		t.Error("default plan off: claimed")
	}
}
