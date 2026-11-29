package combat

import (
	"bytes"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/delivery"
	"d2lod-bot/internal/loadout"
)

// The Fighter's rotation narrows by the words of an own list (card wordsexec), for a Paladin in melee and a Sorceress
// at range: the conditional slot is first while its word holds, skipped otherwise (the plain slot is the fallback),
// skipped again once the fight part goes stale; each switch logs one rate-limited decision line.
func TestRotationForWords(t *testing.T) {
	all := func(string) bool { return true }
	for _, tc := range []struct {
		class       d2.Class
		name, word  string
		cond, plain string
		tg          Target
	}{
		{d2.Paladin, "paladin", "tough", "Zeal", "Sacrifice", Target{Dist: 3, Champion: true, Elite: true}},
		{d2.Sorceress, "sorceress", "far", "Ice Bolt", "Fire Bolt", Target{Dist: 30}},
	} {
		h := newHarness(t)
		var buf bytes.Buffer
		h.f.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
		own := &loadout.File{Schema: loadout.Schema, Class: tc.name, Slots: []loadout.Slot{
			{Skill: tc.cond, When: []loadout.Word{{Word: tc.word}}}, {Skill: tc.plain}}}
		h.f.Loadout = NewLoadout(fileOf(own), testCaps(t), nil)
		pr := ProfileFor(tc.class, "")
		p := &d2.Player{Level: 30, Life: 90, MaxLife: 100, Mana: 50, MaxMana: 100}
		attacks := func() []string { return h.f.rotationFor(p, pr, all).Names(delivery.RoleAttack) }

		if got := attacks(); !slices.Equal(got, []string{tc.plain}) {
			t.Errorf("%s out of a fight: %v", tc.name, got)
		}
		h.s.t = h.s.t.Add(100 * time.Millisecond)
		h.f.seeWords(&tc.tg, 0, []Target{tc.tg})
		if got := attacks(); !slices.Equal(got, []string{tc.cond, tc.plain}) {
			t.Errorf("%s word holds: %v", tc.name, got)
		}
		plainTg := Target{Dist: 4}
		h.f.seeWords(&plainTg, 0, []Target{plainTg})
		if got := attacks(); !slices.Equal(got, []string{tc.plain}) {
			t.Errorf("%s word does not hold: %v", tc.name, got)
		}
		h.s.t = h.s.t.Add(wordLogEvery)
		h.f.seeWords(&tc.tg, 0, []Target{tc.tg})
		if got := attacks(); !slices.Equal(got, []string{tc.cond, tc.plain}) {
			t.Errorf("%s word holds again: %v", tc.name, got)
		}
		h.s.t = h.s.t.Add(wordSeenTTL + time.Millisecond)
		if got := attacks(); !slices.Equal(got, []string{tc.plain}) {
			t.Errorf("%s stale fight: %v", tc.name, got)
		}
		// four switches: the first read and the one after the pause log, the two inside the window do not
		lines := strings.Count(buf.String(), `msg="combat loadout" slot=1 word=`+tc.word)
		if lines != 2 {
			t.Errorf("%s: want 2 rate-limited decision lines, got %d:\n%s", tc.name, lines, buf.String())
		}
	}
}

// A hero on its example has no word anywhere: the fight state never changes its rotation (the parity tests in
// slot_test.go and preset_test.go stay unchanged; this pins that a fresh fight state does not matter).
func TestExampleIgnoresWordState(t *testing.T) {
	all := func(string) bool { return true }
	for _, c := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := newHarness(t)
		h.f.Loadout = NewLoadout(fileOf(nil), testCaps(t), nil)
		pr := ProfileFor(c, "")
		p := &d2.Player{Level: 30, Life: 10, MaxLife: 100, Mana: 90, MaxMana: 100}
		before := h.f.rotationFor(p, pr, all)
		tg := Target{Dist: 40, Boss: true}
		h.f.seeWords(&tg, 0, []Target{tg, tg, tg, tg, tg, tg})
		if after := h.f.rotationFor(p, pr, all); !slices.EqualFunc(before.Slots, after.Slots, func(a, b delivery.Slot) bool {
			return a.Skill == b.Skill && a.Role == b.Role && a.Group == b.Group && a.When == b.When && len(b.Conds) == 0
		}) {
			t.Errorf("%v: %+v vs %+v", c, before, after)
		}
	}
}
