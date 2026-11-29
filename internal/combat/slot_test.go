package combat

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/loadout"
)

func testCaps(t *testing.T) *loadout.Caps {
	t.Helper()
	c, err := loadout.DefaultCaps()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func fileOf(f *loadout.File) func(string) (*loadout.File, error) {
	return func(string) (*loadout.File, error) { return f, nil }
}

// Golden equality of the seam (card loadoutexec): for every shipped profile (Paladin, Sorceress and every other class
// in profiles.json), every level 1 to 99 and every knowledge case, the Fighter's rotation through a wired loadout
// that follows the example (no file, the explicit file, or the profile's own preset id) is the profile adapter's.
func TestLoadoutSeamFollowExampleIdentical(t *testing.T) {
	caps := testCaps(t)
	for i := range Profiles() {
		pr := &Profiles()[i]
		files := []*loadout.File{nil, loadout.Example(pr.Class), {Schema: loadout.Schema, Class: pr.Class, Follow: "preset:" + pr.ProfileID()}}
		for _, file := range files {
			f, bare := newHarness(t).f, newHarness(t).f
			f.Loadout = NewLoadout(fileOf(file), caps, nil)
			for _, known := range knownSets(pr) {
				for clvl := 1; clvl <= 99; clvl++ {
					p := &d2.Player{Level: clvl}
					got, want := f.rotationFor(p, pr, known), bare.rotationFor(p, pr, known)
					if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(want, pr.Rotation(clvl, known)) {
						t.Fatalf("%s clvl %d: seam %+v, profile %+v", pr.ProfileID(), clvl, got, want)
					}
					if f.ld.experimental.Load() {
						t.Fatalf("%s: following the example must not arm the breaker", pr.ProfileID())
					}
				}
			}
		}
	}
}

// Behaviour equality on the simulator (Sorceress nova fight): a wired loadout that follows the example presses the
// same keys, moves as often and ends at the same clock as no loadout at all.
func TestLoadoutSeamSameFightOnTheSimulator(t *testing.T) {
	run := func(wire bool) simRun {
		h := novaHarness(t)
		if wire {
			h.f.Loadout = NewLoadout(fileOf(nil), testCaps(t), nil)
		}
		for i := 0; i < 3; i++ {
			h.s.addMon(uint32(10+i), clsFallen, 101+float64(i), 101, 60, 1, 0)
		}
		h.f.Clear(context.Background(), ClearOpts{Timeout: 8 * time.Second})
		return simRun{append([]string(nil), h.s.castKeys...), len(h.s.moves), h.s.casts, h.f.now()}
	}
	off, on := run(false), run(true)
	if strings.Join(off.keys, ",") != strings.Join(on.keys, ",") || off.moves != on.moves || off.cast != on.cast || !off.end.Equal(on.end) || off.cast == 0 {
		t.Fatalf("no loadout %+v\nexample    %+v", off, on)
	}
}

// The seam is the one writer: an own list reorders the Paladin's attacks (Attack above Zeal), and a Necromancer's
// (Attack above Teeth), where the profile puts the skill first.
func TestLoadoutSeamOwnListOrdersAttacks(t *testing.T) {
	caps := testCaps(t)
	h, g := newHandGame(t)
	h.f.e.In = &d2dClick{handGame: g}
	h.f.SetListRows(nil)
	h.f.SetHotkeys(nil)
	g.p.Level = 12
	g.p.LeftSkill, g.p.RightSkill = 0, 98
	g.p.Skills = []d2.Skill{{ID: 0, Level: 1}, {ID: 98, Level: 8}, {ID: 107, Level: 1}, {ID: 106, Level: 1}}
	if a := h.f.attackSkills(g.p); len(a) == 0 || a[0].Name != "Zeal" {
		t.Fatalf("profile: %v", a)
	}
	ownPal := &loadout.File{Schema: loadout.Schema, Class: "paladin", Slots: []loadout.Slot{{Skill: "Attack"}, {Skill: "Zeal"}}}
	h.f.Loadout = NewLoadout(fileOf(ownPal), caps, nil)
	if a := h.f.attackSkills(g.p); len(a) < 2 || a[0].Name != "Attack" || a[1].Name != "Zeal" {
		t.Fatalf("own Paladin list: %v", a)
	}
	if !h.f.ld.experimental.Load() {
		t.Error("an own list arms the breaker")
	}

	const idTeeth = 67
	hn, w := newNecro(t)
	cat := necroCat()
	cat.Skills[0] = &data.Skill{ID: 0, Key: "Attack", Name: "Attack", Range: "h2h", LeftSkill: true}
	cat.Skills[idTeeth] = &data.Skill{ID: idTeeth, Key: "Teeth", Name: "Teeth", Class: "nec", Range: "rng", Mana: 3, ManaShift: 8, MinMana: 3}
	hn.f.SetCatalog(cat)
	hn.f.SetHotkeys(nil)
	hn.f.e.In = &idCast{nworld: w}
	p := w.snap.Player
	p.Level, p.RightSkill = 12, 0
	p.Skills = []d2.Skill{{ID: 0, Level: 1}, {ID: idTeeth, Level: 4}}
	if a := hn.f.attackSkills(p); len(a) == 0 || a[0].Name != "Teeth" {
		t.Fatalf("necro profile: %v", a)
	}
	ownNec := &loadout.File{Schema: loadout.Schema, Class: "necromancer", Slots: []loadout.Slot{{Skill: "Attack"}, {Skill: "Teeth"}}}
	hn.f.Loadout = NewLoadout(fileOf(ownNec), caps, nil)
	if a := hn.f.attackSkills(p); len(a) < 2 || a[0].Name != "Attack" {
		t.Fatalf("own Necromancer list: %v", a)
	}
}

// A broken source or a file of another class plays the profile (one logged error), never another class.
func TestLoadoutSeamErrorPlaysTheProfile(t *testing.T) {
	caps := testCaps(t)
	pr := ProfileFor(d2.Paladin, "")
	all := func(string) bool { return true }
	p := &d2.Player{Level: 30}
	for _, src := range []func(string) (*loadout.File, error){
		func(string) (*loadout.File, error) { return nil, errors.New("disk on fire") },
		fileOf(&loadout.File{Schema: loadout.Schema, Class: "sorceress", Slots: []loadout.Slot{{Skill: "Ice Bolt"}}}),
	} {
		f := newHarness(t).f
		f.Loadout = NewLoadout(src, caps, nil)
		if got := f.rotationFor(p, pr, all); !reflect.DeepEqual(got, pr.Rotation(30, all)) || f.ld.experimental.Load() {
			t.Errorf("error path: %+v", got)
		}
	}
}

// Breaker hook (design Q6, card loadoutwire): an own or Auto loadout demotes (mode 2) whatever the knob says; a hero on
// its example keeps the knob (default 0: nothing recorded).
func TestLoadoutBreakerOnlyForOwnAndAuto(t *testing.T) {
	for _, tc := range []struct {
		knob         int
		experimental bool
		want         int
	}{{0, false, expectOff}, {0, true, expectDemote}, {1, false, expectLog}, {1, true, expectDemote}, {2, false, expectDemote}, {2, true, expectDemote}} {
		h := newHarness(t, expectMode(tc.knob))
		h.f.ld.experimental.Store(tc.experimental)
		if got := h.f.expectMode(); got != tc.want {
			t.Errorf("knob %d experimental %v: mode %d, want %d", tc.knob, tc.experimental, got, tc.want)
		}
	}
}

// The loadout page reads the breaker's demotions: only while mode 2 acts, only until the back-off ends.
func TestDemotedSkillsForTheLoadoutPage(t *testing.T) {
	f := newHarness(t).f
	now := f.now()
	for range expectStrikes {
		f.expectSettle(expectKey{"Zeal", expectReasonMana}, false, false, now)
	}
	if got := f.DemotedSkills(); got != nil {
		t.Errorf("example hero, knob 0: %v, want none", got)
	}
	f.ld.experimental.Store(true)
	if got := f.DemotedSkills(); len(got) != 1 || got[0] != "Zeal" {
		t.Errorf("own list: %v, want [Zeal]", got)
	}
	f.ld.mu.Lock()
	f.ld.demoted["Zeal"] = now.Add(-time.Second)
	f.ld.mu.Unlock()
	if got := f.DemotedSkills(); len(got) != 0 {
		t.Errorf("after the back-off: %v", got)
	}
}

// Side-loop classes show their example read-only; the slot-list classes do not (design section 2), read from the data.
func TestProfileSideLoops(t *testing.T) {
	byClass := map[string]bool{}
	for i := range Profiles() {
		if pr := &Profiles()[i]; pr.SideLoops() {
			byClass[pr.Class] = true
		}
	}
	for _, c := range []string{"necromancer", "druid", "assassin"} {
		if !byClass[c] {
			t.Errorf("%s: no profile with a side loop", c)
		}
	}
	for _, c := range []string{"paladin", "sorceress", "barbarian"} {
		if byClass[c] {
			t.Errorf("%s: a profile with a side loop", c)
		}
	}
}
