package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/playcap"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/watch"
)

// The play-time cap (ADR 0036 item 6, internal/playcap, data/playcap/playcap.json): one clock counted from the player's last
// action. A measured run (D2BOT_RUN) wires none, so a lab, soak or gate hero never parks; the player stand-in of those runs
// is the lab's job (ADR 0036 item 7). The notification is the launcher's: while parked the dashboard's glance carries a
// "Parked: waiting for you" row, and the launcher's monitor pings a new row of that kind once (cmd/didlebundle/monitor.go).

// newPlayCap builds the cap and hands its gate to the runner. nil: none (a measured run, no runner, minutes 0 or unreadable
// data, which is logged).
func newPlayCap(r *bot.Runner, stateDir string, now func() time.Time, log *slog.Logger) *playcap.Cap {
	if r == nil || os.Getenv("D2BOT_RUN") != "" {
		return nil
	}
	min, err := playcap.Minutes()
	if err != nil {
		if log != nil {
			log.Warn("play-time cap off: " + err.Error())
		}
		return nil
	}
	if min == 0 {
		return nil
	}
	path := ""
	if stateDir != "" {
		path = filepath.Join(stateDir, "playcap.json")
	}
	c := playcap.New(min, now, path)
	if log != nil {
		c.SetOnPark(func() {
			log.Info(fmt.Sprintf("play-time cap: %d min without a player action, the hero parks in town and waits for you", min))
		})
	}
	r.SetPlayCap(c)
	return c
}

type playCapDesk struct{ c *playcap.Cap }

func (d playCapDesk) View() any      { return d.c.View() }
func (d playCapDesk) Act(src string) { d.c.Act(src) }

var _ watch.PlayCapDesk = playCapDesk{}

// capDesk is the desk for the watch routes; nil without a cap.
func capDesk(c *playcap.Cap) watch.PlayCapDesk {
	if c == nil {
		return nil
	}
	return playCapDesk{c}
}

func init() {
	glanceExtra = append(glanceExtra, func(src *watch.GlanceSources, d glanceDeps) {
		if d.PlayCap == nil {
			return
		}
		prev := src.Needs
		src.Needs = func() []watch.GlanceNeed {
			var out []watch.GlanceNeed
			if prev != nil {
				out = prev()
			}
			if n, ok := playCapNeed(d.PlayCap(), parkHintFn(d.Quests)); ok {
				out = append(out, n)
			}
			return out
		}
	})
}

// parkHintFn is the hint source: the quest board's next quest, the generic text without a board.
func parkHintFn(quests func() *questboard.Desk) func() string {
	return func() string {
		if quests != nil {
			if qd := quests(); qd != nil {
				return qd.ParkHint()
			}
		}
		return questboard.ParkHintGeneric
	}
}

// playCapSoonSec is how long before the cap the dashboard starts to say so (an info row: no notification).
const playCapSoonSec = 10 * 60

// playCapNeed is the Needs you row of the cap. Parked: a warn row (the launcher notifies once for a new id) that says what
// resumes the hero; the last minutes before the cap: an info row with the time left. ok is false otherwise.
func playCapNeed(c *playcap.Cap, hint func() string) (watch.GlanceNeed, bool) {
	v := c.View()
	switch {
	case !v.Enabled:
		return watch.GlanceNeed{}, false
	case v.Parked:
		return watch.GlanceNeed{ID: "playcap:parked", Kind: "playcap", Sev: "warn", Text: "Parked: waiting for you",
			Sub:     hint(),
			Actions: []watch.GlanceVerb{{Label: "Resume", Post: watch.PlayCapResumeRoute, Body: []byte(`{}`)}}}, true
	case v.RemainingSec <= playCapSoonSec:
		return watch.GlanceNeed{ID: "playcap:soon", Kind: "playcap", Sev: "info", Text: fmt.Sprintf("The hero checks in at the cap in %d min", (v.RemainingSec+59)/60),
			Sub: "any tap on the dashboard restarts the clock", Actions: []watch.GlanceVerb{}}, true
	}
	return watch.GlanceNeed{}, false
}
