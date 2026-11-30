package loot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/town/belt"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// Vault tabs at the ground stage (card tabwire; docs/design/vault-tabs-2026-11-28.md sections 5, 10, 11). With the knob
// loot.vaultTabs on, the recorder runs the placement chain of internal/vaultplace for every recordable drop: it PEEKS the
// floor item (`ground full` needs no walk), plans where it goes on the store's tabs and occupancy, and only then walks.
// A drop the main-tab filter refuses is ignored and a drop no tab can take is missed with reason nowhere; neither costs
// a step. A placed drop is committed with AddAt against the store version it was planned on; a lost race plans once
// more. What the bot picks up is today's looter: an item it picks up anyway is recorded first (record, then the pickup
// click), so the player's copy is in the vault and the bot's twin in the pack carries no player mark (invariant P1).

// SeenVaultNowhere is the seen event of the first drop with nowhere to go (the reveal trigger of card revealoverlay).
const SeenVaultNowhere = "vault_nowhere"

// MissNowhere is the reason on the `miss` line of a drop no tab could take.
const MissNowhere = "nowhere"

// vaultFillEvery is the window of the `vault fill` line (design 11: an hourly line).
const vaultFillEvery = time.Hour

// vaultSupplyTypes are never recorded (design 2: supplies and gold). S: item type codes of the game's type tree (gold,
// poti potions, scro scrolls, book tomes, key, bowq and xboq ammunition); U until read against the worker host's tables.
var vaultSupplyTypes = []string{"gold", "poti", "scro", "book", "key", "bowq", "xboq"}

// TabStore is the part of *vault.Store the tab chain uses. The recorder looks for it on the VaultRecorder.
type TabStore interface {
	TabsOn() bool
	Version() uint64
	Tabs() []vault.Tab
	Occupancy(tab string) (vault.Occupancy, error)
	Get(id string) (vault.Rec, bool)
	AddAt(it vault.Item, at *vault.At, ver uint64) (*vault.Rec, error)
	MissWhy(it vault.Item, reason string) error
}

var tabsTable struct {
	once sync.Once
	c    *vaultplace.Config
	p    *vaultplace.Placer
	err  error
}

// VaultTabsConfig is data/vault/tabs.json, parsed once: the only source of the tab geometry, the starting tabs and the
// stackable types.
func VaultTabsConfig() (*vaultplace.Config, error) {
	tabsTable.once.Do(func() {
		tabsTable.c, tabsTable.err = vaultplace.Parse(vaultdata.Tabs)
		if tabsTable.err == nil {
			tabsTable.p = vaultplace.New(tabsTable.c)
		}
	})
	return tabsTable.c, tabsTable.err
}

func vaultPlacer() (*vaultplace.Placer, error) {
	_, err := VaultTabsConfig()
	return tabsTable.p, err
}

// VaultTabOptions are the store options the table owns (vault.Options.StarterTabs and StackTypes).
func VaultTabOptions() (starters []vault.Tab, stackable []string, err error) {
	c, err := VaultTabsConfig()
	if err != nil {
		return nil, nil, err
	}
	for _, t := range c.StartTabs() {
		starters = append(starters, vault.Tab{ID: t.ID, Kind: t.Kind, Name: t.Name, Cols: t.Cols, Rows: t.Rows})
	}
	return starters, slices.Clone(c.Stackable), nil
}

// tabStore is the hero's store when it keeps tabs (loot.vaultTabs on); nil otherwise.
func (l *Looter) tabStore() TabStore {
	w := l.vault.w
	if w == nil || w.Store == nil {
		return nil
	}
	st, err := w.Store()
	if err != nil {
		return nil
	}
	ts, ok := st.(TabStore)
	if !ok || !ts.TabsOn() {
		return nil
	}
	return ts
}

