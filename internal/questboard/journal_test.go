package questboard

import "testing"

func TestHoldCode(t *testing.T) {
	for why, want := range map[string]string{
		"": "", "the bot is paused": "paused", "a fight is on": "fight", "the mode is idle, which waits for you": "mode_idle",
		"you paused or reset a moment ago": "paused", "a quest dialogue or hand-in is open": "hand_in_open",
		"x/y is open (parked: kit)": "run_open", "the limit of 6 auto-starts a day is reached": "day_cap",
		"the last auto-start was less than 30 minutes ago": "gap", "Boss: boss_failed: 2 attempts by itself are spent; it waits for you": "retry_spent",
		"Boss is not safe enough to start by itself; it waits for you": "not_safe", "something new": "other",
	} {
		if got := holdCode(why); got != want {
			t.Errorf("%q: %q want %q", why, got, want)
		}
	}
}
