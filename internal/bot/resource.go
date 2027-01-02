package bot

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/ladder"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/supply"
	"d2lod-bot/internal/town"
)

// resInput fills the policy input from a snapshot outside a fight (docs/resource.md: TownTripTrigger every idle tick).
// Fight-only fields (danger, skills, merc) stay zero: the fighter feeds those itself.
func (r *Runner) resInput(s *d2.Snapshot) resource.Input { return r.resInputOpt(s, true) }

// resInputOpt is resInput; judge false takes the sell count from the memo instead of judging the pack (callers off
// the bot loop, sellableCached).
func (r *Runner) resInputOpt(s *d2.Snapshot, judge bool) resource.Input {
	p := s.Player
	in := resource.Input{
		Life: p.Life, MaxLife: p.MaxLife, Mana: p.Mana, MaxMana: p.MaxMana, InTown: p.InTown(), Gold: p.Gold,
		Level: p.Level, Class: p.Class, Diff: p.Difficulty, Area: p.Area, LastTripGold: -1, NearTown: resource.NearTownArea(p.Area), ChainHome: resource.ChainHomeArea(p.Area),
		Hostiles: r.hostileNear(s, r.e.Tune.Combat.FightRadius),
		Build:    leveler.ResolveBuild(r.cfg.LevelerBuild, p.Class.String()),
	}
	r.obMu.Lock()
	if r.ob.tripGoldSet {
		in.LastTripGold = r.ob.tripGold
	}
	in.IdleTrips = r.ob.idleTrips
	in.TripsRecent = r.tripsRecentLocked(r.e.Clock.Now())
	r.obMu.Unlock()
	if judge {
		in.Sellable = r.sellableOnce(s)
	} else {
		in.Sellable = r.sellableCached()
	}
	in.HasTP = r.hasPortalSource(s)
	in.AmmoGold, in.AmmoEmpty = r.ammoNeed(s)
	mc := d2.FindMerc(s)
	in.SetMerc(mc, r.merc.observe(mc, p.InTown(), r.e.Clock.Now()))
	c, known := r.supplyCount(s)
	if !known {
		return in
	}
	in.Belt.HP, in.Belt.MP, in.Belt.RV = c.Belt[supply.HP], c.Belt[supply.MP], c.Belt[supply.RV]
	in.Belt.HPTier = c.BeltTier[supply.HP]
	in.Belt.PackHP, in.Belt.PackRV = c.Pack[supply.HP], c.Pack[supply.RV]
	r.fillLowWater(&in, s, c.Healing(), c.Mana())
	// BELTFIX5: with no healing potion anywhere the town visit withdraws the stash gold for the kit (Town.withdraw), so
	// every purse test of the policy (poor, futile, trip floor, recovery) sees purse plus bank. Gate 1 20261103-0338:
	// 6 gold in the pack, 1418 in the stash, 7 virtual minutes without a potion.
	if healingOf(in) == 0 {
		in.Gold += p.StashGold
	}
	return in
}

// ammoNeeder is the optional Townsman half that prices the ammo restock (town.Town.AmmoFirst, knob town.ammoFirst).
type ammoNeeder interface {
	AmmoFirst(s *d2.Snapshot, act int) town.AmmoNeed
}

// ammoNeed is the price of one full ammo stack in the hero's act and whether the quiver is empty (an empty quiver cannot
// attack: card ammowire, row 26 B1/B3). Zero with the knob off, no Town or a Town that cannot price ammo, so the
// resource policy sees today's input.
func (r *Runner) ammoNeed(s *d2.Snapshot) (gold int, empty bool) {
	an, ok := r.d.Town.(ammoNeeder)
	if !ok || s == nil || s.Player == nil {
		return 0, false
	}
	n := an.AmmoFirst(s, data.ActOfArea(s.Player.Area))
	return n.Gold, n.Empty
}