// placerView adapts the store to the placer: its tabs in the player's order and the units of every tab (with the type
// chain of each record, which the currency caps count by), read after the version the plan is made against.
func placerView(ts TabStore) (ver uint64, tabs []vaultplace.Tab, lay vaultplace.Layout, err error) {
	ver = ts.Version()
	lay = vaultplace.Layout{}
	for _, t := range ts.Tabs() {
		pt := vaultplace.Tab{ID: t.ID, Kind: t.Kind, Name: t.Name, Cols: t.Cols, Rows: t.Rows,
			AffTier: vaultplace.Tier(t.AffTier), CapTier: t.CapTier}
		if len(t.Aff) > 0 && string(t.Aff) != "null" {
			var a vaultplace.Affinity
			if json.Unmarshal(t.Aff, &a) == nil {
				pt.Aff = &a
			}
		}
		tabs = append(tabs, pt)
		o, err := ts.Occupancy(t.ID)
		if err != nil {
			return 0, nil, nil, err
		}
		for _, p := range o.Items {
			var chain []string
			if r, ok := ts.Get(p.ID); ok {
				chain = r.Chain
			}
			lay[t.ID] = append(lay[t.ID], vaultplace.Unit{ID: p.ID, Hash: p.Hash, Code: p.Code, Types: chain,
				At: vaultplace.At{Tab: p.At.Tab, X: p.At.X, Y: p.At.Y, W: p.At.W, H: p.At.H, Slot: p.At.Slot}})
		}
	}
	return ver, tabs, lay, nil
}

// freeCells sums the free cells of the grid tabs (-1 when the store cannot say).
func freeCells(ts TabStore) int {
	n := 0
	for _, t := range ts.Tabs() {
		if !t.Grid() {
			continue
		}
		o, err := ts.Occupancy(t.ID)
		if err != nil {
			return -1
		}
		n += o.Tab.Cols*o.Tab.Rows - o.Used()
	}
	return n
}

// vaultRecordable: everything but gold, supplies and quest items is recorded with tabs on (design 3.1, 3.2).
func (l *Looter) vaultRecordable(u d2.Unit) bool {
	b := l.base(u.Class)
	if b == nil || u.Item == nil || l.e.Data == nil || b.Quest || QuestCode(b.Code) || belt.PotionKind(b) != belt.None {
		return false
	}
	for _, t := range merc.TypeChain(l.e.Data, b.Type) {
		if slices.Contains(vaultSupplyTypes, t) {
			return false
		}
	}
	return true
}

// doorFunc is a vaultplace.Door over a closure.
type doorFunc func(vaultplace.Item) bool

func (f doorFunc) Admit(it vaultplace.Item) bool { return f(it) }

// vaultDoor is the main tab's filter: scope vault of the hero's rule set (card filterscope), asked with the ground
// label and the real quality of the peek. A filter that is off, an engine failure or an unreadable item lets it in.
func (l *Looter) vaultDoor(u d2.Unit, s *d2.Snapshot, it vault.Item) vaultplace.Door {
	return doorFunc(func(vaultplace.Item) bool {
		ri, err := l.Rules().Item(u, ItemOpts{Place: lootrules.PlaceVault})
		if err != nil {
			return true
		}
		ri.Name = it.Name
		if q := ruleQuality[it.Quality]; q != "" {
			ri.Quality, ri.Hidden = q, ri.Hidden&^lootrules.HQuality
		}
		eng := l.engine
		if eng == nil {
			eng = DefaultEngine
		}
		cx := &lootrules.Ctx{}
		if s != nil && s.Player != nil {
			cx.Class, cx.CLvl = s.Player.Class.String(), s.Player.Level
		}
		d, err := eng.decide(&ri, cx)
		if err != nil {
			eng.fallback(l.e.Log, err)
			return true
		}
		return d.Action != lootrules.Ignore
	})
}

// tabPlan runs the drop chain for one peeked item.
func (l *Looter) tabPlan(ts TabStore, it vault.Item, u d2.Unit, s *d2.Snapshot) (vaultplace.Decision, uint64, error) {
	p, err := vaultPlacer()
	if err != nil {
		return vaultplace.Decision{}, 0, err
	}
	b := l.base(u.Class)
	if b == nil {
		return vaultplace.Decision{}, 0, fmt.Errorf("unit %d has an unknown base class %d", u.ID, u.Class)
	}
	ver, tabs, lay, err := placerView(ts)
	if err != nil {
		return vaultplace.Decision{}, 0, err
	}
	pi := vaultplace.Item{Code: it.Code, Types: it.Chain, Name: it.Name, Quality: it.Quality, Hash: vault.ContentHash(it.Raw)}
	return p.Plan(pi, vaultplace.Footprint{W: b.Width, H: b.Height}, tabs, lay, l.vaultDoor(u, s, it)), ver, nil
}

