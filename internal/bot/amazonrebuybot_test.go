package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// judgeTown is a fakeTown that also judges the worn weapon: unfit holds the build's main attack per class ("" = fits).
type judgeTown struct {
	*fakeTown
	unfit map[d2.Class]string
}

func (j *judgeTown) WeaponUnfit(s *d2.Snapshot) string { return j.unfit[s.Player.Class] }

// amazonrebuybot: a geared (not naked) hero whose worn weapon cannot use the build's main attack makes the poverty rebuy
// trip only where the bot decides gear; the default player-decides-gear policy never does.
func TestWeaponRebuyFollowsGearPolicy(t *testing.T) {
	for _, cls := range []d2.Class{d2.Amazon, d2.Paladin} {
		for _, bot := range []int{0, 1} {
			g, _ := gearRig(t, false, 600)
			g.r.d.Town = &judgeTown{fakeTown: g.r.d.Town.(*fakeTown), unfit: map[d2.Class]string{cls: "Strafe"}}
			g.r.e.Tune.Resource.GearDecisions = bot
			g.r.poll()
			s := *g.r.latest()
			p := *s.Player
			p.Class = cls
			s.Player = &p
			if v := g.r.gearVerdict(&s); v.CanRebuy {
				t.Fatalf("%v: geared hero is a naked rebuy: %+v", cls, v)
			}
			plan, ok := g.r.rebuyDue(&s)
			if ok != (bot == 1) {
				t.Fatalf("%v gearDecisions=%d: trip %v", cls, bot, ok)
			}
			if ok {
				if !plan.Poverty || plan.GearTier != g.r.e.Tune.Bot.PovertyTier {
					t.Fatalf("%v: plan %+v", cls, plan)
				}
				g.r.noteRebuyTrip(plan, 600)
				if _, again := g.r.rebuyDue(&s); again {
					t.Fatalf("%v: rebuy loops at the same gold", cls)
				}
			}
		}
	}
}

// A worn launcher (the town says nothing is unfit), another class and too little gold make no trip, policy on.
func TestWeaponRebuyQuietCases(t *testing.T) {
	g, _ := gearRig(t, false, 600)
	g.r.e.Tune.Resource.GearDecisions = 1
	g.r.d.Town = &judgeTown{fakeTown: g.r.d.Town.(*fakeTown), unfit: map[d2.Class]string{d2.Amazon: "Strafe"}}
	g.r.poll()
	s := *g.r.latest()
	p := *s.Player
	p.Class = d2.Sorceress
	s.Player = &p
	if _, ok := g.r.rebuyDue(&s); ok {
		t.Fatal("trip for a class whose weapon fits")
	}
	p.Class, p.Gold = d2.Amazon, gearRebuyGold-1
	if _, ok := g.r.rebuyDue(&s); ok {
		t.Fatal("trip without gold")
	}
}