// tripVerdict is the resource policy's answer to "is a town trip worth it now".
func (r *Runner) tripVerdict(s *d2.Snapshot) resource.Trip {
	in, rt := r.resInput(s), r.snapTuning(s)
	trip := resource.TownTripTrigger(in, rt)
	if !trip.Go && in.AmmoEmpty && in.Gold >= in.AmmoGold && !in.InTown && in.Hostiles == 0 {
		// never at 0 ammo (row 26 B1): the arrows are paid, so fetch them before the quiver costs a fight
		switch {
		case in.HasTP:
			trip = resource.Trip{Go: true, Method: resource.ByPortal, Reason: "empty quiver, ammo affordable"}
		case in.NearTown:
			trip = resource.Trip{Go: true, Method: resource.ByWalk, Reason: "empty quiver, ammo affordable"}
		}
	}
	trip = r.askTrip(s, in, rt, trip)
	r.noteTripVerdict(in, trip)
	return trip
}

// askTrip is point t1.town.trigger (docs/t0-slice.md): the policy's verdict is the answer until the ladder (when on)
// learns a rule for the context. The ladder can only stop a trip the policy wants (a learned "keep going"): a trip
// needs the policy's method (portal or walk), which an answer cannot supply, so only Go verdicts are asked.
func (r *Runner) askTrip(s *d2.Snapshot, in resource.Input, rt resource.Tuning, trip resource.Trip) resource.Trip {
	l := ladder.Active()
	if l == nil || !trip.Go { // nothing to veto: no question for a trip the policy does not want
		return trip
	}
	_, pct, _ := r.beltAndInv(s)
	fv := resource.FieldGate(in, rt) // HaveHP and WantHP are filled whether or not the belt gate is on
	v, err := l.TripWanted(ladder.HeroFrom(s.Player).With("have", fv.HaveHP, "want", fv.WantHP), ladder.BeltBand(fv.HaveHP, fv.WantHP), pct, trip.Go)
	if err != nil {
		l.Fault(err)
		return trip
	}
	if trip.Go && !v {
		return resource.Trip{Reason: "ladder: keep going (" + trip.Reason + ")"}
	}
	return trip
}

// idleTripGold is the gold growth below which a finished chore counts as an idle trip.
const idleTripGold = 10

// noteTripEnd records the gold a finished trip left on the basis of the policy's Gold (codefix F2): the stash counts
// while no healing potion is carried, so a visit that could not turn it into a potion is futile the next time too.
func (r *Runner) noteTripEnd(s *d2.Snapshot) { r.noteTripGold(r.resInput(s).Gold) }

// noteTownFutile sets the in-town latch (codefix67 F7) after a finished trip that left the character in town with no
// healing potion and no more gold on the policy basis than the trip began with: another round would repeat the same
// shop, stash and withdraw walks. Gold growth, a potion, or leaving town lifts it (townLatched).
func (r *Runner) noteTownFutile(t *trip, s *d2.Snapshot) {
	in := r.resInput(s)
	r.obMu.Lock()
	defer r.obMu.Unlock()
	r.ob.townLatch = s.Player.InTown() && in.Gold < t.startBasis+idleTripGold && healingOf(in) == 0
	r.ob.townLatchGold = in.Gold
	r.ob.townLatchAt = r.e.Clock.Now()
	r.ob.churnLogged = false
}

// healingOf is the one healing count of the bot side: belt and pack, healing and rejuvenation.
func healingOf(in resource.Input) int {
	return in.Belt.HP + in.Belt.RV + in.Belt.PackHP + in.Belt.PackRV
}

