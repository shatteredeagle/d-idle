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
