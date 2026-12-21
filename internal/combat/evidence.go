package combat

import (
	"time"

	"d2lod-bot/internal/data"
)

// evidenceGap is the least time between two evidence lines of one rule and outcome.
const evidenceGap = 30 * time.Second

// evidence writes the line `combat evidence rule=<knob> outcome=<what>` when a rule behind a default-0 knob met its
// case, also when it then did nothing: a log window without the line says the rule was never exercised, which a
// missing action line alone cannot (docs/probes/graduations-2026-11-28.md).
func (f *Fighter) evidence(rule, outcome string, args ...any) {
	now, k := f.now(), rule+"/"+outcome
	f.diagMu.Lock()
	if at, ok := f.evidAt[k]; ok && now.Sub(at) < evidenceGap {
		f.diagMu.Unlock()
		return
	}
	if f.evidAt == nil {
		f.evidAt = map[string]time.Time{}
	}
	f.evidAt[k] = now
	f.diagMu.Unlock()
	f.info("evidence", append([]any{"rule", rule, "outcome", outcome}, args...)...)
}

// noteCastGuard logs what the portal guard did with a town portal the survival rule asked for in a fight: the
// refusal (both modes), or the mode 1 pass with its terms.
func (f *Fighter) noteCastGuard(emitter string, in SafetyInput, a SafetyAction) {
	if !in.InFight || decideBase(in) != TownPortal {
		return
	}
	b, why := in.castBlocked()
	switch g := in.CastGuard; {
	case b && a != TownPortal:
		f.noteCastRefused(emitter, why, in)
		f.noteCastBlocked(in)
	case !b && g.Mode == 1:
		f.evidence("portalGuard", "allowed", "adjacent", in.Adjacent, "incoming", int(g.Incoming), "dmgKnown", g.DmgKnown, "life", pct(in.Life, in.Max), "mode", g.Mode)
	}
}

// noteCastBlocked writes the evidence line of a blocked cast with the guard's inputs and its estimated loss over the
// exposure, so the prediction can be set against the life really lost. Once per 8 s (earlyPortalGap); decides nothing.
func (f *Fighter) noteCastBlocked(in SafetyInput) {
	now, k := f.now(), "portalGuard/blocked"
	f.diagMu.Lock()
	if at, ok := f.evidAt[k]; ok && now.Sub(at) < earlyPortalGap {
		f.diagMu.Unlock()
		return
	}
	if f.evidAt == nil {
		f.evidAt = map[string]time.Time{}
	}
	f.evidAt[k] = now
	f.diagMu.Unlock()
	g := in.CastGuard
	loss, limit := g.ExpectedLoss(in.Life)
	f.info("evidence", "rule", "portalGuard", "outcome", "blocked", "adjacent", in.Adjacent, "reached", g.Reached,
		"incoming", int(g.Incoming), "loss", int(loss), "limit", int(limit), "exposureMs", int(g.ExposureSec*1000),
		"dmgKnown", g.DmgKnown, "life", pct(in.Life, in.Max), "mode", g.Mode)
}

// noteThreat logs what the threat-model dodge made of the ranked hostile missiles; nothing when none was near.
func (f *Fighter) noteThreat(inc Incoming, dodged bool) {
	if len(inc.Dodge)+len(inc.Shooters) == 0 {
		return
	}
	outcome := "dodge"
	switch {
	case dodged:
	case len(inc.Dodge) == 0:
		outcome = "kill-shooter"
	default:
		outcome = "no-room"
	}
	f.evidence("threatDodge", outcome, "missiles", len(inc.Dodge), "shooters", len(inc.Shooters))
}

// standKept reports whether the StandOK knob keeps a target the reach rule would drop as never in range.
func standKept(standOK int, m *data.Monster) bool { return standOK != 0 && Stands(m) }

// earlyPortalGap is the least time between two early-portal gate lines of one reason (a fight lasts seconds; the card
// portalgate wants one line per reason per fight, not one per tick).
const earlyPortalGap = 8 * time.Second

// earlyPortalGate names the first gate that stops the early town portal (safety.go, card portalearly), or "" when
// every gate of the rule is open. It mirrors the rule's condition order and decides nothing.
func earlyPortalGate(in SafetyInput, backedOff bool) string {
	switch {
	case in.InTown:
		return ""
	case !in.InFight:
		return "not-in-fight"
	case in.Staged:
		return "staged"
	case !in.HasPortal && backedOff:
		return "portal-backoff"
	case !in.HasPortal:
		return "no-portal-scroll"
	}
	if blocked, _ := in.castBlocked(); blocked {
		return "cast-blocked"
	}
	return ""
}

// noteEarlyPortal writes `combat early portal skipped gate=<why> life=<pct> scrolls=<n> action=<a>` when the hero is
// below the early-portal line and the rule did not answer TownPortal (card portalgate: 374 deaths in the 26-39 percent
// band had 3 early portals and the log could not say which gate failed). Rate limited per reason.
func (f *Fighter) noteEarlyPortal(in SafetyInput, a SafetyAction) {
	lp := pct(in.Life, in.Max)
	if in.Tune.PortalEarlyPct <= 0 || in.Max <= 0 || in.Life <= 0 || lp >= in.Tune.PortalEarlyPct || a == TownPortal {
		return
	}
	why := earlyPortalGate(in, f.portalBackedOff())
	if why == "" {
		why = "earlier-rule" // every gate was open: an earlier line (arrival, chicken) answered first
	}
	if in.InTown {
		return
	}
	now, k := f.now(), "earlyPortal/"+why
	f.diagMu.Lock()
	if at, ok := f.evidAt[k]; ok && now.Sub(at) < earlyPortalGap {
		f.diagMu.Unlock()
		return
	}
	if f.evidAt == nil {
		f.evidAt = map[string]time.Time{}
	}
	f.evidAt[k] = now
	f.diagMu.Unlock()
	f.info("early portal skipped", "gate", why, "life", lp, "scrolls", f.portalScrolls(), "action", a.String())
}
