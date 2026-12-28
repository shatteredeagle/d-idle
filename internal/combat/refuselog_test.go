package combat

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// card refuselog: the portal refusal line carries the terms that show whether the observed-damage cap engaged. Log only.
func TestCastRefusedLogTerms(t *testing.T) {
	cases := []struct {
		name string
		obs  bool
		want []string
	}{
		{"obs known", true, []string{"obsKnown=true", "obsDps=37", "static=120", "exposureSec=1.5", "lifeFrac=0.5"}},
		{"obs unknown", false, []string{"obsKnown=false", "obsDps=0", "static=120"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, _ := newNecro(t)
			var buf bytes.Buffer
			h.f.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
			in := SafetyInput{Life: 100, Max: 400}
			in.CastGuard.Mode = 1
			in.CastGuard.Incoming = 120
			in.CastGuard.ExposureSec = 1.5
			in.CastGuard.LifeFrac = 0.5
			in.CastGuard.ObsKnown = c.obs
			if c.obs {
				in.CastGuard.ObsDps = 37.4
			}
			h.f.noteCastRefused("test", "expected damage too high", in)
			out := buf.String()
			for _, w := range append(c.want, "portal cast refused: expected damage too high life=25% mode=1", "cause=", "emitter=test") {
				if !strings.Contains(out, w) {
					t.Errorf("missing %q in %q", w, out)
				}
			}
		})
	}
}

// card portalguard: one line per refusal episode, not per tick, even though the text changes every tick; a new
// episode after a quiet gap. Two builds (necromancer and lightning sorceress harnesses).
func TestCastRefusedOncePerEpisode(t *testing.T) {
	mk := map[string]func() *harness{
		"necromancer": func() *harness { h, _ := newNecro(t); return h },
		"sorceress":   func() *harness { return lightningHarness(t) },
	}
	for name, f := range mk {
		t.Run(name, func(t *testing.T) {
			h := f()
			var buf bytes.Buffer
			h.f.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
			clk := h.s
			in := SafetyInput{Life: 40, Max: 100}
			in.CastGuard.Mode = 1
			for i := 0; i < 20; i++ {
				in.Life = 40 - i
				h.f.noteCastRefused("test", "expected damage varying", in)
				clk.advance(250 * time.Millisecond)
			}
			if n := strings.Count(buf.String(), "portal cast refused"); n != 1 {
				t.Fatalf("one episode logged %d lines", n)
			}
			clk.advance(castRefusedGap + time.Second)
			h.f.noteCastRefused("test", "expected damage varying", in)
			if n := strings.Count(buf.String(), "portal cast refused"); n != 2 {
				t.Fatalf("second episode: %d lines", n)
			}
			if !strings.Contains(buf.String(), "prevRepeats=19") {
				t.Errorf("missing prevRepeats=19 in %q", buf.String())
			}
		})
	}
}
