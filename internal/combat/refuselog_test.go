package combat

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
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
