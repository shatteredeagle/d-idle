package bot

import (
	"fmt"
	"sync"
	"time"

	"d2lod-bot/internal/admit"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Wiring of internal/admit (card admit1, graduated by card admissiongrad). The function decides the four entry rows (early road,
// poverty, kit floor, lean) at areaGuardWhy and the quest-walk kit at the town exit (fillEarly); the last refusal goes to
// `ops status --why`. Providers that are not rows (route guard, Barracks, tower, boss floors) are untouched: areaGuardWhy asks them first.

// AdmissionExplain is the admission line of `ops status --why`: the last refusal of the function.
type AdmissionExplain struct {
	Mode string    `json:"mode"`           // always "control"; kept so older readers of the line keep working
	Last string    `json:"last,omitempty"` // area, purpose and the words of the last refusal
	Row  string    `json:"row,omitempty"`
	Need string    `json:"need,omitempty"`
	Wake string    `json:"wake,omitempty"`
	Seen time.Time `json:"seen,omitempty"`
}

type admitState struct {
	mu sync.Mutex
	st AdmissionExplain
}

// admitView fills the function's View from the snapshot and the knobs. EarlyRoute 0 turns every row off, as it does for the old judges.
func (r *Runner) admitView(s *d2.Snapshot) admit.View {
	p := s.Player
	in := r.resInput(s)
	fields := r.fieldsOfAct(s)
	// The waiver is asked once (it logs and moves the stall clock) and, as before, not at all for a hero with a real scroll.
	waived := !in.HasTP && r.brokeRouteWaived(s, in.HasTP)
	v := admit.View{
		Archetype: "melee",
		Normal:    p.Difficulty == d2.Normal && r.e.Tune.Route.EarlyRoute != 0,
		Level:     p.Level, Life: p.Life, MaxLife: p.MaxLife,
		Healing: healingOf(in), HasTP: in.HasTP || waived, Gold: p.Gold,
		InTown: p.InTown(), Area: p.Area, Fields: fields,
		Try:          task.TryActive(),
		BeltTrigger:  r.e.Tune.Town.BeltTrigger > 0,
		NoRoadFloors: r.e.Tune.Route.RoadFloorsOff != 0,
		IsTown:       r.d.Plan.IsTown,
		MLvl:         func(a int) int { return r.areaMLvl(a, p.Difficulty) },
		PotionGold:   r.e.Tune.Resource.KitPotionGold, TPGold: r.e.Tune.Resource.KitTPGold,
	}
	if p.Class.Caster() {
		v.Archetype = "caster"
	}
	v.MercAlive, v.MercKnown = r.mercFact(s)
	if len(fields) > 0 {
		v.FirstField = fields[0]
	}
	return v
}

// mercFact says whether the hero has a living merc: a merc unit in the snapshot, else the merc state hook (the same two facts as
// guardWorld). known is false when neither says (the rows that need a merc then give no verdict).
func (r *Runner) mercFact(s *d2.Snapshot) (alive, known bool) {
	if d2.FindMerc(s).Alive {
		return true, true
	}
	if task.MercAlive != nil {
		return task.MercAlive()
	}
	return false, false
}

// admitEnter is the entry rows of areaGuardWhy: admit.MayEnter decides.
func (r *Runner) admitEnter(s *d2.Snapshot, a int) string {
	if s == nil || s.Player == nil {
		return ""
	}
	p := admit.Level
	if r.corpseRun.Load() {
		p = admit.CorpseRun
	}
	nv, err := admit.MayEnter(r.admitView(s), a, p)
	if err != nil {
		return "" // unreadable rows: no entry rule (the data check of internal/admit tests rows at build time)
	}
	r.admitNote(a, p, nv)
	return nv.Why
}

// admitLeave is the quest-walk kit at the town exit (questWalkCheck's rule). Only the quest-walk row is acted on: the lean life
// line at the exit is the function's alone and has no judge to act on yet.
func (r *Runner) admitLeave(s *d2.Snapshot) (why string, kitOnly bool) {
	if s == nil || s.Player == nil {
		return "", false
	}
	p := admit.QuestWalk
	if r.corpseRun.Load() {
		p = admit.CorpseRun
	}
	nv, err := admit.MayLeaveTown(r.admitView(s), p)
	if err != nil || nv.Row != "quest-walk" {
		return "", false
	}
	r.admitNote(0, p, nv)
	return nv.Why, nv.KitOnly
}

// admitNote keeps the last refusal for ops.
func (r *Runner) admitNote(a int, p admit.Purpose, nv admit.Verdict) {
	if !nv.Refused {
		return
	}
	x := &r.admit
	x.mu.Lock()
	defer x.mu.Unlock()
	x.st.Last = fmt.Sprintf("area %d %s: %s", a, p, nv.Why)
	x.st.Row, x.st.Need, x.st.Wake, x.st.Seen = nv.Row, nv.Need, nv.Wake, r.e.Clock.Now()
}

// admissionExplain is the admission line of Explain.
func (r *Runner) admissionExplain() AdmissionExplain {
	x := &r.admit
	x.mu.Lock()
	defer x.mu.Unlock()
	st := x.st
	st.Mode = "control"
	return st
}
