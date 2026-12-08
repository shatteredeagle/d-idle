package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/delivery"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/watch"
)

// testLoadoutWire is the desk for one hero of class c knowing the named skills, with no game behind it.
func testLoadoutWire(t *testing.T, c d2.Class, level int, skills ...string) (*loadoutWire, *d2.Snapshot) {
	t.Helper()
	caps, err := loadout.DefaultCaps()
	if err != nil {
		t.Fatal(err)
	}
	pr := combat.ProfileFor(c, "")
	known := map[string]combat.SkillSpec{}
	for _, n := range skills {
		known[n] = combat.SkillSpec{Name: n, Level: 3}
	}
	snap := &d2.Snapshot{Player: &d2.Player{Class: c, Level: level}}
	w := &loadoutWire{dir: t.TempDir(), hero: func() string { return "Testy" }, caps: caps, now: time.Now,
		log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		snap:    func() *d2.Snapshot { return snap },
		example: func(*d2.Player) (*combat.Profile, map[string]combat.SkillSpec, error) { return pr, known, nil }}
	return w, snap
}

func ownFile(class string, skills ...string) []byte {
	f := &loadout.File{Schema: loadout.Schema, Class: class}
	for _, s := range skills {
		f.Slots = append(f.Slots, loadout.Slot{Skill: s})
	}
	b, _ := f.Encode()
	return b
}

func followFile(class, follow string) []byte {
	b, _ := (&loadout.File{Schema: loadout.Schema, Class: class, Follow: follow}).Encode()
	return b
}

func rowSkills(v watch.LoadoutView) []string {
	var out []string
	for _, r := range v.Slots {
		out = append(out, r.Skill)
	}
	return out
}

