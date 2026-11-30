package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
)

// A busy result (a fight showed up) must not count as a failed spend: three of them used to freeze the level with the
// points unspent. Both classes; the points are spent on the next idle step.
func TestPointsBusyDoesNotFreezeTheLevel(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g, _ := reaskRig(t, cl)
			g.r.e.Tune.Bot.PointsRetrySec = 0
			busy := 3
			g.r.d.Leveler = busyLeveler{n: &busy, w: g.w}
			g.w.set(func(w *world) { w.level, w.statPts, w.skillPts = 12, 5, 1 })
			snap := g.r.poll()
			g.r.mu.Lock()
			c := control{gen: g.r.gen}
			g.r.mu.Unlock()
			for i := 0; i < 3; i++ {
				g.r.pointsStep(context.Background(), snap, c)
			}
			if g.r.loop.pointsFails != 0 {
				t.Fatalf("busy counted as %d failures", g.r.loop.pointsFails)
			}
			if !g.r.pointsDue(snap, g.r.e.Clock.Now()) {
				t.Fatal("level frozen after busy results")
			}
			g.r.pointsStep(context.Background(), g.r.poll(), c)
			if s := g.r.poll(); s.Player.StatPoints+s.Player.SkillPoints != 0 {
				t.Fatal("points not spent on the idle step")
			}
		})
	}
}

type busyLeveler struct {
	n *int
	w *world
}

func (b busyLeveler) Spend(ctx context.Context, s *d2.Snapshot) error {
	if *b.n > 0 {
		*b.n--
		return leveler.ErrBusy
	}
	b.w.set(func(w *world) { w.statPts, w.skillPts = 0, 0 })
	return nil
}