// townLatched reports whether the latch holds now. In town it clears with a healing potion or after gold growth. In
// the field it holds on (povchurn): the leave-panic-return loop of a poor, portal-less hero (Barbarian G1 2027-01-01,
// 6 to 7 town entries a minute, gold 36 against a kit of 190) began when leaving town dropped the latch. The field hold
// ends with a potion, gold for one potion (Resource.KitPotionGold), the trip window, or life under the potion
// emergency line (a survival trip is never held). No class or build is named: poverty is gold and potions.
func (r *Runner) townLatched(s *d2.Snapshot) bool {
	in := r.resInput(s)
	rt := r.e.Tune.Resource
	r.obMu.Lock()
	defer r.obMu.Unlock()
	if !r.ob.townLatch {
		return false
	}
	if healingOf(in) > 0 {
		r.ob.townLatch = false
		return false
	}
	if s.Player.InTown() {
		if in.Gold >= r.ob.townLatchGold+idleTripGold {
			r.ob.townLatch = false
			return false
		}
		return true
	}
	gap := time.Duration(rt.TripWindowMin) * time.Minute
	if in.Gold >= r.ob.townLatchGold+max(rt.KitPotionGold, idleTripGold) || s.Player.LifePct() < r.e.Tune.Combat.PotionEmergencyPct ||
		gap <= 0 || r.e.Clock.Now().Sub(r.ob.townLatchAt) >= gap {
		r.ob.townLatch = false
		return false
	}
	return true
}

// noteTripGold remembers the gold a finished chore left, so a trip that could not fix a need is not repeated until
// gold has grown (TownTripTrigger.Futile).
func (r *Runner) noteTripGold(gold int) {
	r.obMu.Lock()
	// a chore that ended with (almost) no more gold than the previous one bought and sold nothing (U approximation)
	if r.ob.tripGoldSet && gold-r.ob.tripGold < idleTripGold {
		r.ob.idleTrips++
	} else {
		r.ob.idleTrips = 0
	}
	r.ob.tripGold, r.ob.tripGoldSet = gold, true
	now := r.e.Clock.Now()
	r.ob.tripTimes = append(r.tripTimesLocked(now), now)
	r.obMu.Unlock()
}

// logTrip writes the one line per finished trip: what it cost and how much of the budget is gone.
func (r *Runner) logTrip(t *trip, gold int) {
	r.obMu.Lock()
	n := len(r.ob.tripTimes)
	kitN, level := 0, r.ob.level
	_, kitReason, isKit := strings.Cut(t.plan.Reason, "kit: ")
	if strings.Contains(t.plan.Reason, resource.RecoveryKitReason) {
		r.ob.recKitTrips++
	}
	if isKit {
		r.ob.kitTrips++
		kitN = r.ob.kitTrips
	}
	r.obMu.Unlock()
	if isKit {
		missing, _, _ := strings.Cut(kitReason, "]")
		r.e.Log.Info("kitgate-trip", "level", level, "missing", missing, "gold", gold, "trip", kitN)
	}
	rt := r.e.Tune.Resource
	r.e.Log.Info("trip budget: trip done", "reason", t.plan.Reason, "emergency", t.emergency, "goldBefore", t.startGold, "goldAfter", gold,
		"spent", t.startGold-gold, "tripsInWindow", n, "windowMin", rt.TripWindowMin, "budget", rt.TripBudget, "goldFloor", rt.TripGoldFloor)
}

// tripTimesLocked drops the trips older than the budget window and returns the rest (obMu held).
func (r *Runner) tripTimesLocked(now time.Time) []time.Time {
	win := time.Duration(r.e.Tune.Resource.TripWindowMin) * time.Minute
	keep := r.ob.tripTimes[:0]
	for _, t := range r.ob.tripTimes {
		if now.Sub(t) < win {
			keep = append(keep, t)
		}
	}
	r.ob.tripTimes = keep
	return keep
}

func (r *Runner) tripsRecentLocked(now time.Time) int { return len(r.tripTimesLocked(now)) }

// starveStep is the no-portal fallback of starveArea: the first non-town plan step of the character's own act (a
// character standing in act 2's town must not be sent to the Blood Moor), else the first step of the difficulty. ok is
// false when that step is cleared or banned.
func (r *Runner) starveStep(s *d2.Snapshot, diff string) (int, bool) {
	return r.starveStepEx(s, diff, nil)
}

