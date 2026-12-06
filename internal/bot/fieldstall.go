package bot

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"d2lod-bot/internal/d2"
)

// Field stall ladder (card wiring, the no-progress ladder idea of the Koolo and Kolbot supervisors). The rungs a hero
// that makes no campaign progress passes, in order of cost:
//
//	seconds   the navigator's stuck ladder (internal/nav: replan, step away, fight, portal), then nav_no_progress parking
//	          of the board step (navstall.go);
//	in town   townStall (townstall.go): drop the trip, then forget the game;
//	in field  THIS file: rungs of fieldstallrungs.json (after N virtual minutes without campaign progress, outside town):
//	          "town" walks home by portal so the town ladder takes over;
//	minutes   the campaign stall ladder (stall.go): fresh game after bot.stallWarnMin, exit after bot.stallExitMin more.
//
// Each rung is data (name, minutes) and each step logs one `field stall:` line with its cause. A rung fires once per stall
// window; progress or entering town starts the window again. UNVERIFIED live: whether a lab run reaches a rung.

//go:embed fieldstallrungs.json
var fieldStallJSON []byte

// FieldStallRung is one row of the table.
type FieldStallRung struct {
	Name     string `json:"name"`
	AfterMin int    `json:"afterMin"`
	What     string `json:"what"`
}

func loadFieldStallRungs() ([]FieldStallRung, error) {
	var t struct {
		Rungs []FieldStallRung `json:"rungs"`
	}
	if err := json.Unmarshal(fieldStallJSON, &t); err != nil {
		return nil, err
	}
	last := 0
	for i, r := range t.Rungs {
		if r.Name == "" || r.AfterMin <= 0 || r.AfterMin <= last || (r.Name != "town") {
			return nil, fmt.Errorf("bot: field stall rung %d %q: unknown name, or minutes not above the rung before", i, r.Name)
		}
		last = r.AfterMin
	}
	return t.Rungs, nil
}

// fieldRungDue is the rung to take now: the first rung after those already taken (taken) whose minutes the stall has
// reached; ok false when none is due.
func fieldRungDue(rungs []FieldStallRung, taken int, stalled time.Duration) (FieldStallRung, bool) {
	if taken < 0 || taken >= len(rungs) {
		return FieldStallRung{}, false
	}
	if r := rungs[taken]; stalled >= time.Duration(r.AfterMin)*time.Minute {
		return r, true
	}
	return FieldStallRung{}, false
}

// fieldStall runs the rungs outside town while a goal is active. It reports whether it spent the step.
func (r *Runner) fieldStall(ctx context.Context, s *d2.Snapshot, active bool, c control) bool {
	l := &r.loop
	if s == nil || !active || s.Player == nil || s.Player.InTown() || r.d.Town == nil {
		l.fieldStallTaken, l.fieldStallSeen = 0, time.Time{}
		return false
	}
	r.obMu.Lock()
	last := r.ob.campaignAt
	r.obMu.Unlock()
	if !last.Equal(l.fieldStallSeen) {
		l.fieldStallTaken, l.fieldStallSeen = 0, last // progress: the window starts again
		return false
	}
	rungs, err := loadFieldStallRungs()
	if err != nil {
		r.e.Log.Error("field stall: table invalid, ladder off", "err", err)
		return false
	}
	now := r.e.Clock.Now()
	rung, ok := fieldRungDue(rungs, l.fieldStallTaken, now.Sub(last))
	if !ok {
		return false
	}
	l.fieldStallTaken++
	r.e.Log.Warn(fmt.Sprintf("field stall: no progress for %d virtual min outside town, rung %q", int(now.Sub(last)/time.Minute), rung.Name),
		"state", string(r.stateNow()), "step", r.activityNow(), "area", s.Player.Area, "life", s.Player.Life,
		"lastProgress", last.Format(time.RFC3339), "what", rung.What)
	return r.do(ctx, c, StateResupplying, "Stalled: going home", sec(r.cfg.TownTimeoutSec), "field stall: go to town", r.d.Town.ToTown)
}
