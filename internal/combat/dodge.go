package combat

import (
	"fmt"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// Curse awareness, and the per-fight telemetry line (docs/difficulty.md P2/P3).
// Nothing here is called by the fight loop yet; the wiring points are listed in docs/difficulty.md "Wiring (MISSILES)".

var curseIDs = d2.DefaultCurseIDs

// threatTable is the missile threat table of the loaded data (threat.go); nil until SetTables ran with a DB.
var threatTable ThreatTable

// SetTables resolves the curse state ids and the missile names from the loaded data tables. A nil DB keeps the S
// defaults.
func SetTables(db *data.DB) {
	curseIDs, threatTable = d2.DefaultCurseIDs, nil
	setDangerTables(nil)
	if db == nil {
		return
	}
	curseIDs = d2.ResolveCurseIDs(func(name string) (int, bool) {
		if s := db.StateByName(name); s != nil {
			return s.ID, true
		}
		return 0, false
	})
	threatTable = BuildThreatTable(db)
	setDangerTables(db)
}

// CurseDanger raises a pack danger when the player carries an enemy curse: Amplify Damage, Decrepify, Iron Maiden and
// Weaken make any pack at least DangerElite, Lower Resist too (resists drop, so the elemental affixes hit harder).
// The state ids are S until ResolveCurseIDs ran against states.txt.
func CurseDanger(p *d2.Player, danger int) int {
	if p != nil && p.Curses(curseIDs).Any() {
		return max(danger, DangerElite)
	}
	return danger
}

// CurseRetreat reports whether the bot should back off and drink: Amplify Damage (+100% physical damage taken) or
// Iron Maiden (reflects damage) is on the player and life is below pct. Zero pct disables it.
func CurseRetreat(p *d2.Player, pct int) bool {
	if p == nil || pct <= 0 || p.MaxLife <= 0 {
		return false
	}
	c := p.Curses(curseIDs)
	return (c.Amplify || c.IronMaiden) && p.Life*100 < pct*p.MaxLife
}

// FightTelemetry accumulates one fight for the soak report: kills, damage taken, potions, sidesteps.
type FightTelemetry struct {
	Area, Diff int
	Danger     int
	Kills      int
	Potions    int
	Dodges     int
	Casts      int // attack casts
	Kites      int // kite steps
	Approaches int // moves to get in range
	Novas      int // Frost Nova casts on a crowd
	Forced     int // casts forced by the watchdog
	Starved    int // watchdog lines where an attack was too dear for the mana pool
	Damage     int // sum of life drops between samples (healing is not netted out)
	MinLifePct int
	End        string // why the fight ended (see noteEnd), empty until it did
	Remaining  int    // hostiles still alive in the clear scope at the end
	LifePct    int    // life and mana share at the end
	ManaPct    int
	last       int
	have       bool
}

func perSec(n int, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return float64(n) / d.Seconds()
}

// Sample feeds one player reading; life drops add to Damage.
func (t *FightTelemetry) Sample(p *d2.Player) {
	if p == nil || p.MaxLife <= 0 {
		return
	}
	pc := p.Life * 100 / p.MaxLife
	if !t.have || pc < t.MinLifePct {
		t.MinLifePct = pc
	}
	if t.have && p.Life < t.last {
		t.Damage += t.last - p.Life
	}
	t.last, t.have = p.Life, true
}

// Finish copies the counters of a ClearResult and returns the telemetry line.
func (t *FightTelemetry) Finish(res ClearResult) string {
	t.Kills, t.Potions = res.Kills, res.Potions
	// end reason and what was left ride behind the stable Line fields (older parsers read key=value pairs)
	return fmt.Sprintf("%s end=%s remaining=%d life=%d mana=%d", t.Line(res.Elapsed), t.End, t.Remaining, t.LifePct, t.ManaPct)
}

// Line is a single key=value log line, stable for the soak report parser.
func (t *FightTelemetry) Line(elapsed time.Duration) string {
	return fmt.Sprintf("fight area=%d diff=%d danger=%d kills=%d damage=%d minlife=%d potions=%d dodges=%d sec=%d casts=%d kites=%d approaches=%d novas=%d forced=%d castsPerSec=%.2f",
		t.Area, t.Diff, t.Danger, t.Kills, t.Damage, t.MinLifePct, t.Potions, t.Dodges, int(elapsed.Seconds()), t.Casts, t.Kites, t.Approaches,
		t.Novas, t.Forced, perSec(t.Casts, elapsed))
}
