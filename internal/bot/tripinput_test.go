package bot

import (
	"bytes"
	"log/slog"
	"regexp"
	"strconv"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
)

// Card dtlog-trip: the `town trip` line's input parses back into the record the verdict was made from, and the
// trigger run on the parsed input returns the logged verdict. Two classes. The verdict is made before the line is built and
// the logging reads it only, so the verdict with and without the logging attributes is the same call.
func TestTripInputRoundTrip(t *testing.T) {
	re := regexp.MustCompile(`input=("(?:[^"\\]|\\.)*")`)
	for _, class := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		g := newRig(t)
		buf := &bytes.Buffer{}
		g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
		s := beltSnap(0, 2) // no healing potion in the Blood Moor
		s.Player.Class = class
		s.Player.Gold = 700
		before := g.r.tripVerdict(s)
		again := g.r.tripVerdict(s)
		if before != again {
			t.Fatalf("%v: verdict changes between calls: %+v %+v", class, before, again)
		}
		g.r.e.Log.Info("town trip", append([]any{"reason", before.Reason, "emergency", true}, g.r.tripTriggerKV(s, time.Minute)...)...)
		m := re.FindStringSubmatch(buf.String())
		if m == nil {
			t.Fatalf("%v: no input in %s", class, buf.String())
		}
		raw, err := strconv.Unquote(m[1])
		if err != nil {
			t.Fatal(err)
		}
		rec, err := resource.DecodeTripRecord(raw)
		if err != nil {
			t.Fatal(err)
		}
		if resource.EncodeTripRecord(rec) != raw {
			t.Errorf("%v: re-encode differs", class)
		}
		if rec.In.Class != class || rec.Verdict != resource.VerdictOf(before) || rec.Basis.Pack != 700 || rec.Basis.Stash != 500 {
			t.Errorf("%v: record %+v does not match verdict %+v", class, rec, before)
		}
		if got := resource.TownTripTrigger(rec.In, g.r.snapTuning(s)); got != before {
			t.Errorf("%v: replay %+v, logged %+v", class, got, before)
		}
	}
}

// A trip with no verdict in the same tick (the quest guard path) still logs the bases and latches, and no stale verdict.
func TestTripInputStale(t *testing.T) {
	g := newRig(t)
	s := beltSnap(0, 2)
	g.r.tripVerdict(s)
	g.clock.Sleep(tripSeamFresh + time.Second)
	rec := g.r.tripRecord(s)
	if rec.In.Gold != 0 || rec.Verdict.Reason != "" || rec.Basis.Pack != 70 {
		t.Errorf("stale verdict leaked: %+v", rec)
	}
}

// Bytes per line: the line before the card and the line with input and tune, both builds.
func TestTripInputLineSize(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		g := newRig(t)
		s := beltSnap(0, 2)
		s.Player.Class = class
		trip := g.r.tripVerdict(s)
		kv := g.r.tripTriggerKV(s, time.Minute)
		line := func(kv []any) int {
			buf := &bytes.Buffer{}
			slog.New(slog.NewTextHandler(buf, nil)).Info("town trip", append([]any{"reason", trip.Reason, "emergency", true}, kv...)...)
			return buf.Len()
		}
		old := line(kv[:len(kv)-4])
		t.Logf("%v: town trip line %d bytes, %d before dtlog-trip", class, line(kv), old)
	}
}

// The in-town heal line's helper keeps the old attributes and adds input and tune (goal.go:188 calls it: see the card).
func TestTripHealKV(t *testing.T) {
	g := newRig(t)
	s := beltSnap(0, 1)
	kv := g.r.tripHealKV(s, "heal below the resume line")
	m := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	for _, k := range []string{"reason", "life", "resumeLine", "emergency", "inTown", "input", "tune"} {
		if _, ok := m[k]; !ok {
			t.Errorf("missing %s in %v", k, kv)
		}
	}
}