// starveStepEx is starveStep with areas the own-level pick must not take (the recovery no-potion rule). The floor is the
// first field of the hero's act; when ban holds that field (a hero in act 2 or later with no potion: every area of the
// act is above the limit, review 11 N4) it is the first field of the difficulty, which stays the floor whatever ban
// says. Only a hero standing in town gets the lower floor: the way there is the town waypoint (travelTo, wpActTown), and
// a hero already in the field of the later act has no route west. U: that trip is not run live.
func (r *Runner) starveStepEx(s *d2.Snapshot, diff string, ban map[int]bool) (int, bool) {
	act := s.Player.Act + 1
	var first, lowest int
	for _, st := range r.d.Plan.stepsFor(diff, planClass(s.Player.Class)) {
		if r.d.Plan.IsTown(st.Area) {
			continue
		}
		if lowest == 0 {
			lowest = st.Area
		}
		if r.d.Plan.Act(st.Area) == act {
			first = st.Area
			break
		}
	}
	if first == 0 || ban[first] && r.d.Plan.IsTown(s.Player.Area) {
		first = lowest
	}
	if first == 0 || r.loop.cleared[first] || r.banned(first) {
		return 0, false
	}
	if a, ok := r.homeBandArea(s, diff, first, ban); ok {
		return a, true
	}
	return first, true
}

// homeReach is the set of areas a character without a town portal can leave for town: the first field (a short walk)
// and every area whose waypoint is active (the bot takes it home, "no town portal: taking the waypoint to town").
func (r *Runner) homeReach(s *d2.Snapshot, first int) map[int]bool {
	reach := map[int]bool{first: true}
	if r.leanHero(s) {
		// no portal, few potions: the waypoint walk home crosses crowds (povertyfarm.json noPortalLean), so only the first field is reachable
		return reach
	}
	if wps, _ := r.activeWaypoints(s); wps != nil {
		for a := range wps {
			reach[a] = true
		}
	}
	return reach
}

// homeBandArea picks the plan area of the character's own level among the areas it can leave without a portal. A clvl 14
// hero was sent to Blood Moor (0.6 xp and 0.26 gold per kill) because the first field was the only option (sellskip,
// docs/sellskip.md). ok is false when the band holds nothing reachable (the caller keeps the first field).
func (r *Runner) homeBandArea(s *d2.Snapshot, diff string, first int, ban map[int]bool) (int, bool) {
	if r.kitGateActive(s) {
		return 0, false // the early kit gate keeps the walk home short: first field only
	}
	reach := r.homeReach(s, first)
	ex := map[int]bool{}
	for _, st := range r.allPlanSteps(diff) {
		if !reach[st.Area] || ban[st.Area] || r.loop.cleared[st.Area] || r.banned(st.Area) {
			ex[st.Area] = true
		}
	}
	r.guardedAreas(s, ex)
	t := r.e.Tune.Bot
	st, ok := r.d.Plan.Pick(diff, s.Player.Level, PickOptions{Margin: t.LevelMargin, Slack: t.LeaveSlack, Acts: r.allowedActs(s), Exclude: ex, FullKit: r.fullKit(s), Hero: farmHero(s), Gate: r.gateReading(s), Melee: MeleeTank(s.Player.Class), Class: planClass(s.Player.Class), Merc: mercUp()})
	if !ok || st.Area == first {
		return 0, false
	}
	return st.Area, true
}

// povertySetter is the part of a Fighter that takes the poverty verdict (combat.Fighter.SetPoverty).
type povertySetter interface {
	SetPoverty(poor bool, maxPackDanger int)
}

// pushPoverty hands the verdict to the fighter so its engage decision can skip packs a potion-less character cannot
// afford to fight (resource.PreEngage).
func (r *Runner) pushPoverty(poor bool, maxPackDanger int) {
	if ps, ok := r.d.Fighter.(povertySetter); ok {
		ps.SetPoverty(poor, maxPackDanger)
	}
}

// MercTown is the optional part of the Townsman that hires mercenaries (adapter over town.Hirer; the
// policy for what to hire is town.HirePolicy). Without it the merc chore never runs.
type MercTown interface {
	// HireMerc hires per town.HirePolicy for the snapshot's difficulty, gold and merc; (false, nil) means the policy
	// declined or the hire dialog is unverified.
	HireMerc(ctx context.Context, s *d2.Snapshot) (bool, error)
}

