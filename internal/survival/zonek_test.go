package survival

import (
	"math"
	"testing"
	"time"

	"d2lod-bot/internal/power"
)

// Card zonek: the margin ledgers of the Sorceress A/B of 2026-11-28 (seeds 331 to 347, V) pooled 2.6 to 8.5 fight
// seconds a kill against 0.4 to 1.0 predicted, so k_hero read 3.00 (the clamp) from the second choice on and every
// field past the Cold Plains read margin_low. The rows are margins and priors the seed 331 log printed.
var zonekScene = []struct {
	area              int
	name              string
	best, low, typLow float64
	xp                float64
}{
	{3, "Cold Plains", 17.9, 12.1, 99, 42},
	{4, "Stony Field", 1.8, 1.2, 40, 157},
	{5, "Dark Wood", 1.8, 1.23, 48.8, 376},
}

var zonekWalk = ZoneKey{2, "normal"} // the trivial field the hero crosses first

func zonekInput(e env, h power.Hero, arch string, cur ZoneKey, now time.Time) Input {
	in := activeIn(e, h, arch, now)
	base := in.Cands[0]
	in.Cands, in.Current = nil, cur
	for _, z := range zonekScene {
		c := base
		c.Key, c.Name, c.Units, c.MLvl = ZoneKey{z.area, "normal"}, z.name, 150, h.Level
		c.ZM.Bad.Best, c.ZM.Bad.Low, c.ZM.Typical.Low = z.best, z.low, z.typLow
		c.Eco.KillsPerMin, c.Eco.XPPerMin = 9, z.xp
		in.Cands = append(in.Cands, c)
	}
	return in
}

// walk feeds fights on trivial monsters at the pace of the logs: obs seconds a kill against pred from the model.
func walk(l *Ledger, kills int, obs, pred, power float64) {
	for i := 0; i < kills; i += 3 {
		l.Observe(zonekWalk, t0, Event{Kind: EvFight, Kills: 3, Seconds: 3 * obs, PredKillSec: 3 * pred, Taken: 1, PredTaken: 3}, power)
	}
}

func TestSlowPaperKillsDoNotCampTheFirstField(t *testing.T) {
	for _, b := range []struct {
		name, arch string
		hero       func(int) power.Hero
		obs, pred  float64
	}{
		{"sorceress", "caster", sorceress, 4.2, 0.57}, // V ledger of margin seed 331
		{"paladin", "bruiser", paladin, 5, 1.6},       // I: a melee hero with the same overhead per kill
	} {
		t.Run(b.name, func(t *testing.T) {
			e := newEnv(t, b.arch)
			l := NewLedger(e.p)
			h := b.hero(12)
			in := zonekInput(e, h, b.arch, ZoneKey{}, t0)
			d, err := l.Choose(in)
			if err != nil {
				t.Fatal(err)
			}
			if d.Name != "Dark Wood" {
				t.Fatalf("premise: the first pick is Dark Wood (8 of 8 seeds), got %q", d.Name)
			}
			walk(l, 60, b.obs, b.pred, in.Power)
			if raw := l.HeroSec / l.HeroPred; raw < e.p.KMax {
				t.Fatalf("premise: the bare ratio %.2f is past the clamp", raw)
			}
			if k := l.KHero(); k > 1.5 {
				t.Errorf("k_hero %.2f after %0.f kills at %.1f s against %.2f s on paper: the walking allowance must cover it", k, l.HeroKill, b.obs, b.pred)
			}
			d, err = l.Choose(zonekInput(e, h, b.arch, zonekWalk, t0.Add(time.Minute)))
			if err != nil {
				t.Fatal(err)
			}
			if d.Name != "Dark Wood" {
				t.Errorf("after the walk the pick is %q (%s), want Dark Wood: the hero camps the first field", d.Name, d.Why.Code)
			}
		})
	}
}

// The allowance forgives the walking, not a hero that really is slow, and never credits speed.
func TestHeroRatioKeepsARealSlowHeroAndAFastOne(t *testing.T) {
	p := params(t)
	slow := NewLedger(p)
	walk(slow, 300, 20, 0.5, 100)
	if k := slow.KHero(); k != p.KMax {
		t.Errorf("k_hero %.2f for 20 s a kill against 0.5 on paper, want the clamp %.2f", k, p.KMax)
	}
	fast := NewLedger(p)
	walk(fast, 300, 1, 2, 100)
	w := fast.HeroKill / (fast.HeroKill + p.ShrinkKills)
	if k, want := fast.KHero(), 1+w*(0.5-1); math.Abs(k-want) > 1e-9 {
		t.Errorf("k_hero %.3f for a hero twice as fast as predicted, want the bare ratio's %.3f", k, want)
	}
	mid := NewLedger(p)
	walk(mid, 300, 3, 2, 100) // slower than paper, inside the allowance
	if k := mid.KHero(); k != 1 {
		t.Errorf("k_hero %.3f inside the allowance, want 1", k)
	}
}
