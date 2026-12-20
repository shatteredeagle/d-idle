package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
)

// keepPrimary is data: only the Sorceress lightning and blizzard (under clvl 26) profiles carry it; every other
// profile, Paladin included, keeps today's economy.
func TestKeepsPrimaryIsData(t *testing.T) {
	for i := range Profiles() {
		pr := &Profiles()[i]
		want := pr.Class == "sorceress" && (pr.Build == "lightning" || pr.Build == "lightning_nova" || pr.Build == "blizzard")
		if got := pr.keepsPrimary(10); got != want {
			t.Errorf("%s: keepsPrimary(10) = %v, want %v", pr.ProfileID(), got, want)
		}
		if pr.Build == "blizzard" && pr.Class == "sorceress" && pr.keepsPrimary(26) {
			t.Errorf("%s: keepsPrimary must end at clvl 26", pr.ProfileID())
		}
	}
	if (&Profile{Class: "paladin"}).keepsPrimary(5) {
		t.Error("a profile without an economy block keeps today's behaviour")
	}
}

// With keepPrimary the economy sees only the first affordable ready attack; unaffordable, it sees the whole band.
func TestResSkillsKeepPrimary(t *testing.T) {
	h := newHarness(t)
	h.f.Build = "lightning"
	snap, err := h.s.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	p := snap.Player
	order := []SkillSpec{{Name: "Charged Bolt", Cost: 6}, {Name: "Fire Bolt", Cost: 3}}
	p.Class = d2.Sorceress
	p.Mana = 10
	if got := h.f.resSkills(p, nil, order, false); bolts(got) != 1 || got[0].Name != "Charged Bolt" {
		t.Fatalf("affordable primary: %+v", got)
	}
	p.Mana = 4
	if got := h.f.resSkills(p, nil, order, false); bolts(got) < 2 {
		t.Fatalf("unaffordable primary must leave the cheaper skill: %+v", got)
	}
	h.f.Build = "cold" // the cold profile has no economy block: today's list
	p.Mana = 10
	if got := h.f.resSkills(p, nil, order, false); bolts(got) < 2 {
		t.Fatalf("a profile without keepPrimary changed: %+v", got)
	}
}

func bolts(in []resource.Skill) (n int) {
	for _, s := range in {
		if !s.Melee {
			n++
		}
	}
	return
}