// Two classes through the desk: the example at first, an own list, a stale write, the plain unsupported refusal, Auto,
// undo, and the Fighter's file source after each write.
func TestLoadoutDeskTwoClasses(t *testing.T) {
	for _, tc := range []struct {
		class        d2.Class
		key          string
		skills       []string
		own          []string
		unsupported  string
		wantLanes    map[string]string // skill -> lane in the own view
		passive      string
		autoSkillOne string
	}{
		{d2.Paladin, "paladin", []string{"Zeal", "Might", "Sacrifice", "Holy Fire", "Prayer", "Vengeance"}, []string{"Holy Fire", "Zeal", "Sacrifice"}, "Vengeance",
			map[string]string{"Zeal": "cast", "Holy Fire": "aura"}, "", "Zeal"},
		{d2.Sorceress, "sorceress", []string{"Ice Bolt", "Frozen Armor", "Warmth", "Fire Bolt", "Lightning"}, []string{"Fire Bolt", "Frozen Armor", "Ice Bolt"}, "Lightning",
			map[string]string{"Fire Bolt": "cast", "Frozen Armor": "cast"}, "Warmth", "Ice Bolt"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			w, _ := testLoadoutWire(t, tc.class, 12, tc.skills...)
			w.plan = func() (delivery.Rotation, error) {
				return delivery.Rotation{Slots: []delivery.Slot{{Skill: tc.autoSkillOne, Role: delivery.RoleAttack}}}, nil
			}
			v, err := w.View()
			if err != nil {
				t.Fatal(err)
			}
			if v.Schema != watch.LoadoutSchema || v.Follow != loadout.FollowExample || v.Origin != "example" || !v.Editable || v.Saved || v.Rev != "" || len(v.Slots) == 0 {
				t.Fatalf("first view: %+v", v)
			}
			if f, err := w.fileFor(tc.key); err != nil || f.Follow != loadout.FollowExample {
				t.Fatalf("no file: the Fighter follows the example, got %+v %v", f, err)
			}
			tray := map[string]string{}
			for _, s := range v.Tray {
				tray[s.Skill] = s.State
			}
			if tray[combat.BasicAttack()] != "usable" || (tc.passive != "" && tray[tc.passive] != "passive") {
				t.Errorf("tray: %v", tray)
			}
			if len(v.Presets) < 2 || v.Presets[0].Follow != "example" || v.Presets[1].Follow != "auto" {
				t.Errorf("presets: %+v", v.Presets)
			}

			v, err = w.Put("", ownFile(tc.key, tc.own...))
			if err != nil {
				t.Fatal(err)
			}
			if v.Origin != "own" || v.Rev == "" || !v.Saved || strings.Join(rowSkills(v), ",") != strings.Join(tc.own, ",") {
				t.Fatalf("own view: %+v", v)
			}
			for _, r := range v.Slots {
				if want := tc.wantLanes[r.Skill]; want != "" && r.Lane != want {
					t.Errorf("%s: lane %q, want %q", r.Skill, r.Lane, want)
				}
				if r.State != "usable" || r.When == "" || len(r.Sealed) != 0 {
					t.Errorf("own row %+v: usable, a default when, no sealed words", r)
				}
			}
			if f, _ := w.fileFor(tc.key); f == nil || len(f.Slots) != len(tc.own) {
				t.Errorf("the Fighter did not pick the saved file up: %+v", f)
			}
			if _, err := w.Put("", ownFile(tc.key, tc.own[0])); !errors.As(err, new(watch.LoadoutConflict)) {
				t.Errorf("stale write: %v", err)
			}
			_, err = w.Put(v.Rev, ownFile(tc.key, tc.own[0], tc.unsupported))
			var le *loadout.Error
			if !errors.As(err, &le) || len(le.Problems) != 1 || (le.Problems[0].Code != loadout.CodeSkillUnsupported && !combat.Blocked(tc.unsupported)) || le.Problems[0].Text != tc.unsupported+": not supported yet" || le.Problems[0].Slot != 1 {
				t.Fatalf("unsupported: %v", err)
			}

			auto, err := w.Put(v.Rev, followFile(tc.key, loadout.FollowAuto))
			if err != nil {
				t.Fatal(err)
			}
			if auto.Origin != "auto" || len(auto.Slots) != 1 || auto.Slots[0].Skill != tc.autoSkillOne {
				t.Errorf("auto: %+v", auto)
			}
			if b, _ := json.Marshal(auto); strings.Contains(string(b), "demot") || strings.Contains(string(b), "breaker") {
				t.Errorf("the page shows no demotion note (card breakerdrop): %s", b)
			}
			if !auto.CanUndo {
				t.Error("after two saves undo is possible")
			}
			back, err := w.Undo(auto.Rev)
			if err != nil || back.Origin != "own" || back.Rev != v.Rev {
				t.Fatalf("undo: %+v %v", back, err)
			}
			if f, _ := w.fileFor(tc.key); f == nil || f.Follow != loadout.FollowOwn {
				t.Errorf("undo did not reach the Fighter: %+v", f)
			}
			b, _ := json.Marshal(back)
			for _, hint := range []string{"viab", "weak", "better", "unplayed", "recommend", "damage"} {
				if strings.Contains(strings.ToLower(string(b)), hint) {
					t.Errorf("the view carries a hint %q: %s", hint, b)
				}
			}
		})
	}
}

// The example's conditions are sealed words with a meaning; a skill the hero lacks shows as not learned.
func TestLoadoutDeskExampleSealedAndNotLearned(t *testing.T) {
	w, _ := testLoadoutWire(t, d2.Paladin, 30, "Zeal", "Might")
	v, err := w.View()
	if err != nil {
		t.Fatal(err)
	}
	sealed, notLearned, aura := false, false, false
	for _, r := range v.Slots {
		if len(r.Sealed) > 0 {
			sealed = true
			for _, wd := range r.Sealed {
				if v.Sealed[wd] == "" {
					t.Errorf("sealed word %q has no meaning", wd)
				}
			}
		}
		notLearned = notLearned || r.State == "not-learned"
		aura = aura || r.Lane == loadout.LaneAura
	}
	if !sealed || !notLearned || !aura {
		t.Errorf("example rows: sealed %v not-learned %v aura %v: %+v", sealed, notLearned, aura, v.Slots)
	}
}

