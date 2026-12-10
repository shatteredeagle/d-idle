package points

import "time"

// Free-respec hero state (docs/design/respec-2026-11-30.md sections 3.2 and 3.3). The stages of one respec:
// BeginRespec (intent, phase reset, before any click) -> the game resets -> ResetDone (phase spend) -> CompleteRespec
// (activeTable set, freeRespecs done, intent cleared). A crash anywhere resumes through ResumeRespec.

// Respec status values in Settings.FreeRespecs (absent = unused).
const (
	RespecDone   = "done"
	RespecMissed = "missed"
)

// Intent phases.
const (
	PhaseReset = "reset" // written before the first click; the game may or may not have reset yet
	PhaseSpend = "spend" // the game's reset is confirmed; only the spend toward the target remains
)

// RespecIntent is the restart record of a respec in progress.
type RespecIntent struct {
	Difficulty string    `json:"difficulty"`
	AtClvl     int       `json:"atClvl"`
	To         string    `json:"to"`    // target table, becomes ActiveTable
	Table      string    `json:"table"` // source table the step belongs to
	Phase      string    `json:"phase"`
	At         time.Time `json:"at"`
	// A respec the player ordered to change plan (switch.go): Kind is SpendFree or SpendGold ("" = a plan step), To is the
	// new build, Order the payment id, Price the gold of a gold respec. The lock moves to To when the reset is read back.
	Kind  string `json:"kind,omitempty"`
	Order string `json:"order,omitempty"`
	Price int    `json:"price,omitempty"`
}

// BeginRespec stores the intent (phase reset). It refuses nothing: a second call replaces the first (a retry).
func (s *Store) BeginRespec(in RespecIntent, now time.Time) error {
	in.Phase, in.At = PhaseReset, now
	_, err := s.update(func(c *Settings) bool {
		c.RespecIntent = &in
		c.Changed = now
		return true
	})
	return err
}

// ResetDone moves the intent to the spend phase (the read-back saw the reset) and makes the target the active table, so
// that the spend, a crash-restart and the Points page all follow it from here on.
func (s *Store) ResetDone(now time.Time) (bool, error) {
	return s.update(func(c *Settings) bool {
		if c.RespecIntent == nil {
			return false
		}
		in := c.RespecIntent
		in.Phase = PhaseSpend
		c.Changed = now
		if in.Kind == "" {
			c.ActiveTable = in.To
			return true
		}
		// The player's switch: the reset is booked now (a token used or a gold respec paid) and the hero follows the new plan.
		if in.Kind == SpendFree {
			if c.FreeRespecs == nil {
				c.FreeRespecs = map[string]string{}
			}
			c.FreeRespecs[in.Difficulty] = RespecDone
		} else {
			c.Respecs++
		}
		c.Build, c.Locked, c.LockedAtLevel, c.LockedAt = in.To, true, in.AtClvl, now
		c.Plan, c.PlanAtLevel, c.ActiveTable, c.Source = "", 0, "", ""
		return true
	})
}

// CompleteRespec marks the difficulty's free respec done and drops the intent. ActiveTable is set here too, so a
// respec seen done by the quest word alone (taken by hand, design 3.7) flips the table the same way.
func (s *Store) CompleteRespec(difficulty, to string, now time.Time) error {
	_, err := s.update(func(c *Settings) bool {
		if in := c.RespecIntent; in != nil && in.Kind != "" { // the player's switch was booked by ResetDone
			c.RespecIntent, c.Changed = nil, now
			return true
		}
		if c.FreeRespecs == nil {
			c.FreeRespecs = map[string]string{}
		}
		c.FreeRespecs[difficulty] = RespecDone
		c.ActiveTable, c.RespecIntent, c.Changed = to, nil, now
		return true
	})
	return err
}

// MarkRespecMissed records that a difficulty passed with its step unused (never go back, D2). A done difficulty stays done.
func (s *Store) MarkRespecMissed(difficulty string, now time.Time) (bool, error) {
	return s.update(func(c *Settings) bool {
		if c.FreeRespecs[difficulty] != "" {
			return false
		}
		if c.FreeRespecs == nil {
			c.FreeRespecs = map[string]string{}
		}
		c.FreeRespecs[difficulty] = RespecMissed
		c.Changed = now
		return true
	})
}

// ResumeAction is what a start-up with a stored intent has to do.
type ResumeAction int

const (
	ResumeNone  ResumeAction = iota // no intent
	ResumeRetry                     // the token is still open: the reset never happened, run it again (an attempt)
	ResumeSpend                     // the token is used: the reset happened, go on with the spend toward the target
	ResumeWait                      // the token state is unknown: do nothing this tick, ask again
)

// ResumeRespec decides from the stored intent and the token as read now (tokenOpen, tokenUsed; neither = unknown).
// Phase spend never goes back to the reset: its reset was read back already.
func ResumeRespec(in *RespecIntent, tokenOpen, tokenUsed bool) ResumeAction {
	switch {
	case in == nil:
		return ResumeNone
	case in.Phase == PhaseSpend || tokenUsed:
		return ResumeSpend
	case tokenOpen:
		return ResumeRetry
	}
	return ResumeWait
}

// RespecStatus returns a copy of the per-difficulty status map (absent = unused).
func (s Settings) RespecStatus() map[string]string {
	out := make(map[string]string, len(s.FreeRespecs))
	for k, v := range s.FreeRespecs {
		out[k] = v
	}
	return out
}

// tableOf is the table the allocator follows: while a respec target is active it is resolved from the locked source
// (a horizon handoff of the source does not apply after the respec), else the handoff table or the locked one.
// active is "" when the source table is used as it is.
func tableOf(s Settings) (build, active string) {
	if s.ActiveTable != "" {
		return s.Build, s.ActiveTable
	}
	return followed(s), ""
}
