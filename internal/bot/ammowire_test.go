package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/town"
)

// ammowire (TASK-75864): town.ammoFirst reaches the bot's resource input. The price comes from town.Town.AmmoFirst, whose
// knob-0 and class rules are tested in internal/town (TestAmmoFirstNeed); here the Townsman is a stub that answers like it.

type ammoTown struct {
	Townsman
	need func(*d2.Snapshot) town.AmmoNeed
}

func (a ammoTown) AmmoFirst(s *d2.Snapshot, _ int) town.AmmoNeed { return a.need(s) }

// launcher stands in for the Amazon: the fake world reads class 0 (Amazon) as the Sorceress (playerClass), so the stub
// keys on the Paladin. The real Amazon row and its price are tested in internal/town (TestAmmoFirstNeed).
const launcher = d2.Paladin

// bowNeed is the knob-on answer for an empty quiver (one full 350 stack at Charsi, 81 gold, V in internal/town) and zero
// for every other class (a non-launcher).
func bowNeed(s *d2.Snapshot) town.AmmoNeed {
	if s.Player.Class == launcher {
		return town.AmmoNeed{Gold: 81, Empty: true}
	}
	return town.AmmoNeed{}
}

func ammoRig(t *testing.T, class d2.Class, gold int, need func(*d2.Snapshot) town.AmmoNeed) *rig {
	g := brokeTravelRig(t, class, gold)
	if need != nil {
		g.r.d.Town = ammoTown{Townsman: g.r.d.Town, need: need}
	}
	return g
}

func TestAmmoWireInput(t *testing.T) {
	for _, c := range []struct {
		name  string
		class d2.Class
		need  func(*d2.Snapshot) town.AmmoNeed
		gold  int
		empty bool
	}{
		{"amazon bow knob on", launcher, bowNeed, 81, true},
		{"sorceress control knob on", d2.Sorceress, bowNeed, 0, false},
		{"amazon knob off", launcher, func(*d2.Snapshot) town.AmmoNeed { return town.AmmoNeed{} }, 0, false},
		{"town without ammo pricing", launcher, nil, 0, false},
	} {
		g := ammoRig(t, c.class, 200, c.need)
		in := g.r.resInput(g.r.latest())
		if in.AmmoGold != c.gold || in.AmmoEmpty != c.empty {
			t.Errorf("%s: AmmoGold %d AmmoEmpty %v, want %d %v", c.name, in.AmmoGold, in.AmmoEmpty, c.gold, c.empty)
		}
	}
}

// The empty-quiver Amazon: poor at 50 gold with the ammo in the reason, arrows before the portal and potions at 150 gold,
// and nothing else changes for the control.
func TestAmmoWireKitAndPoverty(t *testing.T) {
	g := ammoRig(t, launcher, 50, bowNeed)
	in := g.r.resInput(g.r.latest())
	v := resource.PovertyCheck(in, resource.FromEnv(*g.r.e.Tune), false)
	if !v.On || !strings.Contains(v.Reason, "ammo 81 gold") {
		t.Errorf("poverty %+v, want on with the ammo line", v)
	}
	if k := resource.BuyKit(in, resource.FromEnv(*g.r.e.Tune)); k.Ammo || k.TP || k.HP != 0 {
		t.Errorf("50 gold: kit %+v, want nothing (the gold waits for the arrows)", k)
	}
	if kit, known := g.r.kitRead(g.r.latest()); known && (!kit.Ammo || !strings.Contains(strings.Join(kit.missing(), ","), "ammo")) {
		t.Errorf("kit %+v misses the ammo line", kit)
	}

	g = ammoRig(t, launcher, 150, bowNeed)
	in = g.r.resInput(g.r.latest())
	if k := resource.BuyKit(in, resource.FromEnv(*g.r.e.Tune)); !k.Ammo {
		t.Errorf("150 gold: kit %+v, want the arrows first", k)
	}
	if trip := g.r.tripVerdict(g.r.latest()); !trip.Go || !strings.Contains(trip.Reason, "quiver") {
		t.Errorf("affordable ammo, empty quiver: trip %+v, want go", trip)
	}

	g = ammoRig(t, d2.Sorceress, 150, bowNeed)
	if kit, known := g.r.kitRead(g.r.latest()); known && kit.Ammo {
		t.Errorf("control: kit %+v has an ammo line", kit)
	}
	if trip := g.r.tripVerdict(g.r.latest()); trip.Go && strings.Contains(trip.Reason, "quiver") {
		t.Errorf("control: trip %+v for a quiver", trip)
	}
}
