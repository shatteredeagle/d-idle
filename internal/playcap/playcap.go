// Package playcap is the play-time cap of ADR 0036 item 6: one clock counted from the player's last action. At the cap the
// hero parks (the bot idles in town, a quest that runs is kept and resumes) until the player acts again. An auto-started
// quest is not a player action. Pure state with an injected clock; the bot, the watch routes and the launcher notification
// are wired in cmd/d2bot (playcapwire.go).
package playcap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	playcapdata "d2lod-bot/data/playcap"
)

// Schema is the schema field of the watch route's reply.
const Schema = "watch.playcap/1"

// maxStep bounds the time one Tick adds: a suspended machine or a stopped loop is not play time.
const maxStep = 2 * time.Minute

// saveEvery spaces the writes of the running clock; an action or a park writes at once.
const saveEvery = 30 * time.Second

// Minutes reads the shipped value (data/playcap/playcap.json). 0 means the cap is off.
func Minutes() (int, error) {
	var f struct {
		Minutes int `json:"minutes"`
	}
	if err := json.Unmarshal(playcapdata.JSON, &f); err != nil {
		return 0, fmt.Errorf("playcap data: %w", err)
	}
	if f.Minutes < 0 {
		return 0, fmt.Errorf("playcap data: minutes %d is negative", f.Minutes)
	}
	return f.Minutes, nil
}

// Step is one raise of the cap (ADR 0046 item 4): the cap is Minutes once the feat is held. Key is the account ledger's feat key
// (internal/automation Feat.Key: "boss_killed:andariel:0").
type Step struct {
	ID      string `json:"id"`
	Feat    Feat   `json:"feat"`
	Minutes int    `json:"minutes"`
}

// Feat is the feat of a step; the same three fields as the account ledger's.
type Feat struct {
	Kind       string `json:"kind"`
	Boss       string `json:"boss"`
	Difficulty int    `json:"difficulty"`
}

// Key is the ledger key of the feat.
func (f Feat) Key() string { return fmt.Sprintf("%s:%s:%d", f.Kind, f.Boss, f.Difficulty) }

// Ceiling is the highest cap any step may name (ADR 0046 item 4: 8 h, the overnight ceiling).
const Ceiling = 8 * 60

// Steps reads the step table of the shipped data, validated: ids unique, minutes above the base and at most the ceiling,
// each feat a boss_killed on a difficulty 0 to 2, and no step lower than an earlier one (the table climbs).
func Steps() ([]Step, error) {
	var f struct {
		Minutes int    `json:"minutes"`
		Steps   []Step `json:"steps"`
	}
	if err := json.Unmarshal(playcapdata.JSON, &f); err != nil {
		return nil, fmt.Errorf("playcap data: %w", err)
	}
	seen := map[string]bool{}
	prev := f.Minutes
	for _, s := range f.Steps {
		switch {
		case s.ID == "" || seen[s.ID]:
			return nil, fmt.Errorf("playcap data: step id %q is empty or repeated", s.ID)
		case s.Feat.Kind != "boss_killed" || s.Feat.Boss == "" || s.Feat.Difficulty < 0 || s.Feat.Difficulty > 2:
			return nil, fmt.Errorf("playcap data: step %q has an unsupported feat %+v", s.ID, s.Feat)
		case s.Minutes <= prev || s.Minutes > Ceiling:
			return nil, fmt.Errorf("playcap data: step %q minutes %d must climb above %d and stay within %d", s.ID, s.Minutes, prev, Ceiling)
		}
		seen[s.ID] = true
		prev = s.Minutes
	}
	return f.Steps, nil
}

// MinutesFor is the cap of a hero: base, raised to the highest step whose feat has says is held (by the hero or the account).
// base 0 (the cap is off) stays 0.
func MinutesFor(base int, steps []Step, has func(Feat) bool) int {
	if base <= 0 {
		return base
	}
	m := base
	for _, s := range steps {
		if s.Minutes > m && has(s.Feat) {
			m = s.Minutes
		}
	}
	return m
}

// SetMinutesFn makes the limit follow f (read at most every 30 s of the clock inside Tick, so a feat earned in play raises the
// cap within the minute). A raise never releases a parked hero: only the player's action does.
func (c *Cap) SetMinutesFn(f func() int) { c.mu.Lock(); c.minutesFn = f; c.mu.Unlock() }

