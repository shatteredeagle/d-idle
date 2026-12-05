package bot

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/task"
)

// The owner's explicit Start (task.TryActive) is not stopped by a skip the bot's own walking put on an area; a death ban
// still stops it (card bossbehaviour). The rig is a Sorceress; the rule has no class in it.
func TestTryLiftsOnlyNonDangerBans(t *testing.T) {
	defer task.SetTry(false)
	g, _, _ := repeatRig(t)
	g.w.set(func(w *world) { w.level, w.area = 14, 1 })
	s, _ := g.w.snapshot()
	g.r.skipArea(35, 10*time.Minute, whyGate)
	g.r.skipArea(36, 10*time.Minute, whyDeath)
	task.SetTry(false)
	if why := g.r.areaAllowed(s, 35); !strings.Contains(why, "skipped") {
		t.Fatalf("without try the gate skip must hold: %q", why)
	}
	task.SetTry(true)
	if why := g.r.areaAllowed(s, 35); strings.Contains(why, "skipped") {
		t.Errorf("try must lift the gate skip: %q", why)
	}
	if why := g.r.areaAllowed(s, 36); !strings.Contains(why, "death") {
		t.Errorf("try must not lift a death ban: %q", why)
	}
}