// vaultTabOne is the recorder with tabs on. pick: the looter picks the item up right after (record then pickup); then no
// walk happens here, a failure is only logged and never stops the pickup, and the unit is remembered in tabbed.
func (l *Looter) vaultTabOne(ctx context.Context, c cand, o PickOpts, ts TabStore, pick bool) (recorded bool, err error) {
	if o.Abort != nil && o.Abort() {
		return false, errAborted
	}
	s, err := l.hand.Fresh()
	if err != nil {
		return false, err
	}
	u, on := groundItem(s, c.u.ID)
	if !on {
		return false, errGone
	}
	fail := func(f *vaultFall) (bool, error) {
		if pick {
			l.tabSettle(u, true)
			l.vaultOnce("tabpick:"+f.why, "vault tabs: "+f.why+"; the item is picked up without a record (logged once)", "item", c.name, "err", f.err)
			return false, nil
		}
		return l.vaultFallback(c, u, f)
	}
	it, err := l.vaultPeek(ctx, c, u, s)
	var vf *vaultFall
	if errors.As(err, &vf) {
		return fail(vf)
	} else if err != nil {
		return false, err
	}
	walked := pick
	for try := 0; ; try++ {
		dec, ver, err := l.tabPlan(ts, it, u, s)
		if err != nil {
			return fail(&vaultFall{"tab plan failed", err})
		}
		switch dec.Outcome {
		case vaultplace.Ignore:
			l.tabSettle(u, pick)
			l.tabFillNote(ts, "ignored", 0)
			return false, nil
		case vaultplace.Nowhere:
			l.tabSettle(u, pick)
			l.tabNowhere(ts, u, it, dec.Why)
			return false, nil
		case vaultplace.Place:
		default:
			return fail(&vaultFall{"tab plan answered " + dec.Outcome.String(), nil})
		}
		if !walked {
			if err := l.vaultWalk(ctx, u, s); err != nil {
				return false, err
			}
			walked = true
		}
		a := dec.At
		at := vault.At{Tab: a.Tab, X: a.X, Y: a.Y, W: a.W, H: a.H, Slot: a.Slot}
		_, err = ts.AddAt(it, &at, ver)
		// The player moved something while the bot walked: plan once more. A fresh store's version is 0, which AddAt reads
		// as "no check", so a position taken in between answers ErrPlace instead of ErrStale.
		if (errors.Is(err, vault.ErrStale) || errors.Is(err, vault.ErrPlace)) && try == 0 {
			continue
		}
		if err != nil {
			return fail(&vaultFall{"tab record failed", err})
		}
		l.tabSettle(u, pick)
		cells := 0
		if a.Slot == "" && !dec.Stack {
			cells = a.W * a.H
		}
		v := &l.vault
		v.mu.Lock()
		v.recorded++
		v.mu.Unlock()
		l.tabFillNote(ts, "recorded", cells)
		return true, nil
	}
}

// tabSettle remembers a unit the chain has answered, so it is not peeked again in this game.
func (l *Looter) tabSettle(u d2.Unit, pick bool) {
	v := &l.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	v.init()
	if pick {
		v.tabbed[keyOf(u)] = true
	} else {
		v.done[keyOf(u)] = true
	}
}

// tabNowhere counts a drop no tab can take: one `miss` line with reason nowhere per floor unit, and the first one of the
// process sends the seen event (the ladder keeps the reveal once it fired).
func (l *Looter) tabNowhere(ts TabStore, u d2.Unit, it vault.Item, why string) {
	v := &l.vault
	v.mu.Lock()
	v.init()
	first := !v.missed[keyOf(u)]
	v.missed[keyOf(u)] = true
	seen := first && !v.nowhere
	if seen {
		v.nowhere = true
	}
	v.mu.Unlock()
	if !first {
		return
	}
	_ = ts.MissWhy(it, MissNowhere)
	l.e.Log.Info("vault tabs: nowhere to put a drop, it stays on the ground", "item", it.Name, "why", why)
	if w := v.w; seen && w != nil {
		if w.SeenMiss != nil {
			w.SeenMiss(SeenVaultNowhere, l.missInfo(u, it))
		} else if w.Seen != nil {
			w.Seen(SeenVaultNowhere)
		}
	}
	l.tabFillNote(ts, "missed", 0)
}

// missInfo describes the floor unit of a nowhere miss for the reveal animation (the footprint is the base item's).
func (l *Looter) missInfo(u d2.Unit, it vault.Item) SeenMiss {
	m := SeenMiss{Name: it.Name, Quality: QualityName(it.Quality), HasPos: true, X: u.X, Y: u.Y}
	if b := l.base(u.Class); b != nil {
		m.W, m.H = b.Width, b.Height
	}
	if s, err := l.hand.Fresh(); err == nil && s != nil && s.Player != nil {
		m.HeroX, m.HeroY = s.Player.X, s.Player.Y
	}
	return m
}

