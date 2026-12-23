package leveler

import (
	"d2lod-bot/internal/gear"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// wantsLauncher reads the build's "ammo" path, so the answer follows the table, not the class (amazoncast probe
// 2026-12-23: the Amazon never wielded a bow, the bow skills were filtered out and she cast plain Attack).
func TestWantsLauncherFollowsTheBuildData(t *testing.T) {
	for _, tc := range []struct {
		class d2.Class
		build string
		want  bool
	}{
		{d2.Amazon, "sololeveling_amazon_start", true},
		{d2.Amazon, "sololeveling_amazon_witchyzon", true},
		{d2.Amazon, "amazon_bow_normal30", true},
		{d2.Amazon, "sololeveling_amazon_javazon", false}, // thrown javelins, no launcher
		{d2.Amazon, "sololeveling_amazon_leveling", false},
		{d2.Amazon, "amazon_javelin_normal30", false},
		{d2.Sorceress, "sololeveling_sorceress_start", false},
		{d2.Paladin, "sololeveling_paladin_start", false},
	} {
		l := &Leveler{e: &env.Env{}, o: Options{Build: tc.build}, builds: map[string]*Build{}}
		if got := l.wantsLauncher(&d2.Player{Class: tc.class, Level: 5}); got != tc.want {
			t.Errorf("%s %s: wantsLauncher %v, want %v", tc.class, tc.build, got, tc.want)
		}
	}
}

// A launcher has a slot, and outscores a melee weapon with more damage, only when the build wants one; without it the
// old rule holds (a Short Bow has no slot, a Sorceress keeps her staff and wand logic).
func TestLauncherSlotAndPreferenceNeedTheBuild(t *testing.T) {
	if err := gear.Available(); err != nil {
		t.Skip(err) // CI has no game tables (card gstablesskip)
	}
	db := realDB(t)
	idx := map[string]int{}
	for i, b := range db.Items {
		if _, dup := idx[b.Code]; !dup {
			idx[b.Code] = i
		}
	}
	unit := func(code string) d2.Unit {
		return d2.Unit{Class: idx[code], Item: &d2.Item{Quality: d2.QualityNormal, Where: d2.ContInventory}}
	}
	ama := &d2.Player{Class: d2.Amazon, Level: 5, Strength: 100, Dexterity: 100}
	bow, scepter := unit("sbw"), unit("scp")

	if c := candidate(db, ama, bow, nil, false); len(c.Slots) != 0 {
		t.Errorf("no launcher wanted: bow slots %v, want none (old rule)", c.Slots)
	}
	cb := candidate(db, ama, bow, nil, true)
	if len(cb.Slots) != 1 || cb.Slots[0] != d2.BodyRHand || !cb.Ranged {
		t.Fatalf("launcher wanted: bow slots %v ranged %v, want the main hand", cb.Slots, cb.Ranged)
	}
	cs := candidate(db, ama, scepter, nil, true)
	if len(cs.Slots) != 1 || cs.Score >= cb.Score {
		t.Errorf("scepter score %.1f vs bow %.1f: a build that shoots must prefer the bow", cs.Score, cb.Score)
	}
	// the same two items without the wish: the Scepter wins on damage as before
	if a, b := candidate(db, ama, scepter, nil, false), candidate(db, ama, bow, nil, false); len(b.Slots) != 0 || a.Score <= 0 {
		t.Errorf("unchanged rule broken: scepter %.1f bow slots %v", a.Score, b.Slots)
	}

	sor := &d2.Player{Class: d2.Sorceress, Level: 5, Strength: 100, Dexterity: 100}
	if c := Candidate(db, sor, bow, nil); len(c.Slots) != 0 {
		t.Errorf("Sorceress bow slots %v, want none", c.Slots)
	}
	if c := Candidate(db, sor, scepter, nil); len(c.Slots) != 1 {
		t.Errorf("Sorceress scepter slots %v, want the main hand", c.Slots)
	}
}