// BeltFiller is the optional part of the Townsman that moves potions from the pack to the belt (town.FillBelt). The
// runner calls it in the field between fights and in town, so a pack full of potions never shows as a thin belt.
type BeltFiller interface {
	NeedsBeltFill(s *d2.Snapshot) bool
	FillBelt(ctx context.Context) (moved int, err error)
}

// beltRefillGap says which potion kinds the belt is short of while the pack holds them: healing (belt healing and
// rejuvenation under the kit minimum, pack healing present) and mana (belt mana under the kit minimum, pack mana
// present). Pure, from the counts only, so every class and build runs it (the minimums come from the kit read).
func (r *Runner) beltRefillGap(s *d2.Snapshot) (hp, mp bool) {
	c, known := r.supplyCount(s)
	if !known {
		return false, false
	}
	k, ok := r.kitRead(s)
	if !ok {
		return false, false
	}
	hp = c.Belt[supply.HP]+c.Belt[supply.RV] < max(k.minHP, 1) && c.Pack[supply.HP]+c.Pack[supply.RV] > 0
	mp = k.minMP > 0 && c.Belt[supply.MP] < k.minMP && c.Pack[supply.MP] > 0
	return hp, mp
}

// packIsStock says whether pack potions count as stock for the road guard and the kit gate. They do not while the belt
// could still take them: a potion in the pack cannot be drunk in a fight (only the belt hotkeys can), so a hero with a
// full pack and a thin belt first refills (beltFillStep, or the belt chore of the next town visit) and then passes. They
// count when the belt has no room for them or when the last fill attempt moved nothing (a stuck fill must not hold the
// road shut forever). Safe to call from the guard goroutine.
func (r *Runner) packIsStock(s *d2.Snapshot) bool {
	bf, ok := r.d.Town.(BeltFiller)
	if !ok || s == nil || s.Inventory == nil || r.loop.beltFillStuck.Load() {
		return true
	}
	return !bf.NeedsBeltFill(s)
}

// beltFillStep fills the belt from the pack when no hostile is near and the pack holds potions the belt has room for
// (the field belt refill, card beltrefill). It reports whether it acted (the caller then takes a fresh snapshot).
func (r *Runner) beltFillStep(ctx context.Context, s *d2.Snapshot) bool {
	rt := r.e.Tune.Resource
	bf, ok := r.d.Town.(BeltFiller)
	if !ok || rt.BeltRefillSec <= 0 || s.Inventory == nil || r.e.Clock.Now().Before(r.loop.beltFillNext) || !bf.NeedsBeltFill(s) {
		return false
	}
	// The calm radius is the sweep radius (30 subtiles), which a crowded level such as the Barracks never clears: a belt
	// with no healing potion and a pack full of them then stayed empty until the hero chickened (V live, scenario
	// act1.tools.malus: belt hp=0, six potions in the pack). With the belt short of a kind the pack has, the gate shrinks to
	// resource.beltRefillRadius: nothing within easy reach of the hero.
	radius := r.e.Tune.Bot.ClearRadius
	hpGap, mpGap := r.beltRefillGap(s)
	if hpGap || mpGap {
		radius = min(radius, rt.BeltRefillRadius)
	}
	if r.hostileNear(s, radius) > 0 {
		return false
	}
	r.loop.beltFillNext = r.e.Clock.Now().Add(time.Duration(rt.BeltRefillSec) * time.Second)
	before, _ := r.supplyCount(s)
	n, err := bf.FillBelt(ctx)
	r.loop.beltFillStuck.Store(n == 0 && err == nil)
	r.e.Log.Info("belt fill", "moved", n, "inTown", s.Player.InTown(), "err", err)
	if n > 0 {
		r.e.Log.Info(fmt.Sprintf("belt refill: moved %d potions from the pack, healing gap %v, mana gap %v, belt hp %d mp %d before", n, hpGap, mpGap, before.Belt[supply.HP], before.Belt[supply.MP]))
	}
	return n > 0
}

