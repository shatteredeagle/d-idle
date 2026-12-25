package bot

import (
	"fmt"
	"sync"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// kitRelax is the self-heal of the road kit (knob route.kitRelaxMin, card potionloop2): the game time since the hero
// first held fewer healing potions than the road floor. It restarts whenever the hero holds the floor again (a shop
// visit that reached it), so it only runs out while the floor stays out of reach: the shop cannot fill it (gold, the
// carry limit) or every visit is drunk away before the road is walked. Then the road guards forgive one more potion,
// the boss gate stays strict.
type kitRelax struct {
	mu     sync.Mutex
	since  time.Time // zero = the floor is held
	logged bool
}

// relaxKit sets w.KitPlan.Relax from the clock above. Both World builders call it through fillKit, so it reads the
// healing count the guards compare. It never relaxes a floor of one potion.
func (r *Runner) relaxKit(w *task.World, s *d2.Snapshot) {
	k := w.KitPlan
	limit := time.Duration(r.e.Tune.Route.KitRelaxMin) * time.Minute
	if k == nil || limit <= 0 || r.beltTrigger(s) { // beltTrigger on: the trip reads a healing potion, not the plan floor, so nothing would read Relax
		return
	}
	floor := task.KitHealingFloor(*w)
	now := r.e.Clock.Now()
	kr := &r.kitRelax
	kr.mu.Lock()
	defer kr.mu.Unlock()
	if w.Potions >= floor {
		kr.since, kr.logged = time.Time{}, false
		return
	}
	if kr.since.IsZero() {
		kr.since = now
		return
	}
	if now.Sub(kr.since) < limit || floor <= 1 {
		return
	}
	k.Relax = 1
	if !kr.logged {
		kr.logged = true
		r.e.Log.Info(fmt.Sprintf("route guard: kit self-heal: %d healing potions < %d for %d game minutes, the road floor is now %d",
			w.Potions, floor, int(now.Sub(kr.since)/time.Minute), task.KitHealingFloor(*w)))
	}
}
