package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// A death to a boss whose encounter row says corpseRetrieve sends the hero back for the body (card bossbehaviour, owner
// finding 2026-12-04); the old "killed by a boss" write-off stays for rows without the field and with boss.behaviour 0.
// Paladin and Sorceress both have an Andariel row with the field.
func TestBossCorpseRetrievalFollowsTheRow(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, c := range []struct {
			name      string
			killer    string
			behaviour int
			want      bool
		}{
			{"row says retrieve", "Andariel", 1, true},
			{"knob off keeps the old rule", "Andariel", 0, false},
			{"a boss without the field", "Mephisto", 1, false},
		} {
			g, _, _ := repeatRig(t)
			g.r.e.Tune.Boss.Behaviour = c.behaviour
			g.w.set(func(w *world) { w.level, w.area, w.class = 20, 37, class })
			s, _ := g.w.snapshot()
			if got := g.r.bossCorpseWanted(c.killer, s); got != c.want {
				t.Errorf("%v %s: wanted %v, want %v", class, c.name, got, c.want)
			}
			rec := &recovery{rec: DeathRecord{Time: g.clock.Now(), Area: 37, CorpseValue: 3711, Killer: c.killer, KillerBoss: true}, area: 37}
			if _, why := g.r.retrievalDecision(rec, s); !c.want && why != "killed by a boss" && c.killer == "Andariel" && c.behaviour == 0 {
				t.Errorf("%v %s: the old write-off did not fire: %q", class, c.name, why)
			} else if c.want && why == "killed by a boss" {
				t.Errorf("%v %s: still written off", class, c.name)
			}
		}
	}
}
