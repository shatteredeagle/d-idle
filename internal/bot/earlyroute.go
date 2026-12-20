package bot

import (
	"fmt"
	"sync"
	"time"

	"d2lod-bot/internal/admit"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/quest"
	"d2lod-bot/internal/task"
)

// The early route guard (user request 2026-11-25): a quest walk through the Underground Passage to the Dark Wood killed a clvl 4
// Paladin on the Questy bed (no potions, Vile Hunters at monster level 6 to 7). The legs and their floors are data
// (internal/plandata/admission.json, roads): below the level of its class family or short of the kit a hero does not enter them, and the
// level plan farms elsewhere meanwhile. The owner's try anyway overrides, like the other route guards.

type earlyRoute struct {
	Name     string          `json:"name"`
	Areas    []int           `json:"areas"`
	MinLevel map[string]int  `json:"minLevel"`
	MinLife  map[string]int  `json:"minLife"` // max life by class family; 0 = no rule
	NeedMerc map[string]bool `json:"needMerc"`
	Kit      struct {
		Healing int `json:"healing"`
		Portal  int `json:"portal"`
	} `json:"kit"`
}

type questWalkRule struct {
	FromLevel  int `json:"fromLevel"`
	BelowLevel int `json:"belowLevel"`
	Healing    int `json:"healing"`
	Portal     int `json:"portal"`
}

var (
	earlyWalk   questWalkRule
	earlyOnce   sync.Once
	earlyRoutes []earlyRoute
	earlyErr    error
)

func loadEarlyRoutes() ([]earlyRoute, error) {
	earlyOnce.Do(func() {
		rows, err := admit.Load()
		if err != nil {
			earlyErr = err
			return
		}
		for _, rd := range rows.Roads {
			er := earlyRoute{Name: rd.ID, Areas: rd.Areas, MinLevel: rd.MinLevel, MinLife: rd.MinMaxLife, NeedMerc: rd.NeedMerc}
			er.Kit.Healing, er.Kit.Portal = rd.Kit.Healing, rd.Kit.Portal
			earlyRoutes = append(earlyRoutes, er)
		}
		w := rows.QuestWalk
		earlyWalk = questWalkRule{FromLevel: w.FromLevel, BelowLevel: w.BelowLevel, Healing: w.Healing, Portal: w.Portal}
	})
	return earlyRoutes, earlyErr
}

