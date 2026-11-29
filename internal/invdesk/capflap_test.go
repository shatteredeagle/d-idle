package invdesk

import (
	"context"
	"testing"
	"time"
)

// An empty capability read is not a definite "the backend has no verbs": the last good set is kept and read again soon
// (regression: the lane was closed about 40 s after a town visit, managementfast-synthetic-2026-11-28).
func TestFastLaneEmptyCapReadIsNotCached(t *testing.T) {
	for _, class := range classes {
		e := fastRig(t, class, town1)
		now := time.Unix(1000, 0)
		e.fl.Now = func() time.Time { return now }
		ctx := context.Background()
		if !e.fl.capSet(ctx)[CapItemEquip] {
			t.Fatalf("%v: first read", class)
		}
		now = now.Add(2 * time.Minute) // stale
		e.fv.caps = nil                // the backend flaps: an empty list
		if !e.fl.capSet(ctx)[CapItemEquip] {
			t.Fatalf("%v: an empty read replaced the last good set", class)
		}
		now = now.Add(capsEmptyLife + time.Second)
		if _, fresh := e.fl.cachedCaps(); fresh {
			t.Errorf("%v: the kept set stayed fresh", class)
		}
		e.fv.caps = allCaps
		if r, err := e.d.RequestEquip(e.good, ""); err != nil || r.How != HowFast {
			t.Errorf("%v: after the flap %+v %v", class, r, err)
		}
	}
}

// With no good set yet an empty read is cached for seconds only, and the view then says "reading", not "does not offer".
func TestFastLaneEmptyCapReadExpiresQuickly(t *testing.T) {
	for _, class := range classes {
		e := fastRig(t, class, town1)
		now := time.Unix(1000, 0)
		e.fl.Now = func() time.Time { return now }
		e.fv.caps = nil
		e.fl.capSet(context.Background())
		if v := e.d.View().Instant; v.Why != "the backend does not offer the item verbs" {
			t.Errorf("%v fresh empty: %q", class, v.Why)
		}
		now = now.Add(capsEmptyLife + time.Second)
		if v := e.d.View().Instant; v.Why != "reading what the backend offers" {
			t.Errorf("%v stale empty: %q", class, v.Why)
		}
		e.fv.caps = allCaps
		e.fl.capSet(context.Background())
		if !e.d.View().Instant.Equip {
			t.Errorf("%v: equip not offered after the backend answered", class)
		}
	}
}

// A "far" answer from the backend must not close the lane for the other kinds.
func TestFastLaneFarKeepsCaps(t *testing.T) {
	for _, class := range classes {
		e := fastRig(t, class, town1)
		e.fl.capSet(context.Background())
		e.fv.err["move"] = &VerbRefusal{Code: "far", Why: "not at the chest"}
		if r, _ := e.d.RequestStash(e.good); r.How != HowQueue {
			t.Fatalf("%v: %+v", class, r)
		}
		if r, err := e.d.RequestEquip(e.good, ""); err != nil || r.How != HowFast {
			t.Errorf("%v: equip after far %+v %v", class, r, err)
		}
	}
}
