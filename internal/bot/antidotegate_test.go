package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
)

// Card antidotegate: the town buys the Andariel antidote kit only while the board may send the hero at her. A gate short
// of anything but the antidotes, or a parked chunk, buys none; a gate short of only the antidotes still buys the kit.
// Sorceress (caster) and Paladin (melee).
func TestAntidoteKitOnlyWhenTheAttemptGateIsOpen(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			g.w.set(func(w *world) { w.level, w.maxL, w.life = 30, 1400, 1400 })
			g.run()
			defer g.finish()
			g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
			q, _ := sistersAndariel(t, g.r)
			rt := g.r.qbRT()
			sh := func(codes ...string) []questboard.Reason {
				var out []questboard.Reason
				for _, c := range codes {
					out = append(out, questboard.Reason{Code: c})
				}
				return out
			}
			check := func(when string, wantKit bool) {
				t.Helper()
				n := g.r.antidotesWanted()
				if wantKit && n == 0 || !wantKit && n != 0 {
					t.Fatalf("%s: antidotesWanted %d, want kit=%v", when, n, wantKit)
				}
			}
			rt.mu.Lock()
			rt.noteKitGate(q, sh("gate_antidotes"))
			rt.mu.Unlock()
			check("only the antidotes short", true)
			rt.mu.Lock()
			rt.noteKitGate(q, nil)
			rt.mu.Unlock()
			check("gate met", true)
			rt.mu.Lock()
			rt.noteKitGate(q, sh("gate_antidotes", "gate_torso"))
			rt.mu.Unlock()
			check("torso short", false)
			rt.mu.Lock()
			rt.noteKitGate(q, nil)
			rt.mu.Unlock()
			g.r.jr.mu.Lock()
			g.r.jr.runs = map[string]questboard.Run{"k": {Quest: q.ID, Status: questboard.RunParked}}
			g.r.jr.mu.Unlock()
			check("chunk parked", false)
			g.r.jr.mu.Lock()
			g.r.jr.runs = nil
			g.r.jr.mu.Unlock()
			check("unparked", true)
		})
	}
}