// earlyRoutesAt lists every route that holds area a, in file order. An area may be on two roads (Duriel's Lair is on
// the tombs road and has its own row with the caster life floor): all of them are asked, as admit.MayEnter does.
func earlyRoutesAt(a int) []earlyRoute {
	rs, _ := loadEarlyRoutes()
	var out []earlyRoute
	for _, r := range rs {
		for _, x := range r.Areas {
			if x == a {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// earlyRouteWhy says why area a is closed to the hero now ("" = open). Normal difficulty only.
func (r *Runner) earlyRouteWhy(s *d2.Snapshot, a int) string {
	why, _ := r.earlyRouteCheck(s, a)
	return why
}

// earlyRouteCheck is earlyRouteWhy that also says whether only the kit is missing (a chores trip fixes it).
func (r *Runner) earlyRouteCheck(s *d2.Snapshot, a int) (why string, kitOnly bool) {
	if r.corpseRun.Load() {
		return "", false // a corpse run is exempt: the corpse is worth more than the kit rule (Questy 2026-11-26: skipped for 1 potion, then lost)
	}
	rts := earlyRoutesAt(a)
	if len(rts) == 0 || s == nil || s.Player == nil || r.e.Tune.Route.EarlyRoute == 0 || s.Player.Difficulty != d2.Normal || task.TryActive() {
		return "", false
	}
	family := "melee"
	if s.Player.Class.Caster() {
		family = "caster"
	}
	in := r.resInput(s)
	mercAlive, mercKnown := r.mercFact(s)
	for _, rt := range rts {
		if r.e.Tune.Route.RoadFloorsOff != 0 {
			break
		}
		if min := rt.MinLevel[family]; min > 0 && s.Player.Level < min {
			return fmt.Sprintf("level %d needed for the %s road (clvl %d)", min, rt.Name, s.Player.Level), false
		}
		if min := rt.MinLife[family]; min > 0 && s.Player.MaxLife > 0 && s.Player.MaxLife < min {
			return fmt.Sprintf("life %d needed for the %s road (max life %d)", min, rt.Name, s.Player.MaxLife), false
		}
		if rt.NeedMerc[family] && mercKnown && !mercAlive {
			return "no living merc for the " + rt.Name + " road", false
		}
	}
	// Every row's level and life before any row's kit: "kit" sends the hero on a trip, and a later row of the same area
	// must not refuse it for life afterwards (review 11 N8: Duriel's Lair, tombs kit before the caster life floor).
	for _, rt := range rts {
		if onRoad(rt, s.Player.Area) {
			// The kit is an entry rule: a hero already inside passed it and goes on with a kit that thinned, like the route
			// guard. The fix (a chores trip) needs the portal that is missing, so the refusal parked the chunk and left the
			// hero idle in the lair (V lab night 2026-11-28, drill.act2.shaft.stepexec: "no town portal for the
			// act2_maggot_lair road" in Maggot Lair Level 1, parked after 3 tries, then "Waiting for a fresh game").
			// Not for the road's boss or chest level (a quest handler row works there, review 14 H3): it keeps the
			// potion half; without a portal the refusal is a hold, not a trip (admit.MayEnter has the same rule).
			if n := healingOf(in); a != s.Player.Area && quest.ObjectiveAreas()[a] && n < rt.Kit.Healing {
				return fmt.Sprintf("%d healing potions < %d for the %s road's objective level", n, rt.Kit.Healing, rt.Name), in.HasTP
			}
			continue
		}
		if n := healingOf(in); n < rt.Kit.Healing {
			return fmt.Sprintf("%d healing potions < %d for the %s road", n, rt.Kit.Healing, rt.Name), true
		}
		if rt.Kit.Portal > 0 && !in.HasTP {
			if r.brokeRouteWaived(s, in.HasTP) {
				continue
			}
			return "no town portal for the " + rt.Name + " road", true
		}
	}
	return "", false
}

// objectiveKitTrip is the way out of the hold above (review 15 H3): a hero on a road, short of the road's potions and
// with no portal, is refused at the boss or chest level and nothing else moved it, so it could stand in the approach
// level for ever. The refusal now makes a town trip due; with no scroll the trip is the walk home (Town.ToTown).
// U live: the walk home from a deep dungeon level is not shown; a failed walk is paced by the trip cooldown.
func (r *Runner) objectiveKitTrip(s *d2.Snapshot) (why string, ok bool) {
	if s == nil || s.Player == nil || s.Player.InTown() || quest.ObjectiveAreas()[s.Player.Area] {
		return "", false // inside the objective level the trip rules decide alone
	}
	in := r.resInput(s)
	if in.HasTP {
		return "", false // with a portal the refusal is kit-only and the task layer inserts the trip
	}
	rs, _ := loadEarlyRoutes()
	for _, rt := range rs {
		if !onRoad(rt, s.Player.Area) || healingOf(in) >= rt.Kit.Healing {
			continue
		}
		for _, a := range rt.Areas {
			if a == s.Player.Area || !quest.ObjectiveAreas()[a] {
				continue
			}
			if w, kit := r.earlyRouteCheck(s, a); w != "" && !kit {
				return "objective level refused with no portal (" + w + "): walking home to restock", true
			}
		}
	}
	return "", false
}

func onRoad(rt earlyRoute, area int) bool {
	for _, a := range rt.Areas {
		if a == area {
			return true
		}
	}
	return false
}

// brokeStall is the clock of route.brokeWaiveMin (task brokeroute, GA6188: clvl 20 for 30 virtual hours, gold 10, 656 blocked
// leveling steps; the scrolls it did buy were 48 percent of all gold spent).
type brokeStall struct {
	since   time.Time // first time the guard held the broke hero; zero = not running
	canPay  time.Time // since when gold plus stash covers the scroll; zero = broke now
	logKey  string
	logTime time.Time
}

// brokePayGrace is how long gold plus stash must cover a scroll before the clock resets: a flicker across the price (a sale,
// a potion bought) is not "can pay" (RB6186: the clock restarted again and again, 60 virtual minutes without a waiver).
const brokePayGrace = 5 * time.Minute

// brokeLogEvery spaces the repeat of the same verdict in the log (the guard is asked every poll).
const brokeLogEvery = 10 * time.Minute

// brokeRouteWaived reports whether the road kit gives way for a hero that cannot pay: route.brokeWaiveMin is above 0, the
// hero has no scroll, gold plus stash is below the scroll price (resource.kitTPGold) and the guard has held it for that many
// virtual minutes. It covers the portal part of the kit only (earlyRouteCheck): not the potions, the level floor or the road's life
// floor (card brokefarm; RK6186 admitted 138 max life heroes to the Catacombs on the old life waiver). The
// clock ignores clvl moves (a broke hero that levels is still held: RB6186 reset it at every level) and a gold flicker; it
// resets only when the hero has a scroll or has been able to pay for brokePayGrace, so a hero that can pay is still sent to
// town for the scroll.
func (r *Runner) brokeRouteWaived(s *d2.Snapshot, hasTP bool) bool {
	min := r.e.Tune.Route.BrokeWaiveMin
	if min <= 0 || s == nil || s.Player == nil {
		return false
	}
	p := s.Player
	now := r.e.Clock.Now()
	r.obMu.Lock()
	defer r.obMu.Unlock()
	st := &r.brokeStall
	gold := p.Gold + p.StashGold
	price := r.e.Tune.Resource.KitTPGold
	switch {
	case hasTP:
		st.since, st.canPay = time.Time{}, time.Time{}
		return false
	case gold >= price:
		if st.canPay.IsZero() {
			st.canPay = now
		}
		if now.Sub(st.canPay) < brokePayGrace {
			// flicker: the clock keeps its start but the waiver is not granted while the hero could pay
			r.brokeLog(now, "refuse", "can pay", "gold", gold, "kitTPGold", price)
			return false
		}
		st.since = time.Time{}
		r.brokeLog(now, "refuse", "can pay", "gold", gold, "kitTPGold", price)
		return false
	}
	st.canPay = time.Time{}
	if st.since.IsZero() {
		st.since = now
	}
	held := now.Sub(st.since)
	if held < time.Duration(min)*time.Minute {
		r.brokeLog(now, "refuse", "clock", "heldMin", int(held/time.Minute), "waiveMin", min, "gold", gold, "clvl", p.Level)
		return false
	}
	r.brokeLog(now, "fire", "broke and held", "heldMin", int(held/time.Minute), "waiveMin", min, "gold", gold, "kitTPGold", price, "clvl", p.Level)
	return true
}

// brokeWaivedNow is the waiver's state without its side effects (brokeRouteWaived logs and moves the clock): the knob is on, the
// hero has no scroll and cannot pay for one, and the stall clock has run the waive delay.
func (r *Runner) brokeWaivedNow(s *d2.Snapshot, hasTP bool) bool {
	min := r.e.Tune.Route.BrokeWaiveMin
	if min <= 0 || hasTP || s == nil || s.Player == nil {
		return false
	}
	r.obMu.Lock()
	defer r.obMu.Unlock()
	st := r.brokeStall
	return !st.since.IsZero() && st.canPay.IsZero() && r.e.Clock.Now().Sub(st.since) >= time.Duration(min)*time.Minute &&
		s.Player.Gold+s.Player.StashGold < r.e.Tune.Resource.KitTPGold
}

// brokeLog writes one line per change of verdict or reason and then one per brokeLogEvery (guarded by obMu).
func (r *Runner) brokeLog(now time.Time, verdict, reason string, kv ...any) {
	st := &r.brokeStall
	key := verdict + "/" + reason
	if key == st.logKey && now.Sub(st.logTime) < brokeLogEvery {
		return
	}
	st.logKey, st.logTime = key, now
	if r.e.Log != nil {
		r.e.Log.Info("route waive "+verdict, append([]any{"reason", reason}, kv...)...)
	}
}
