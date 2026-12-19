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
	Name     string         `json:"name"`
	Areas    []int          `json:"areas"`
	MinLevel map[string]int `json:"minLevel"`
	MinLife  map[string]int `json:"minLife"` // max life by class family; 0 = no rule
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
			er := earlyRoute{Name: rd.ID, Areas: rd.Areas, MinLevel: rd.MinLevel, MinLife: rd.MinMaxLife}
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

// brokeRouteWaiveMin is the number of virtual minutes the route guard may hold a hero at one clvl, for the missing portal
// scroll alone, before it gives way to a hero who cannot pay a scroll (task brokeroute, GA6188: clvl 20 for 30 virtual hours,
// gold 10, 656 blocked leveling steps and 1840 refusals; the only leveling area sat behind the portal rule, and the scrolls
// that did get bought, 811 at 90 to 100 gold, were 48 percent of all gold spent). 0 = off, today's refusal: a dark seam until
// its knob row exists (report of the task: route.brokeWaiveMin).
var brokeRouteWaiveMin = 0

// brokeStall is when the guard first refused this hero for a missing scroll it cannot buy, at which clvl.
type brokeStall struct {
	level int
	since time.Time
}

var (
	brokeMu     sync.Mutex
	brokeStalls = map[*Runner]brokeStall{}
)

// brokeRouteWaived reports whether the "no town portal" refusal gives way: the waiver is on, the hero has no scroll, gold plus
// stash is below the scroll price (resource.kitTPGold) and the guard has held it at this clvl for brokeRouteWaiveMin virtual
// minutes. Any other state resets the clock, so a hero that can pay is sent to town for the scroll, as before.
func (r *Runner) brokeRouteWaived(s *d2.Snapshot, hasTP bool) bool {
	if brokeRouteWaiveMin <= 0 || hasTP || s == nil || s.Player == nil {
		return false
	}
	p := s.Player
	brokeMu.Lock()
	defer brokeMu.Unlock()
	if p.Gold+p.StashGold >= r.e.Tune.Resource.KitTPGold {
		delete(brokeStalls, r)
		return false
	}
	now := r.e.Clock.Now()
	st, ok := brokeStalls[r]
	if !ok || st.level != p.Level {
		brokeStalls[r] = brokeStall{level: p.Level, since: now}
		return false
	}
	return now.Sub(st.since) >= time.Duration(brokeRouteWaiveMin)*time.Minute
}
