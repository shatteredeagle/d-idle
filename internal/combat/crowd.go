package combat

import (
	"context"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/resource"
)

// Crowd rule (SME decision EXP, docs/combat.md "Crowd rule"): Soaky died three times at one spot with 22 hostiles near,
// life 50 percent to 0 in about 3 s. The rule is ADDITIVE: it only looks at hostiles within crowdRadius, so the normal
// 55 percent drink and 25 percent chicken rules still decide ordinary fights alone. Thresholds are knobs
// (combat.crowdN, crowdPortalPct, crowdDrinkPct, crowdAbandonN); the radii below are U (judgment, not measured).
const (
	crowdRadius      = 8                        // subtiles: a hostile this close counts to the crowd
	crowdAdjacentMax = resource.CastAdjacentMax // this many adjacent monsters or more: the portal cast and walk are too exposed (U; a hit does not cut it)
	crowdRetreatDist = 20                       // subtiles an abandon retreat goes before the portal
	crowdMaxSteps    = 8                        // retreat steps of one abandon
)

// Crowd counts the hostiles within crowdRadius of the player and those adjacent (within reach subtiles: the
// combat.crowdAdjacent knob, the melee reach of the monsters met, see docs/fixcrowd.md).
func Crowd(p *d2.Player, hs []Target, reach float64) (crowd, adjacent int) {
	for _, h := range hs {
		if h.Dist <= crowdRadius {
			crowd++
		}
		if h.Dist <= reach {
			adjacent++
		}
	}
	return crowd, adjacent
}

// crowdDecide is the crowd part of Decide: ok is false when the rule has nothing to say and the normal rules go on.
func crowdDecide(in SafetyInput, lp int, heal, rejuv bool) (SafetyAction, bool) {
	t := in.Tune
	if t.CrowdN <= 0 || in.Crowd < t.CrowdN {
		return SafetyNone, false
	}
	surrounded := in.Adjacent >= crowdAdjacentMax
	drink := func() (SafetyAction, bool) {
		switch {
		case heal && in.HealReady:
			return DrinkLife, true
		case rejuv && in.RejuvReady:
			return DrinkRejuv, true
		}
		return SafetyNone, false
	}
	if in.Staged {
		// A boss staging portal is open (card bossbehaviour, V clips: "chose crowd-retreat first" at 23 to 49 percent with 6 potions
		// in the belt): the row's retreat line is the escape and the encounter's own leave line the last resort; the crowd's step
		// away or portal would cancel the boss run from outside. A ready potion under the crowd drink line comes first.
		if lp < t.CrowdDrinkPct {
			return drink()
		}
		return SafetyNone, false
	}
	if t.CrowdAbandonN > 0 && in.Crowd >= t.AbandonN(in.Quest) && (in.Walking || lp <= t.CrowdPortalPct) {
		// Card leavefall3: a ready potion also goes first below the normal drink line when not surrounded; the abandon is a
		// walk of several steps and a cast, the potion does not cost one more than a tick (its cooldown then lets the
		// abandon go on). Root cause of the 'chose crowd-abandon first' lines: the verdict ran with a potion ready.
		if lp < t.CrowdDrinkPct && (surrounded || lp < t.DrinkLifePct) {
			if a, ok := drink(); ok {
				return a, true // cannot walk away from three attackers at this life: drink first
			}
		}
		// An abandon steps away first when it can; with no step to take the cast is made where the hero stands, so the
		// guardone guard (castguard.go) asks the same test every other portal path asks.
		if in.HasPortal && (in.CanRetreat || !in.exposedCast()) {
			return CrowdAbandon, true
		}
		if in.CanRetreat {
			return CrowdRetreat, true
		}
	}
	if t.CrowdDrinkFirstN > 0 && lp <= t.CrowdPortalPct && lp > t.CrowdDrinkFirstFloor && in.Belt.Count(PotionHealing) >= t.CrowdDrinkFirstN {
		// card mercchurn: a full belt drinks before the portal; the floor keeps the portal for a real emergency
		if a, ok := drink(); ok {
			return a, true
		}
	}
	if blocked, _ := in.castBlocked(); lp <= t.CrowdPortalPct && in.HasPortal && !blocked {
		return TownPortal, true
	}
	if lp < t.CrowdDrinkPct {
		if a, ok := drink(); ok {
			return a, true
		}
	}
	if lp <= t.CrowdPortalPct && surrounded && in.CanRetreat {
		return CrowdRetreat, true
	}
	return SafetyNone, false
}

