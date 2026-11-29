// Package appetite is the bot's pickup appetite: a two-state band (Hungry, Sated) on WEALTH with hysteresis
// (docs/design/loot-vault-player-agency-2026-11-28.md section 6). It is pure: callers hand in gold and costs.
// Nothing here is a player control, and nothing here changes what the looter picks up yet; the state is shown on the
// dashboard (internal/watch/appetite.go) and later read by the Porter cards.
package appetite

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// State is the appetite: Hungry gathers sellable things, Sated travels light.
type State int

const (
	Hungry State = iota // a new hero starts here (S: its stash is empty)
	Sated
)

func (s State) String() string {
	if s == Sated {
		return "sated"
	}
	return "hungry"
}

// Label is the one status line the dashboard shows. No number, no threshold.
func (s State) Label() string {
	if s == Sated {
		return "Loot: travelling light"
	}
	return "Loot: gathering to sell"
}

// Costs are upkeep gold amounts from the town's own functions (internal/town/appetitecosts.go).
type Costs struct {
	Repair int // repairing the worn gear
	Shop   int // potions and scrolls
	Revive int // the mercenary revive
}

func (c Costs) Total() int { return c.Repair + c.Shop + c.Revive }

// Config is the band data (band.json). Lines are in upkeep cycles with a floor in gold each.
type Config struct {
	Tag        string  `json:"tag"`
	LowCycles  float64 `json:"lowCycles"`
	HighCycles float64 `json:"highCycles"`
	LowFloor   int     `json:"lowFloor"`
	HighFloor  int     `json:"highFloor"`
}

//go:embed band.json
var bandJSON []byte

// Default is the embedded band data; it panics on a malformed file (a build-time mistake, covered by a test).
func Default() Config {
	var c Config
	if err := json.Unmarshal(bandJSON, &c); err != nil {
		panic("appetite: band.json: " + err.Error())
	}
	return c
}

// Validate refuses lines that cannot make a band.
func (c Config) Validate() error {
	if c.LowCycles <= 0 || c.HighCycles <= c.LowCycles || c.LowFloor < 0 || c.HighFloor < c.LowFloor {
		return fmt.Errorf("appetite: bad band %+v: want 0 < lowCycles < highCycles and 0 <= lowFloor <= highFloor", c)
	}
	return nil
}

// Wealth is the stash gold minus the upcoming costs minus the bot's own reserve (gold the bot never spends is not
// wealth). Purse gold is not an input on purpose: it is lost on death and kept small by banking. May be negative.
func Wealth(stashGold int, upcoming Costs, reserve int) int {
	return stashGold - upcoming.Total() - max(reserve, 0)
}

// Lines returns the low and high gold lines for a cycle (the worst-case cost of one full upkeep round). The high line
// is always above the low one.
func (c Config) Lines(cycle Costs) (low, high int) {
	n := cycle.Total()
	low = max(int(c.LowCycles*float64(n)), c.LowFloor)
	high = max(int(c.HighCycles*float64(n)), c.HighFloor)
	return low, max(high, low+1)
}

// Band holds the state between evaluations.
type Band struct {
	mu    sync.Mutex
	cfg   Config
	state State
	since time.Time
}

// New returns a Hungry band.
func New(cfg Config) (*Band, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Band{cfg: cfg}, nil
}

// Update re-evaluates at a town visit or after a player sale (never during a fight; the caller decides when). Below the
// low line turns Hungry, above the high line turns Sated, in between keeps the state.
func (b *Band) Update(now time.Time, wealth int, cycle Costs) State {
	b.mu.Lock()
	defer b.mu.Unlock()
	low, high := b.cfg.Lines(cycle)
	next := b.state
	switch {
	case wealth < low:
		next = Hungry
	case wealth > high:
		next = Sated
	}
	if next != b.state || b.since.IsZero() {
		b.state, b.since = next, now
	}
	return b.state
}

// View is what the dashboard gets: the state and when it began, nothing else.
type View struct {
	State string    `json:"state"`
	Label string    `json:"label"`
	Since time.Time `json:"since"`
}

// State returns the current state.
func (b *Band) State() State { b.mu.Lock(); defer b.mu.Unlock(); return b.state }

// View snapshots the band for the status payload.
func (b *Band) View() View {
	b.mu.Lock()
	defer b.mu.Unlock()
	return View{State: b.state.String(), Label: b.state.Label(), Since: b.since}
}
