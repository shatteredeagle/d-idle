package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// Card kolbotskills: a recast row lengthens the cooldown of an attack skill that skills.txt gives none (Kolbot's
// LightningFuryDelay 10 s and PoisonNovaDelay 2 s). Two classes, two builds; a profile without a row keeps its
// skills ready at once.
func TestRecastRowsHoldTheSkillBack(t *testing.T) {
	for _, tc := range []struct {
		class d2.Class
		build Build
		skill string
		want  time.Duration
	}{
		{d2.Amazon, "lightningfury", "Lightning Fury", 10 * time.Second},
		{d2.Necromancer, "poisonmage", "Poison Nova", 2 * time.Second},
	} {
		pr, err := LookupProfile(tc.class, tc.build)
		if err != nil {
			t.Fatalf("%s/%s: %v", tc.class, tc.build, err)
		}
		if got := pr.recastDelay(tc.skill); got != tc.want {
			t.Errorf("%s: recast delay %v, want %v", pr.ProfileID(), got, tc.want)
		}
		sp := SkillSpec{ID: 500, Name: tc.skill, Kind: KindBolt}
		h := novaHarness(t)
		sp = pr.withRecast(sp)
		if !h.f.skillReady(sp) {
			t.Fatalf("%s: not ready before the first cast", tc.skill)
		}
		h.f.lastCastSkill[sp.ID] = h.f.now()
		if h.f.skillReady(sp) {
			t.Errorf("%s: ready right after a cast", tc.skill)
		}
		h.s.Sleep(tc.want + time.Second)
		if !h.f.skillReady(sp) {
			t.Errorf("%s: still held back after %v", tc.skill, tc.want+time.Second)
		}
	}
}

// A profile without the row, and a skill the row does not name, keep the cooldown of skills.txt.
func TestRecastRowIsInertWithoutARow(t *testing.T) {
	for _, tc := range []struct {
		class d2.Class
		skill string
	}{{d2.Sorceress, "Fire Bolt"}, {d2.Amazon, "Lightning Bolt"}, {d2.Necromancer, "Bone Spear"}} {
		pr, err := LookupProfile(tc.class, "")
		if err != nil {
			t.Fatal(err)
		}
		sp := SkillSpec{ID: 501, Name: tc.skill, Delay: 300 * time.Millisecond}
		if got := pr.withRecast(sp); got.Delay != sp.Delay {
			t.Errorf("%s/%s: delay changed to %v", pr.ProfileID(), tc.skill, got.Delay)
		}
	}
	var nilProfile *Profile
	if nilProfile.recastDelay("Poison Nova") != 0 {
		t.Error("nil profile has a recast delay")
	}
}

// A row only ever lengthens the cooldown of skills.txt.
func TestRecastNeverShortensTheTableCooldown(t *testing.T) {
	p := &Profile{Recasts: []RecastRule{{Name: "Blizzard", MinMs: 500, Source: "U test"}}}
	sp := SkillSpec{Name: "Blizzard", Delay: 1800 * time.Millisecond}
	if got := p.withRecast(sp); got.Delay != 1800*time.Millisecond {
		t.Errorf("delay %v, want 1.8s", got.Delay)
	}
}

func TestRecastRowsAreValidated(t *testing.T) {
	skills := map[string]skillMeta{"Valkyrie": {Kind: KindSummon}}
	for name, rows := range map[string][]RecastRule{
		"no name":   {{MinMs: 1000, Source: "U x"}},
		"twice":     {{Name: "A", MinMs: 1000, Source: "U x"}, {Name: "A", MinMs: 2000, Source: "U x"}},
		"too short": {{Name: "A", MinMs: 10, Source: "U x"}},
		"no source": {{Name: "A", MinMs: 1000}},
		"a summon":  {{Name: "Valkyrie", MinMs: 1000, Source: "U x"}},
	} {
		if err := validateRecasts([]Profile{{Class: "amazon", Recasts: rows}}, skills); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
