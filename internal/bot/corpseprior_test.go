package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// lateTaker is a corpse that is listed only from `at` on (the unit loads late) and puts the gear on when clicked.
type lateTaker struct {
	g     *rig
	at    time.Time // never found before this game time; zero: never found
	calls int
}

func (f *lateTaker) TakeCorpse(ctx context.Context, area int) (bool, error) {
	f.calls++
	if f.at.IsZero() || f.g.clock.Now().Before(f.at) {
		return false, nil
	}
	f.g.w.call("takecorpse")
	f.g.w.set(func(w *world) { w.items = append(w.items, gearUnit()) })
	return true, nil
}

func townRig(t *testing.T, class d2.Class, tk func(*rig) *lateTaker) (*rig, *lateTaker) {
	g := newRig(t)
	g.w.set(func(w *world) { w.class = class; w.level = 3; w.area = 1 })
	k := tk(g)
	g.r.d.CorpseTake = k
	s, _ := g.w.snapshot()
	g.r.corpseTown.set(g.clock.Now(), equipCount(s))
	return g, k
}

func step(g *rig) bool {
	s, _ := g.w.snapshot()
	return g.r.corpseTownStep(context.Background(), s)
}

// Idea 1: a not-found click in the first seconds of the new game is not one of the three tries. The corpse lists 1.5 s after arrival:
// four looks. With the old count the third look ended the pickup. Two classes.
func TestCorpseLoadGraceIsNotATry(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, k := townRig(t, class, func(g *rig) *lateTaker { return &lateTaker{g: g, at: g.clock.Now().Add(1500 * time.Millisecond)} })
		for i := 0; i < 8 && g.w.count("takecorpse") == 0; i++ {
			step(g)
		}
		if g.w.count("takecorpse") != 1 {
			t.Fatalf("%v: corpse not taken after %d looks: %s", class, k.calls, g.w.log())
		}
		if p, _, _, _ := g.r.corpseTown.get(); p {
			t.Fatalf("%v: still pending after the pickup", class)
		}
	}
}

// Past the grace a not-found click counts: three tries and it gives up.
func TestCorpseNotFoundAfterGraceCountsAndGivesUp(t *testing.T) {
	g, k := townRig(t, d2.Sorceress, func(g *rig) *lateTaker { return &lateTaker{g: g} })
	g.clock.Sleep(corpseLoadGrace + time.Second)
	step(g) // stamps arrival at the late clock, so the grace starts here
	g.clock.Sleep(corpseLoadGrace + time.Second)
	for i := 0; i < 6; i++ {
		step(g)
	}
	if p, _, _, tries := g.r.corpseTown.get(); p || tries > 3 {
		t.Fatalf("pending %v tries %d after %d looks", p, tries, k.calls)
	}
}

// Idea 2: after a failed click the hero steps to a free cell and clicks again, with two classes.
func TestCorpseNudgeAfterFailedClick(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, _ := townRig(t, class, func(g *rig) *lateTaker { return &lateTaker{g: g} })
		step(g) // arrival look (inside the grace: no nudge)
		g.clock.Sleep(corpseLoadGrace + time.Second)
		step(g)
		if g.w.count("goto") < 1 {
			t.Fatalf("%v: no nudge after a failed click: %s", class, g.w.log())
		}
	}
}

// Ideas 3 and 5: after the pickup the buff edge is set and the buffs are checked in town before the kit leaves.
func TestCorpseTownPickupRebuffs(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, _ := townRig(t, class, func(g *rig) *lateTaker { return &lateTaker{g: g, at: g.clock.Now()} })
		step(g)
		if g.w.count("takecorpse") != 1 || g.w.count("buff") != 1 || !g.r.loop.needBuff {
			t.Fatalf("%v: takecorpse %d buff %d needBuff %v: %s", class, g.w.count("takecorpse"), g.w.count("buff"), g.r.loop.needBuff, g.w.log())
		}
	}
}

// Idea 4: one summary line with the hero and the mode; softcore and hardcore write the same fields, only mode and fate differ.
func TestDeathSummaryLineSameRulesBothModes(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := newRig(t)
		p := &d2.Player{Name: "Testy", Class: class, Level: 31, Gold: 120}
		rec := DeathRecord{Level: 31, AreaName: "Cold Plains", Killer: "Fallen", CorpseValue: 5000}
		soft := g.r.deathSummaryLine(p, rec)
		g.r.cfg.Hardcore = true
		hard := g.r.deathSummaryLine(p, rec)
		for _, want := range []string{"hero=Testy", "class=" + class.String(), "level=31", `area="Cold Plains"`, `killer="Fallen"`, "lostValue=5000"} {
			if !strings.Contains(soft, want) || !strings.Contains(hard, want) {
				t.Fatalf("%v: %q missing in\n%s\n%s", class, want, soft, hard)
			}
		}
		if !strings.Contains(soft, "mode=softcore") || !strings.Contains(hard, "mode=hardcore") || soft == hard {
			t.Fatalf("%v: mode not marked:\n%s\n%s", class, soft, hard)
		}
	}
}
