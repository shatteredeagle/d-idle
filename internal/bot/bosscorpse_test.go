package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// A death in the arena of a boss whose encounter row says corpseRetrieve sends the hero back for the body, whoever killed it
// (card bossbehaviour, owner finding 2026-12-04; V clips: the crowd at the lair door killed the clvl 14 hero as often as she
// did); the old write-off stays for rows without the field, outside the arena and with boss.behaviour 0. Paladin and
// Sorceress both have an Andariel row with the field.
func TestBossCorpseRetrievalFollowsTheRow(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, c := range []struct {
			name      string
			killer    string
			area      int
			behaviour int
			want      bool
		}{
			{"killed by her", "Andariel", 37, 1, true},
			{"killed by the lair crowd", "Dark One", 37, 1, true},
			{"knob off keeps the old rule", "Andariel", 37, 0, false},
			{"a boss row without the field", "Mephisto", 102, 1, false},
			{"another area", "Dark One", 36, 1, false},
		} {
			g, _, _ := repeatRig(t)
			g.r.e.Tune.Boss.Behaviour = c.behaviour
			g.w.set(func(w *world) { w.level, w.area, w.class = 20, c.area, class })
			s, _ := g.w.snapshot()
			if got := g.r.bossCorpseWanted(c.killer, c.area, s); got != c.want {
				t.Errorf("%v %s: wanted %v, want %v", class, c.name, got, c.want)
			}
			rec := &recovery{rec: DeathRecord{Time: g.clock.Now(), Area: c.area, CorpseValue: 3711, Killer: c.killer, KillerBoss: c.killer == "Andariel" || c.killer == "Mephisto"}, area: c.area}
			_, why := g.r.retrievalDecision(rec, s)
			if c.want && (why == "killed by a boss" || strings.Contains(why, "route guard")) {
				t.Errorf("%v %s: still written off or held by the kit guard: %q", class, c.name, why)
			}
			if !c.want && c.killer == "Andariel" && why != "killed by a boss" {
				t.Errorf("%v %s: the old write-off did not fire: %q", class, c.name, why)
			}
		}
	}
}