// CrowdWithin counts the hostiles within radius subtiles of the player.
func CrowdWithin(hs []Target, radius float64) int {
	n := 0
	for _, h := range hs {
		if h.Dist <= radius {
			n++
		}
	}
	return n
}

// farCrowdDecide is the rule for packs that stand mostly outside crowdRadius (archers, casters): CrowdFarN hostiles within
// CrowdFarRadius and life at or below CrowdFarPct leave by portal when the cast is not blocked, else drink.
func farCrowdDecide(in SafetyInput, lp int, heal, rejuv bool) (SafetyAction, bool) {
	t := in.Tune
	if t.CrowdFarN <= 0 || in.CrowdFar < t.CrowdFarN || lp > t.CrowdFarPct || !in.InFight {
		return SafetyNone, false
	}
	if blocked, _ := in.castBlocked(); in.HasPortal && !blocked {
		return TownPortal, true
	}
	switch {
	case heal && in.HealReady:
		return DrinkLife, true
	case rejuv && in.RejuvReady:
		return DrinkRejuv, true
	}
	return SafetyNone, false
}

// SetQuestCrowd tells the fighter a player-started quest chunk runs (the quest crowd-abandon size applies). Safe from
// any goroutine.
func (f *Fighter) SetQuestCrowd(on bool) { f.questCrowd.Store(on) }

// SetWalking tells the fighter whether the bot is on a travel or quest walk (the crowd-abandon rule is for walks; in a
// fight the same crowd is fought). Safe from any goroutine.
func (f *Fighter) SetWalking(on bool) { f.walking.Store(on) }

// crowdPoints lists the positions of the hostiles within crowdRadius+4 (the crowd to get away from).
func crowdPoints(hs []Target) []input.Point {
	var pts []input.Point
	for _, h := range hs {
		if h.Dist <= crowdRadius+4 {
			pts = append(pts, input.Point{X: h.Unit.X, Y: h.Unit.Y})
		}
	}
	return pts
}

// canRetreat reports whether a step away from the crowd exists (so Decide never asks for a retreat that cannot happen).
func (f *Fighter) canRetreat(snap *d2.Snapshot, hs []Target) bool {
	if f.mv == nil || !f.mayEvade() || f.retreatFailedRecently() {
		return false // pinned: a step away goes nowhere, so the crowd is fought in place (no lockstep tick passes in a failed walk)
	}
	p := snap.Player
	_, ok := awayPoint(input.Point{X: p.X, Y: p.Y}, crowdPoints(hs), hostileMissiles(snap), f.tune().KiteRetreat, f.valid)
	return ok
}

// retreatStep walks one step away from the crowd; it reports whether a step was taken.
func (f *Fighter) retreatStep(ctx context.Context, snap *d2.Snapshot, hs []Target) (bool, error) {
	p := snap.Player
	me := input.Point{X: p.X, Y: p.Y}
	pt, ok := awayPoint(me, crowdPoints(hs), hostileMissiles(snap), f.tune().KiteRetreat, f.valid)
	if !ok {
		return false, nil
	}
	f.info("crowd: stepping away", "crowd", len(crowdPoints(hs)), "life", pct(p.Life, p.MaxLife), "to", pt)
	return true, f.evadeBounded(ctx, me, pt)
}