// areaLutGholein is the Act 2 town (V levels.tsv id 40).
const areaLutGholein = 40

// mercGoneAfter is how long a known merc must stay out of the unit table in town before it counts as dead: a living
// merc follows through a portal a moment after the player.
const mercGoneAfter = 8 * time.Second

// mercState is the sticky merc memory. Guarded by mu: the guard goroutine reads resInput too.
type mercState struct {
	mu        sync.Mutex
	known     bool      // a merc was seen or hired this run (a dead one may vanish from the unit table, U)
	goneSince time.Time // known merc first missing in town, zero while present or in the field
	next      time.Time // earliest next chore attempt
}

// observe records what the snapshot shows and returns the sticky known flag.
func (m *mercState) observe(mc d2.Merc, inTown bool, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mc.Present {
		m.known = true
	}
	if mc.Present || !inTown {
		m.goneSince = time.Time{}
	} else if m.goneSince.IsZero() {
		m.goneSince = now
	}
	return m.known
}

// mercWanted says what the merc chore would do now: "hire", "revive" or "" (nothing). Pure apart from the clock; with the
// ladder installed the legacy verdict is put to point t2.mercenary (askMerc) after the merc lock is released.
func (r *Runner) mercWanted(s *d2.Snapshot) string {
	what := r.mercLegacy(s)
	if what == "" {
		return ""
	}
	merc := "none"
	if what == "revive" {
		merc = "dead"
	}
	if !r.askMerc(s, merc) {
		return ""
	}
	return what
}

// mercLegacy is the legacy merc verdict, under the merc lock.
func (r *Runner) mercLegacy(s *d2.Snapshot) string {
	if _, ok := r.d.Town.(MercTown); !ok || s.Player == nil || !s.Player.InTown() || r.mercNoHire() { // the legacy chore only hires
		return ""
	}
	t := r.e.Tune.Bot
	now := r.e.Clock.Now()
	m := &r.merc
	m.mu.Lock()
	defer m.mu.Unlock()
	if now.Before(m.next) {
		return ""
	}
	mc := d2.FindMerc(s)
	if mc.Present {
		m.known = true
	}
	gone := !mc.Present && !m.goneSince.IsZero() && now.Sub(m.goneSince) >= mercGoneAfter
	if !m.known {
		if gone && s.Player.Area == areaLutGholein && s.Player.Gold >= mercHireGate(t.MercHireMinGold, s.Player) {
			return "hire"
		}
		return ""
	}
	// A dead known merc: reviving is the d2dmerc wire's job (cmd/d2bot/mercwire.go); the legacy chore only hires.
	return ""
}

// askMerc is point t2.mercenary (docs/t0-slice.md), asked only where the legacy gate already says hire or revive: the
// gate is the answer until the ladder, when installed, learns a rule; a learned wait postpones the action (the chore
// asks again after its retry pause), a learned hire never creates one the gold or the town does not allow. merc is the
// key's state: none (never seen) or dead.
func (r *Runner) askMerc(s *d2.Snapshot, merc string) bool {
	l := ladder.Active()
	if l == nil {
		return true
	}
	in := r.resInput(s)
	kit := ladder.KitFor(in.HasTP, in.Belt.HP+in.Belt.RV+in.Belt.PackHP+in.Belt.PackRV)
	hire, err := l.MercHire(ladder.HeroFrom(s.Player), merc, kit, true)
	if err != nil {
		l.Fault(err)
		return true
	}
	return hire
}