// tabFill is the running window of the `vault fill` line.
type tabFill struct {
	start                                    time.Time
	cells, recorded, missed, ignored, closed int
}

// VaultFill is the pacing of the vault tabs (design 11): rates over the window, the free cells of the grid tabs and the
// hours until they are full at the window's cell rate (-1: nothing filled yet).
type VaultFill struct {
	Hours        float64 `json:"hours"`
	CellsPerH    float64 `json:"cellsPerHour"`
	RecordedPerH float64 `json:"recordedPerHour"`
	MissedPerH   float64 `json:"missedPerHour"`  // reason nowhere
	IgnoredPerH  float64 `json:"ignoredPerHour"` // the main tab's filter
	FreeCells    int     `json:"freeCells"`
	HoursToFull  float64 `json:"hoursToFull"`
}

func (f *tabFill) view(now time.Time, free int) VaultFill {
	h := 0.0
	if !f.start.IsZero() {
		h = now.Sub(f.start).Hours()
	}
	rate := func(n int) float64 {
		if h <= 0 {
			return 0
		}
		return float64(n) / h
	}
	out := VaultFill{Hours: h, CellsPerH: rate(f.cells), RecordedPerH: rate(f.recorded), MissedPerH: rate(f.missed),
		IgnoredPerH: rate(f.ignored), FreeCells: free, HoursToFull: -1}
	if out.CellsPerH > 0 && free >= 0 {
		out.HoursToFull = float64(free) / out.CellsPerH
	}
	return out
}

// tabFillNote counts one outcome and writes the `vault fill` line when the window is over.
func (l *Looter) tabFillNote(ts TabStore, kind string, cells int) {
	v := &l.vault
	v.mu.Lock()
	now := v.clock()
	f := &v.fill
	if f.start.IsZero() {
		f.start = now
	}
	switch kind {
	case "recorded":
		f.recorded++
		f.cells += cells
	case "missed":
		f.missed++
	case "ignored":
		f.ignored++
	}
	if now.Sub(f.start) < vaultFillEvery {
		v.mu.Unlock()
		return
	}
	done := *f
	*f = tabFill{start: now}
	v.mu.Unlock()
	view := done.view(now, freeCells(ts))
	v.mu.Lock()
	v.lastFill = &view
	v.mu.Unlock()
	l.e.Log.Info("vault fill", "cells_h", round1(view.CellsPerH), "recorded_h", round1(view.RecordedPerH),
		"missed_h", round1(view.MissedPerH), "ignored_h", round1(view.IgnoredPerH), "free_cells", view.FreeCells,
		"hours_to_full", round1(view.HoursToFull))
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

// tabCandidates applies tabs to the candidate list: an item the bot picks up anyway is marked for record-then-pickup,
// and a recordable item today's looter leaves (filtered, not worth selling, no pack room) becomes a record-only
// candidate: the chain decides whether the bot walks to it. A caller's minimum priority or gold-only call adds none.
func (l *Looter) tabCandidates(s *d2.Snapshot, o PickOpts, out []cand, skipped []Skipped, cx, cy float64) ([]cand, []Skipped) {
	if l.tabStore() == nil {
		return out, skipped
	}
	v := &l.vault
	v.mu.Lock()
	v.init()
	settled := func(u d2.Unit) bool { k := keyOf(u); return v.done[k] || v.fell[k] || v.tabbed[k] }
	for i := range out {
		if !out[i].vault && !settled(out[i].u) && l.vaultRecordable(out[i].u) {
			out[i].record = true
		}
	}
	if o.MinPrio > 0 || o.GoldOnly {
		v.mu.Unlock()
		return out, skipped
	}
	ground := map[uint32]d2.Unit{}
	for _, u := range s.Ground {
		ground[u.ID] = u
	}
	kept := skipped[:0:0]
	for _, sk := range skipped {
		u, ok := ground[sk.ID]
		leave := strings.HasPrefix(sk.Why, "filtered") || sk.Why == "not worth selling" || sk.Why == "no room"
		if !ok || !leave || settled(u) || !l.vaultRecordable(u) {
			kept = append(kept, sk)
			continue
		}
		d := math.Hypot(float64(u.X)-cx, float64(u.Y)-cy)
		out = append(out, cand{u: u, dist: d, name: sk.Name, gold0: s.Player.Gold, vault: true,
			v: Verdict{Action: Keep, Tier: "C", Rule: "vault-tabs", Reason: "recorded in the vault tabs, left on the ground"}})
	}
	v.mu.Unlock()
	return out, kept
}
