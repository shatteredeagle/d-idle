package boss

import (
	"context"
	"fmt"
)

// The boss runner's life lines: retreat, escape (town portal or chicken), drink and the nearly-dead retreat veto.
// Moved verbatim from run.go (card dtmove-bosslife); no behaviour change.

// bossNearlyDead reports that the row's retreat is not worth taking: the boss is seen at under e.NoRetreatBossPct and the hero is
// still above the row's chicken line. A retreat resets nothing but the hero's potions and time, and a boss at 12 or 1 percent
// (seed 6102) is one or two hits from dead. The script's own drink, escape and chicken lines stay live.
func (r *runner) bossNearlyDead(e *Encounter, heroPct int) bool {
	if e.NoRetreatBossPct <= 0 || r.st.Last.MaxLife <= 0 || !r.st.Last.Alive() {
		return false
	}
	return r.st.Last.LifePct < e.NoRetreatBossPct && heroPct >= e.ChickenPct
}

// retreat walks back to the arrival point and drinks. The MaxRetreats-th call leaves instead (town portal, else chicken):
// a second retreat in one attempt means the fight is lost at this level and a same-level retry would only burn potions.
func (r *runner) retreat(ctx context.Context, v View) error {
	r.st.retreats++
	max := r.s.MaxRetreats
	if r.o.MaxRetreats > 0 {
		max = r.o.MaxRetreats
	}
	if max > 0 && r.st.retreats >= max {
		r.note("retreat %d/%d: leaving the fight", r.st.retreats, max)
		r.decide("retreat", fmt.Sprintf("retreat limit %d/%d, leaving", r.st.retreats, max), v)
		r.phase("retreat-limit")
		return r.escape(ctx, v)
	}
	r.phase("retreat")
	r.note("retreat %d: back to the entry %d,%d", r.st.retreats, r.st.Arrival.X, r.st.Arrival.Y)
	r.decide("retreat", fmt.Sprintf("life %d%% < script line %d%%", v.LifePct(), r.s.RetreatPct), v)
	if err := r.a.GoTo(ctx, r.st.Arrival); err != nil {
		r.note("retreat: %v", err)
	}
	return r.drink(ctx, v)
}

func (r *runner) escape(ctx context.Context, v View) error {
	r.decide("escape", fmt.Sprintf("hasTP %v noTP %v", v.HasTP, r.s.NoTP), v)
	if r.s.NoTP || !v.HasTP {
		if err := r.a.Chicken(ctx); err != nil {
			return err
		}
		return ErrChicken
	}
	if err := r.a.ToTown(ctx); err != nil {
		return err
	}
	return ErrEscaped
}

// drink drinks one healing potion. A failed drink (the belt count was stale, the column is empty) is not fatal by
// itself, but when life is already under the escape line it leaves the fight instead of carrying on without healing.
func (r *runner) drink(ctx context.Context, v View) error {
	err := r.a.DrinkHealing(ctx)
	if err == nil {
		return nil
	}
	if fe := passFatal(err); fe != nil {
		return fe
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	r.note("drink failed: %v", err)
	if r.s.EscapePct > 0 && v.LifePct() < r.s.EscapePct {
		r.phase("escape")
		return r.escape(ctx, v)
	}
	return nil
}

// drinkLine is the life percent below which the fight drinks a healing potion: the knob, else the encounter row, else the script.
func (r *runner) drinkLine() int {
	switch {
	case r.o.DrinkPct > 0:
		return r.o.DrinkPct
	case r.enc != nil && r.enc.DrinkPct > 0:
		return r.enc.DrinkPct
	}
	return r.s.DrinkPct
}