// mercChore runs the wanted merc action once and backs off MercRetryMin minutes whatever the outcome.
func (r *Runner) mercChore(ctx context.Context, s *d2.Snapshot) {
	// A town trip walks the hero out again in one action, so claimStep (runGoal) never sees its visit: claim the free Rogue
	// here, in the Rogue Encampment, on the first visit after the quest word allows it.
	r.mu.Lock()
	gen := r.gen
	r.mu.Unlock()
	r.rogueClaimStep(ctx, s, control{gen: gen})
	what := r.mercWanted(s)
	if what == "" {
		return
	}
	mt := r.d.Town.(MercTown)
	r.merc.mu.Lock()
	r.merc.next = r.e.Clock.Now().Add(time.Duration(r.e.Tune.Bot.MercRetryMin) * time.Minute)
	r.merc.mu.Unlock()
	var ok bool
	var err error
	if what == "hire" {
		ok, err = mt.HireMerc(ctx, s)
		if ok {
			r.merc.mu.Lock()
			r.merc.known = true
			r.merc.mu.Unlock()
		}
	}
	r.e.Log.Info("merc chore", "what", what, "done", ok, "err", err)
}

// buildName is the leveler table of the character for logs: the configured one, else the class default.
func (r *Runner) buildName(p *d2.Player) string {
	if b := leveler.ResolveBuild(r.cfg.LevelerBuild, p.Class.String()); b != "" {
		return b
	}
	if b := leveler.SelectBuild(p.Class.String(), p.Level, leveler.OwnedSkills(r.e.Data, p)); b != "" {
		return b
	}
	return "-"
}

// portalClasses adapts the bot's catalog for combat.PortalSource: a Town Portal item is a portal, the tome is the one
// named "Tome". combat's own picker and this kit check then agree on what is a usable portal.
type portalClasses struct{ Catalog }

func (c portalClasses) Item(class int) combat.ItemClass {
	m, ok := c.Catalog.Item(class)
	if !ok || !strings.Contains(m.Name, "Town Portal") {
		return combat.ItemClass{}
	}
	return combat.ItemClass{Portal: true, Tome: strings.Contains(m.Name, "Tome")}
}

// hasPortalSource is true when the pack holds a scroll or a tome with charges. An empty tome is not a portal source
// (F5: it used to count, so the kit gate and trip logic believed a portal existed).
func (r *Runner) hasPortalSource(s *d2.Snapshot) bool {
	if r.d.Catalog == nil {
		return false
	}
	var st combat.Stats
	if r.e.Read != nil {
		st = r.e.Read.UnitStats
	}
	cat := portalClasses{r.d.Catalog}
	src := combat.PortalSource(s, cat, st)
	r.dumpTP(s, src != nil, cat, st, src)
	v, ev := r.loop.tpSeen.look(src != nil, r.e.Clock.Now())
	if ev.kind != "" && r.e.Log != nil {
		r.e.Log.Info("tp-debounce-"+ev.kind, "verdict", v, "raw", src != nil, "looks", ev.looks, "held_s", int(ev.held.Seconds()))
	}
	return v
}

// mercReserve is the gold a visit keeps back from optional shop buys: the revive price of a dead merc (merc.ReviveCost of
// the merc's level, else of the level a hire offers at clvl-5, which matched the quoted 600 at clvl 14) plus the boss kit
// reserve while the Andariel kit is shopped (bossKitReserve, card bosskitbudget). The shop honours it for optional buys
// only (town.mercReserve).
func (r *Runner) mercReserve(s *d2.Snapshot) int {
	return r.reviveReserve(s) + r.bossKitReserve(s)
}

// reviveReserve is the merc part: 0 when the merc is alive, unlisted or the knob is off.
func (r *Runner) reviveReserve(s *d2.Snapshot) int {
	if r.e.Tune.Town.MercReserve == 0 || s == nil || s.Player == nil {
		return 0
	}
	mc := d2.FindMerc(s)
	if !mc.Present || mc.Alive {
		return 0
	}
	lvl := mc.Level
	if lvl <= 0 {
		lvl = merc.OfferedLevel(s.Player.Level, 0)
	}
	return merc.ReviveCost(lvl)
}

