package bot

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
)

// PACKBUFFER (docs/research/pack-buffer-2026-12-05.md, cards packbuffer and roadmanasupply): spare potions in the pack on
// top of the belt and the kit minimum. The class table is d2.PackBufferFor (data); the knobs scale it and set the gold
// floor and the cells kept free (resource.packBuffer*).

// packBuffer is the spare healing and mana potions the hero should carry now: the class table at its level and max mana,
// times resource.packBufferPct. An unknown class is logged once and gets none.
func (r *Runner) packBuffer(s *d2.Snapshot) (hp, mp int) {
	rt := r.e.Tune.Resource
	if s == nil || s.Player == nil || rt.PackBufferPct <= 0 {
		return 0, 0
	}
	hp, mp, err := d2.PackBufferFor(s.Player.Class, s.Player.Level, s.Player.MaxMana, minorManaRestore)
	if err != nil {
		r.planWarn.Do(func() { r.e.Log.Warn("pack buffer: " + err.Error()) })
		return 0, 0
	}
	return scalePct(hp, rt.PackBufferPct), scalePct(mp, rt.PackBufferPct)
}

// scalePct is n times pct percent, rounded up (a buffer of 1 at 50 percent stays 1).
func scalePct(n, pct int) int { return (n*pct + 99) / 100 }

// fillPackBuffer puts the spares on a chore plan.
func (r *Runner) fillPackBuffer(p *ChorePlan, s *d2.Snapshot) {
	p.BufHealing, p.BufMana = r.packBuffer(s)
}

// fillLowWater sets the low-water marks of the trip trigger: carried healing and mana (belt plus pack) below which the
// trip tops the spares up, a mark only while the gold covers a refill above the buffer floor (a trip that cannot buy is
// the futile trip the policy already refuses). From the kit gate level only, like the kit trips.
func (r *Runner) fillLowWater(in *resource.Input, s *d2.Snapshot, haveHP, haveMP int) {
	rt := r.e.Tune.Resource
	in.HaveHP, in.HaveMP = haveHP, haveMP
	if rt.PackBufferLowPct <= 0 || s == nil || s.Player == nil || s.Player.Level < rt.KitGateLevel || in.Gold-rt.PackBufferGold < rt.KitPotionGold {
		return
	}
	hp, mp := r.packBuffer(s)
	if mp > 0 && resource.ManaNeedFor(in.Class, in.Build) >= 2 {
		in.LowMP = scalePct(mp, rt.PackBufferLowPct) + 1
	}
	if hp > 0 {
		in.LowHP = scalePct(hp, rt.PackBufferLowPct) + rt.KitMinHP
	}
}
