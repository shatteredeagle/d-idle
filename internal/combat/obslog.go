package combat

// noteObsDps writes the `combat obs dps` line once per fight, the first time the portal cast guard tests the damage
// terms (card obsdps, log only). observed is the rate taken over resource.HitWindow, static the model's estimate, known
// whether a hit has been seen (only then does observed cap static); boss is a boss staging portal being open. The latch
// re-arms when the hero is out of a fight, so the next fight logs again. Decides nothing.
func (f *Fighter) noteObsDps(in SafetyInput) {
	g := in.CastGuard
	f.diagMu.Lock()
	if !in.InFight {
		f.obsLogged = false
	}
	if f.obsLogged || !in.InFight || g.Mode != 1 || !g.DmgKnown || g.ExposureSec <= 0 || g.LifeFrac <= 0 {
		f.diagMu.Unlock()
		return
	}
	f.obsLogged = true
	f.diagMu.Unlock()
	f.info("obs dps", "observed", int(g.ObsDps), "static", int(g.Incoming), "known", g.ObsKnown, "boss", in.Staged, "life", pct(in.Life, in.Max))
}
