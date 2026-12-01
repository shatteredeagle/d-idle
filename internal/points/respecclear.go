package points

import "time"

// ClearRespecIntent drops the intent without marking anything done: the respec was given up before the game reset
// (the step is then marked missed by the caller). A phase spend intent is never cleared here: its reset happened, so
// only CompleteRespec ends it.
func (s *Store) ClearRespecIntent(now time.Time) (bool, error) {
	return s.update(func(c *Settings) bool {
		if c.RespecIntent == nil || c.RespecIntent.Phase == PhaseSpend {
			return false
		}
		c.RespecIntent, c.Changed = nil, now
		return true
	})
}
