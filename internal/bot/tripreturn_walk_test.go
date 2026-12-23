package bot

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// walkRig: the hero stands in town after a trip from zone 9; the walk to zone 6 is refused because 6 carries a ban whose
// reason is why (the ban text reaches the refusal, so "level ..." classifies as too_weak and "gold ..." does not).
func walkRig(t *testing.T, cl d2.Class, why string) (*rig, *bytes.Buffer) {
	g, buf := reaskRig(t, cl)
	g.w.set(func(w *world) { w.level = 12; w.area = 9 })
	g.r.poll()
	g.w.set(func(w *world) { w.area = 1 })
	g.r.poll()
	g.r.avoid[6] = g.clock.Now().Add(30 * time.Minute)
	g.r.obMu.Lock()
	g.r.avoidWhy[6] = why
	g.r.obMu.Unlock()
	return g, buf
}

// A walk refused as too_weak ends the trip with that refusal; the portal is not taken (Amazon 6210). Two classes.
func TestReturnToFieldTooWeakWalkDoesNotPortal(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g, buf := walkRig(t, cl, "level too low")
			err := g.r.returnToField(context.Background(), 6, true)
			if !errors.Is(err, errAreaGated) || !walkRefusedTooWeak(err) {
				t.Fatalf("want the too_weak refusal, got %v", err)
			}
			if g.w.count("back 6") != 0 {
				t.Fatalf("took the portal after a too_weak refusal: %v", g.w.log())
			}
			if !bytes.Contains(buf.Bytes(), []byte("walk refused too_weak, not taking the portal")) {
				t.Fatalf("no log line: %s", buf)
			}
		})
	}
}

// Any other walk failure keeps the portal fallback.
func TestReturnToFieldOtherWalkFailureStillPortals(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g, _ := walkRig(t, cl, "gold for the kit")
			if err := g.r.returnToField(context.Background(), 6, true); err != nil {
				t.Fatal(err)
			}
			if g.w.count("back 6") != 1 {
				t.Fatalf("portal not taken: %v", g.w.log())
			}
		})
	}
}

func TestWalkRefusedTooWeakClassifies(t *testing.T) {
	if walkRefusedTooWeak(errors.New("no route")) {
		t.Fatal("plain error")
	}
	if !walkRefusedTooWeak(refusalOf("clvl 5 under the zone")) {
		t.Fatal("typed too_weak")
	}
}