// mercHireGate is the Act 2 purse the legacy hire chore waits for: the larger of the knob (a floor) and the dearest
// Desert Mercenary row at the hero's level and difficulty (the flat 400 was short from clvl 12).
func mercHireGate(knob int, p *d2.Player) int {
	_, hi, err := plandata.HirePriceRange(2, difficultyName(p.Difficulty), p.Level)
	if err != nil {
		return 1 << 30
	}
	return max(knob, hi)
}

// drinkBuildKey is what buildName reads: the table choice changes only with these.
type drinkBuildKey struct {
	cfg        string
	class      d2.Class
	level, pts int
}

var drinkCombatBuild sync.Map // drinkBuildKey -> combat.Build (the sites run every tick; LoadBuild parses a table)

// combatBuildOf is the combat profile id of the character, resolved as cmd/d2bot planForClass does: the table's
// combat key, else the class name for a class without a table.
func (r *Runner) combatBuildOf(p *d2.Player) (combat.Build, error) {
	k := drinkBuildKey{cfg: r.cfg.LevelerBuild, class: p.Class, level: p.Level}
	for _, s := range p.Skills {
		k.pts += s.Level
	}
	if v, ok := drinkCombatBuild.Load(k); ok {
		return v.(combat.Build), nil
	}
	b := combat.Build(strings.ToLower(p.Class.String()))
	if lb := r.buildName(p); lb != "-" {
		bd, err := leveler.LoadBuild(lb, "")
		if err != nil {
			return "", err
		}
		b = combat.Build(bd.Combat)
	}
	drinkCombatBuild.Store(k, b)
	return b, nil
}

var drinkErrLogged sync.Map // error text -> true: one log line per distinct failure, the sites run every tick

// drinkLines is the drink lines the Runner's sites read (card sldrink-one-bot): the Fighter's resolver over the knobs
// (combat.ResolveDrink), so a profile's drink row moves the Runner with the Fighter. With no hero, no class table or an
// unknown class or build the knobs stand, as before the row existed, and the failure is logged once.
func (r *Runner) drinkLines(p *d2.Player) combat.DrinkLines {
	base := r.e.Tune.Combat
	knobs := combat.DrinkLines{Life: base.DrinkLifePct, Rejuv: base.DrinkRejuvPct, Mana: base.DrinkManaPct, Chicken: base.ChickenPct, ChickenHell: base.ChickenHellPct}
	if p == nil {
		return knobs
	}
	b, err := r.combatBuildOf(p)
	if err == nil {
		var dl combat.DrinkLines
		if dl, err = combat.ResolveDrink(p.Class, b, base); err == nil {
			return dl
		}
	}
	if _, seen := drinkErrLogged.LoadOrStore(err.Error(), true); !seen && r.e.Log != nil {
		r.e.Log.Warn("drink lines: no profile row, the knobs stand", "err", err)
	}
	return knobs
}

// resTuning is resource.FromEnv with the drink lines of the hero's profile (drinkLines).
func (r *Runner) resTuning(p *d2.Player) resource.Tuning {
	rt := resource.FromEnv(*r.e.Tune)
	dl := r.drinkLines(p)
	rt.DrinkLifePct, rt.DrinkRejuvPct, rt.DrinkManaPct, rt.ChickenPct, rt.ChickenHell = dl.Life, dl.Rejuv, dl.Mana, dl.Chicken, dl.ChickenHell
	return rt
}

// snapTuning is resTuning for a snapshot that may carry no player.
func (r *Runner) snapTuning(s *d2.Snapshot) resource.Tuning {
	if s == nil {
		return r.resTuning(nil)
	}
	return r.resTuning(s.Player)
}

// noteChurnHeld logs the field hold once per latch (povchurn).
func (r *Runner) noteChurnHeld(s *d2.Snapshot) {
	r.obMu.Lock()
	first := !r.ob.churnLogged
	r.ob.churnLogged = true
	at := r.ob.townLatchAt
	r.obMu.Unlock()
	if first {
		r.e.Log.Info("town trip held: the last visit was futile", "gold", s.Player.Gold, "since", at.Format(time.TimeOnly))
	}
}
