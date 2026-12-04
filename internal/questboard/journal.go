package questboard

import (
	"strings"

	"d2lod-bot/internal/journal"
)

// holdRules classify the auto-start hold texts of auto.go into stable reason codes for the decision journal
// (docs/journal.md). First match wins; the text stays in the line as `why`, so a wording change shows up as code
// "other" instead of a wrong code. The codes are not user-visible.
var holdRules = []struct{ Code, Has string }{
	{"cancelled", "cancelled"},
	{"paused", "paused"},
	{"hand_in_open", "hand-in is open"},
	{"run_open", " is open"},
	{"fight", "a fight is on"},
	{"mode_idle", "the mode is idle"},
	{"day_cap", "starts a day"},
	{"gap", "less than"},
	{"retry_spent", "boss_failed"},
	{"retry_wait", "the last attempt was at level"},
	{"not_safe", "not safe enough"},
	{"never_auto", "never auto-started"},
	{"no_ready_chunk", "no ready chunk"},
	{"offer_gone", "the offer is gone"},
}

// holdCode is the journal code of an auto-start hold text; "" for no hold.
func holdCode(why string) string {
	if why == "" {
		return ""
	}
	for _, r := range holdRules {
		if strings.Contains(why, r.Has) {
			return r.Code
		}
	}
	return "other"
}

// journalHold writes the journal line of a hold change (callers hold ax.am). The empty hold is the "cleared" line.
func (e *Exec) journalHold(why string) {
	e.o.Log(journal.Msg, journal.KV(journal.EvHold, "code", holdCode(why), "why", why, "vtMs", e.o.Now().UnixMilli())...)
}
