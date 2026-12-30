package boss

import (
	"context"
	"strings"
	"testing"
)

// castWorld reports a portal cast count in the View (the fake leaves it 0 = not counted).
type castWorld struct {
	*fake
	casts int
}

func (w castWorld) View(ctx context.Context) (View, error) {
	v, err := w.fake.View(ctx)
	v.TPCasts = w.casts
	return v, err
}

// Cards stageportalfix, bossportals2: the staging cast must leave the door minimum (pullMinTP 2: escape plus way home). With the
// row's 2 the staging portal needs 3 casts; 0 means the adapter does not count (View.HasTP false here: no portal source). Two
// builds (Paladin, Sorceress).
func TestStageUpKeepsTheDoorMinimum(t *testing.T) {
	skip := "staging portal skipped ("
	for _, c := range []struct {
		class string
		melee bool
	}{{"sorceress", false}, {"paladin", true}} {
		for _, k := range []struct {
			casts int
			has   bool
			stage bool
			note  string
		}{
			{0, false, false, skip + "stager"},
			{1, true, false, skip + "1 casts left, the door needs 2"},
			{2, true, false, skip + "2 casts left, the door needs 2"},
			{3, true, true, ""},
			{4, true, true, ""},
		} {
			d := newDuel(250, 1, 12, c.melee)
			d.class, d.hasTP = c.class, k.has
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, castWorld{d.fake, k.casts}, d, Opts{RetreatForce: true})
			if err != nil {
				t.Fatalf("%s %d: %v %v", c.class, k.casts, err, d.log)
			}
			if got := d.did("open-portal") > 0; got != k.stage {
				t.Errorf("%s with %d casts: staged %v, want %v (%v)", c.class, k.casts, got, k.stage, res.Notes)
			}
			if k.note != "" && !strings.Contains(strings.Join(res.Notes, "|"), k.note) {
				t.Errorf("%s with %d casts: no note %q in %v", c.class, k.casts, k.note, res.Notes)
			}
		}
	}
}

// Card bossportals2 (owner decision 2026-12-30): every row that opens a staging portal holds two scrolls at the door.
func TestPortalRowsHoldTwoScrollsAtTheDoor(t *testing.T) {
	for _, e := range encAll {
		if e.PortalBeforePull && (!e.RefusePull || e.PullMinTP != 2) {
			t.Errorf("%s: refusePull %v pullMinTP %d, want true 2", e.Boss, e.RefusePull, e.PullMinTP)
		}
	}
}
