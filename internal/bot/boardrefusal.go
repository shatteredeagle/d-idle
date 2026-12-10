package bot

import (
	"fmt"
	"regexp"
	"strings"
)

// A guard refusal that a kit, gold, level or ban change lifts is a hold of the quest board, never one of its three tries
// (owner report 2026-12-09, Tools of the Trade: "gave up after 3 tries: refused (route_closed): area not allowed now:
// Outer Cloister (27): route guard (1 healing potions < 2)" parked the quest for good over one potion). The walk-time
// hop guard (routeGuardHop) refuses inside the step, so unlike the task layer's own guards it carried no hold code.

var potionShortRe = regexp.MustCompile(`(\d+) (healing|mana) potions < (\d+)`)

// transientRefusal says whether the text of a failed step is a refusal that time, a town visit or a level lifts, with the
// board's hold code and the words the quest page shows. ok is false for every other failure (nav stuck, no exit, deaths).
func transientRefusal(why string) (code, words string, ok bool) {
	w := strings.ToLower(why)
	if !strings.Contains(w, "area not allowed now") && !strings.Contains(w, "route guard") {
		return "", "", false
	}
	if m := potionShortRe.FindStringSubmatch(why); m != nil {
		return "needs_potions", fmt.Sprintf("needs %s %s potions (have %s); the hero restocks at the next town visit", m[3], m[2], m[1]), true
	}
	switch need := needOf("", why); need {
	case "needs_potions", "needs_gold_farm", "too_weak", "route_closed", "area_banned":
		return need, why, true
	}
	return "", "", false
}
