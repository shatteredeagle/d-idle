package main

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/points"
)

// The player's plan switch by respec (card planrespecgo, docs/respec-driver.md): the desk decides and writes the order,
// the town chore of respecwire.go runs it. Dark knob respec.planSwitch (default 0).

// planSwitchOn reads the dark knob respec.planSwitch.
func planSwitchOn(e *env.Env) bool { return e != nil && e.Tune != nil && e.Tune.Respec.PlanSwitch == 1 }

// planSwitchHooks is what the desk reads of the live game. The paid respec is NOT ready: the fork has no reset that works
// without the open free token (`debug respec` needs it and spends it), and no payer is wired to the chore, so a hero whose
// free respec is used gets a plain refusal and nothing is paid (U until the fork card; docs/respec-driver.md).
func planSwitchHooks(token func(int) (d2.RespecToken, error), measured func() bool) *points.SwitchHooks {
	return &points.SwitchHooks{
		Token: func(diff int) d2.RespecToken {
			t, err := token(diff)
			if err != nil {
				return d2.TokenUnknown
			}
			return t
		},
		Measured: measured,
	}
}