// Card blockedtier, two classes: a blocked skill is refused with the plain text only, and the tray shows it greyed
// as unsupported (the page's "not supported yet").
func TestLoadoutDeskBlocked(t *testing.T) {
	for _, tc := range []struct {
		class      d2.Class
		key, skill string
		ok         string
	}{{d2.Paladin, "paladin", "Charge", "Zeal"}, {d2.Sorceress, "sorceress", "Chain Lightning", "Ice Bolt"}} {
		w, _ := testLoadoutWire(t, tc.class, 30, tc.ok, tc.skill)
		v, err := w.View()
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range v.Tray {
			if s.Skill == tc.skill && s.State != "unsupported" {
				t.Errorf("%s: tray %+v", tc.key, s)
			}
		}
		_, err = w.Put(v.Rev, ownFile(tc.key, tc.ok, tc.skill, combat.BasicAttack()))
		var le *loadout.Error
		if !errors.As(err, &le) || len(le.Problems) != 1 || le.Problems[0].Code != loadout.CodeSkillBlocked || le.Problems[0].Text != tc.skill+": not supported yet" {
			t.Errorf("%s: %v", tc.key, err)
		}
	}
}

// A side-loop class shows its example read-only with the plain line and refuses an own list.
func TestLoadoutDeskCeilingClass(t *testing.T) {
	w, _ := testLoadoutWire(t, d2.Necromancer, 12, "Teeth", "Raise Skeleton")
	v, err := w.View()
	if err != nil {
		t.Fatal(err)
	}
	if v.Editable || v.Ceiling == "" {
		t.Errorf("necromancer: editable %v ceiling %q", v.Editable, v.Ceiling)
	}
	if _, err := w.Put("", ownFile("necromancer", "Teeth")); !errors.Is(err, watch.ErrLoadoutCeiling) {
		t.Errorf("own list on a ceiling class: %v", err)
	}
	if _, err := w.Put("", followFile("necromancer", loadout.FollowExample)); err != nil {
		t.Errorf("follow example: %v", err)
	}
}

// No game yet, a broken file and nothing to undo: typed answers, and the Fighter plays its example on a broken file.
func TestLoadoutDeskEdges(t *testing.T) {
	w, snap := testLoadoutWire(t, d2.Sorceress, 10, "Ice Bolt")
	if _, err := w.Undo(""); !errors.Is(err, watch.ErrLoadoutNoUndo) {
		t.Errorf("undo with no file: %v", err)
	}
	st, _ := w.store()
	if err := os.WriteFile(st.Path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := w.View()
	if err != nil || v.Problem == "" || v.Origin != "example" || !v.Saved {
		t.Errorf("broken file: %+v %v", v, err)
	}
	if _, err := w.fileFor("sorceress"); err == nil {
		t.Error("a broken file is an error for the Fighter (it plays the profile)")
	}
	if _, err := w.Put(v.Rev, followFile("sorceress", loadout.FollowExample)); err != nil {
		t.Errorf("a broken file can be replaced: %v", err)
	}
	if f, err := w.fileFor("sorceress"); err != nil || f.Follow != loadout.FollowExample {
		t.Errorf("after the repair: %+v %v", f, err)
	}
	snap.Player = nil
	if _, err := w.View(); !errors.Is(err, watch.ErrLoadoutNotReady) {
		t.Errorf("no player: %v", err)
	}
}

// wireLoadout gives the Fighter its provider; without a fighter or a state dir nothing is wired.
func TestWireLoadout(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if wireLoadout("", func() string { return "x" }, &combat.Fighter{}, &runnerRef{}, nil, log) != nil || wireLoadout(t.TempDir(), nil, nil, &runnerRef{}, nil, log) != nil {
		t.Error("nothing to wire must give nil")
	}
	var nilWire *loadoutWire
	if nilWire.api() != nil {
		t.Error("nil wire: nil API")
	}
	f := &combat.Fighter{}
	w := wireLoadout(t.TempDir(), func() string { return "x" }, f, &runnerRef{}, nil, log)
	if w == nil || f.Loadout == nil || w.api() == nil || w.plan != nil {
		t.Errorf("wired: %+v", w)
	}
}