// crowdAct carries out CrowdRetreat (one step) or CrowdAbandon (retreat 20+ subtiles, then a portal).
func (f *Fighter) crowdAct(ctx context.Context, a SafetyAction) error {
	snap, err := f.read(ctx)
	if err != nil {
		return err
	}
	hs := Hostiles(snap, f.hostileCtx(snap.Player))
	if a == CrowdRetreat {
		_, err := f.retreatStep(ctx, snap, hs)
		return err
	}
	if f.potionlessCase(snap, hs) {
		if f.packPotion(snap, PotionHealing) != nil || f.packPotion(snap, PotionRejuv) != nil {
			return f.drink(ctx, DrinkLife) // drinkMode falls back to the pack (packdrink.go)
		}
		if f.runnerClose(snap, snap.Player, float64(f.tune().KiteDistance)) || !f.canRetreat(snap, hs) {
			return nil // walking away from a runner, or a pinned hero, only costs hits: as before, the fight goes on
		}
		f.info("crowd: potionless retreat then portal", "hostiles", len(hs), "life", pct(snap.Player.Life, snap.Player.MaxLife))
	}
	start := input.Point{X: snap.Player.X, Y: snap.Player.Y}
	f.info("crowd: abandoning the walk", "crowd", len(crowdPoints(hs)), "life", pct(snap.Player.Life, snap.Player.MaxLife))
	for i := 0; i < crowdMaxSteps && f.mv != nil && !f.arr.bounce.Load(); i++ { // an arrival crowd stands at 1 to 2 subtiles: no walk, the portal at once
		me := input.Point{X: snap.Player.X, Y: snap.Player.Y}
		if pdist(start, me) >= crowdRetreatDist {
			break
		}
		moved, err := f.retreatStep(ctx, snap, hs)
		if err != nil || !moved {
			break
		}
		if snap, err = f.read(ctx); err != nil {
			return err
		}
		hs = Hostiles(snap, f.hostileCtx(snap.Player))
	}
	if snap, err = f.read(ctx); err == nil {
		f.escapeCC(ctx, snap, Hostiles(snap, f.hostileCtx(snap.Player)))
	}
	if f.Portal != nil {
		return f.Portal(ctx)
	}
	return f.openPortal(ctx)
}

// potionlessCase reports that a CrowdAbandon is the card nopotion answer (meleeCastGuard) and not a crowd rule: no healing
// or rejuvenation potion in the belt, the portal cast too exposed, and fewer hostiles than combat.crowdAbandonN.
func (f *Fighter) potionlessCase(snap *d2.Snapshot, hs []Target) bool {
	t := f.tune()
	p := snap.Player
	crowd, adj := Crowd(p, hs, float64(t.CrowdAdjacent))
	if t.CrowdAbandonN > 0 && crowd >= t.AbandonN(f.questCrowd.Load()) {
		return false
	}
	belt := BeltOf(snap.Inventory, f.cat)
	if belt.Count(PotionHealing)+belt.Count(PotionRejuv) > 0 {
		return false
	}
	blocked, _ := castGuard(f.e.Data, f.e.Tune.Bot, t, p, hs).Blocked(adj, p.Life)
	return blocked
}

// portalFlightMax bounds PortalInFlight: a cast that has not ended after this long is not protected from a cancel.
const portalFlightMax = 8 * time.Second

// PortalInFlight reports that a TownPortal action is under way now (its cast started less than portalFlightMax ago). The bot's guard
// reads it so that its own verdict does not cancel the very cast the fight loop began: Questy death 15 lost the first cast
// "before the click" to the guard and the second cast came too late.
func (f *Fighter) PortalInFlight() bool {
	at := f.portalActAt.Load()
	return at != 0 && f.now().Sub(time.Unix(0, at)) < portalFlightMax
}

// PortalCast is the last Town Portal cast the fighter made: when it started, how long it took and whether it opened.
type PortalCast struct {
	Started bool
	Start   time.Time
	Dur     time.Duration
	OK      bool
}

// LastPortalCast reports the last portal cast (Started false when there was none), for the death autopsy.
func (f *Fighter) LastPortalCast() PortalCast {
	f.diagMu.Lock()
	defer f.diagMu.Unlock()
	return f.portalCast
}

type castRec struct {
	at    time.Time
	skill int
}

const castRingMax = 64

func (f *Fighter) noteCast(skill int, at time.Time) {
	f.diagMu.Lock()
	f.casts = append(f.casts, castRec{at, skill})
	if n := len(f.casts) - castRingMax; n > 0 {
		f.casts = append([]castRec(nil), f.casts[n:]...)
	}
	f.diagMu.Unlock()
}

// RecentCasts counts the skill casts in the last window, in total and per skill id, for the death autopsy.
func (f *Fighter) RecentCasts(window time.Duration) (int, map[int]int) {
	cut := f.now().Add(-window)
	by := map[int]int{}
	n := 0
	f.diagMu.Lock()
	defer f.diagMu.Unlock()
	for _, c := range f.casts {
		if !c.at.Before(cut) {
			by[c.skill]++
			n++
		}
	}
	return n, by
}