func (c *Cap) refreshLocked(now time.Time) {
	if c.minutesFn == nil || now.Sub(c.checked) < saveEvery {
		return
	}
	c.checked = now
	if m := c.minutesFn(); m > 0 {
		c.limit = time.Duration(m) * time.Minute
	}
}

// View is what GET /api/playcap shows.
type View struct {
	Schema       string     `json:"schema"`
	Enabled      bool       `json:"enabled"`
	Minutes      int        `json:"minutes"`
	RemainingSec int        `json:"remainingSec"`
	Parked       bool       `json:"parked"`
	ParkedSince  *time.Time `json:"parkedSince,omitempty"`
}

type file struct {
	UsedSec  float64   `json:"usedSec"`
	Parked   bool      `json:"parked,omitempty"`
	ParkedAt time.Time `json:"parkedAt,omitempty"`
}

// Cap is the clock. The zero value is not usable; use New.
type Cap struct {
	mu     sync.Mutex
	limit  time.Duration // 0: off
	now    func() time.Time
	path   string
	used   time.Duration
	last   time.Time // the last Tick; zero until the first
	saved  time.Time
	parked bool
	since  time.Time
	onPark func()
	// minutesFn, when set, gives the current cap in minutes (the feat steps of ADR 0046); checked is its last read.
	minutesFn func() int
	checked   time.Time
}

// New returns a cap of minutes (0: off). A state file at path (may be "") carries the used time across restarts: time the
// app was closed does not count.
func New(minutes int, now func() time.Time, path string) *Cap {
	c := &Cap{limit: time.Duration(max(minutes, 0)) * time.Minute, now: now, path: path}
	if b, err := os.ReadFile(path); path != "" && err == nil {
		var f file
		if json.Unmarshal(b, &f) == nil {
			c.used = time.Duration(f.UsedSec * float64(time.Second))
			c.parked, c.since = f.Parked && c.limit > 0, f.ParkedAt
		}
	}
	return c
}

// SetOnPark installs the function called once each time the cap parks the hero (not again after a restart that finds the hero
// already parked: that park was announced before).
func (c *Cap) SetOnPark(f func()) { c.mu.Lock(); c.onPark = f; c.mu.Unlock() }

// Enabled says whether the cap can park at all.
func (c *Cap) Enabled() bool { return c != nil && c.limit > 0 }

// Act records a player action: the clock restarts and a parked hero is released. src names the action for the log only.
func (c *Cap) Act(src string) {
	if !c.Enabled() {
		return
	}
	c.mu.Lock()
	c.used, c.parked, c.since = 0, false, time.Time{}
	c.saveLocked(c.now())
	c.mu.Unlock()
}

// Tick adds the time since the last Tick to the clock while active (the hero is not under the player's own pause) and parks
// the hero at the cap. It reports whether the hero is parked now.
func (c *Cap) Tick(active bool) bool {
	if !c.Enabled() {
		return false
	}
	now := c.now()
	c.mu.Lock()
	if !c.last.IsZero() && active && !c.parked {
		d := min(max(now.Sub(c.last), 0), maxStep)
		c.used += d
	}
	c.last = now
	c.refreshLocked(now)
	var fire func()
	if !c.parked && c.used >= c.limit {
		c.parked, c.since = true, now
		fire = c.onPark
		c.saveLocked(now)
	} else if now.Sub(c.saved) >= saveEvery {
		c.saveLocked(now)
	}
	parked := c.parked
	c.mu.Unlock()
	if fire != nil {
		fire()
	}
	return parked
}

// Parked says whether the hero is parked now.
func (c *Cap) Parked() bool {
	if !c.Enabled() {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.parked
}

// View reports the clock.
func (c *Cap) View() View {
	v := View{Schema: Schema}
	if !c.Enabled() {
		return v
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	v.Enabled, v.Minutes, v.Parked = true, int(c.limit/time.Minute), c.parked
	if c.parked {
		since := c.since
		v.ParkedSince = &since
	} else {
		v.RemainingSec = int((c.limit - c.used).Round(time.Second) / time.Second)
	}
	return v
}

func (c *Cap) saveLocked(now time.Time) {
	c.saved = now
	if c.path == "" {
		return
	}
	b, _ := json.Marshal(file{UsedSec: c.used.Seconds(), Parked: c.parked, ParkedAt: c.since})
	if os.MkdirAll(filepath.Dir(c.path), 0o755) != nil {
		return
	}
	tmp := c.path + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, c.path)
	}
}
