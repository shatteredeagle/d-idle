package bot

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// The death-rate pause ends by itself only with bot.deathPauseResumeMin set (default 30 since 2026-12-28; an explicit 0 never resumes).
func TestDeathPauseResumeKnob(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			min     int
			resumed bool
		}{{-1, true}, {0, false}, {30, true}} { // -1 = the shipped default
			g := newRig(t, func(_ *Config, _ *Deps, tu *env.Tuning) {
				tu.Bot.PauseDeathsPerHour = 2
				tu.Bot.SpiralDeaths = 99
				if tc.min >= 0 {
					tu.Bot.DeathPauseResumeMin = tc.min
				}
			})
			buf := &bytes.Buffer{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			g.w.set(func(w *world) { w.class = class })
			g.r.mu.Lock()
			gl := farm("Blood Moor")
			g.r.goal = &gl
			g.r.mu.Unlock()
			dieAt(g, -time.Minute, 2)
			dieAt(g, 0, 2)
			if !g.r.isSelfPaused() || !strings.Contains(buf.String(), "paused after too many deaths") {
				t.Fatalf("%v knob %d: not paused", class, tc.min)
			}
			g.clock.Sleep(29 * time.Minute)
			if g.r.autoResumed() {
				t.Fatalf("%v knob %d: resumed early", class, tc.min)
			}
			g.clock.Sleep(600 * time.Minute)
			if got := g.r.autoResumed(); got != tc.resumed || g.r.isSelfPaused() == tc.resumed {
				t.Fatalf("%v knob %d: resumed=%v paused=%v", class, tc.min, got, g.r.isSelfPaused())
			}
			if tc.resumed {
				if !strings.Contains(buf.String(), "self pause ended by timeout") {
					t.Fatalf("%v: no timeout line", class)
				}
				dieAt(g, 0, 2) // the clock moved 10 h: two fresh deaths make the second round
				dieAt(g, 0, 2)
				if !g.r.isSelfPaused() {
					t.Fatalf("%v: no second pause round", class)
				}
				g.clock.Sleep(31 * time.Minute)
				if !g.r.autoResumed() {
					t.Fatalf("%v: second round did not resume", class)
				}
			}
		}
	}
}
