package loot

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"sync"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/town/hand"
	"d2lod-bot/internal/vault"
)

// The Ethereal Vault at the ground stage (docs/vault.md, slice V3 of docs/design/loot-vault-2026-11-16.md): for an item
// the Vault preset says `vault`, the looter walks next to it as for a pickup, PEEKS it (`ground full`), records it in the
// vault store and sends no pickup click: no pack space is used and the item stays on the floor. On by default (loot.vault was graduated 2026-11-28, card ledexec);
// it does nothing without the vault verbs of the backend and never runs in a measured run (D2BOT_RUN).

// VaultRecorder is the part of *vault.Store the looter uses.
type VaultRecorder interface {
	Add(vault.Item) (*vault.Rec, error)
	Miss(vault.Item) error // a drop that could not be recorded because the vault is full (the page counts them)
}

// VaultWiring connects a Looter to the fork verbs and the hero's vault store.
type VaultWiring struct {
	API    d2dctl.VaultAPI
	Store  func() (VaultRecorder, error) // opened lazily, once the hero is known
	Notice func(text string)             // a Needs-you info line (called once per state change); may be nil
	// Seen sends a seen event to the unlock ladder (vault tabs: SeenVaultNowhere, the reveal trigger); may be nil.
	Seen func(what string)
	// SeenMiss is Seen with the drop behind it (card revealanim): the item, its footprint and its place on the ground.
	// When set it is used instead of Seen for the first nowhere miss; nil keeps the older payload-free event.
	SeenMiss func(what string, m SeenMiss)
}

// SeenMiss is what the reveal animation needs of the first drop with nowhere to go. Version 1; additive.
type SeenMiss struct {
	Name, Quality string
	W, H          int // footprint in inventory cells (0: unknown)
	HasPos        bool
	X, Y          int // the item's position on the ground, map subtiles
	HeroX, HeroY  int // the hero's position, map subtiles
}

// vaultBlockedFor is how long a full vault stays blocked before one more insert is tried (a discard may have freed room).
const vaultBlockedFor = 2 * time.Minute

// vaultKey names one floor unit: unit ids repeat from game to game, the spot tells them apart.
type vaultKey struct {
	id   uint32
	x, y int
}

func keyOf(u d2.Unit) vaultKey { return vaultKey{u.ID, u.X, u.Y} }

type vaultState struct {
	mu       sync.Mutex
	w        *VaultWiring
	checked  bool   // caps were read
	inert    string // why the feature is off for this process ("" = working)
	blocked  time.Time
	noticed  bool              // the full notice of this episode went out (cleared by the next record)
	done     map[vaultKey]bool // recorded or duplicate: never walk to it again
	fell     map[vaultKey]bool // peek or record failed: today's pickup decision applies
	missed   map[vaultKey]bool // counted as a missed drop (vault full): once per floor unit
	tabbed   map[vaultKey]bool // vault tabs: a picked-up item already went through the chain (vaulttabs.go)
	fill     tabFill           // vault tabs: the running window of the `vault fill` line
	lastFill *VaultFill        // vault tabs: the last closed window
	nowhere  bool              // vault tabs: the seen event vault_nowhere went out in this process
	logged   map[string]bool
	recorded int
	dups     int
	fallback int
	eng      *Engine
	engAll   bool
	now      func() time.Time
	measured func() bool
}

func (v *vaultState) init() {
	if v.done == nil {
		v.done, v.fell, v.logged = map[vaultKey]bool{}, map[vaultKey]bool{}, map[string]bool{}
	}
	if v.missed == nil {
		v.missed = map[vaultKey]bool{}
	}
	if v.tabbed == nil {
		v.tabbed = map[vaultKey]bool{}
	}
}

// measuredRun is the existing measured-run detection (gates, soaks, baselines and drills set D2BOT_RUN; see
// cmd/d2bot/gearpolicy.go and invverbs.go).
func measuredRun() bool { return os.Getenv("D2BOT_RUN") != "" }

// UseVault wires the vault verbs and store. Without it the vault does nothing.
func (l *Looter) UseVault(w *VaultWiring) {
	l.vault.mu.Lock()
	l.vault.w = w
	l.vault.mu.Unlock()
}

// SetVaultSeams replaces the clock and the measured-run test (tests).
func (l *Looter) SetVaultSeams(now func() time.Time, measured func() bool) {
	l.vault.mu.Lock()
	l.vault.now, l.vault.measured = now, measured
	l.vault.mu.Unlock()
}

func (v *vaultState) clock() time.Time {
	if v.now != nil {
		return v.now()
	}
	return time.Now()
}

func (v *vaultState) isMeasured() bool {
	if v.measured != nil {
		return v.measured()
	}
	return measuredRun()
}

// once logs and returns true the first time key is seen.
func (l *Looter) vaultOnce(key, msg string, kv ...any) {
	v := &l.vault
	v.init()
	if v.logged[key] {
		return
	}
	v.logged[key] = true
	if l.e != nil && l.e.Log != nil {
		l.e.Log.Info(msg, kv...)
	}
}

func (l *Looter) vaultNotice(text string) {
	if w := l.vault.w; w != nil && w.Notice != nil {
		w.Notice(text)
	}
}

// vaultOn is the cheap gate: the wiring, the measured-run rule, a working fork. It never talks to the game.
func (l *Looter) vaultOn() bool {
	if l == nil || l.e == nil || l.e.Tune == nil {
		return false
	}
	v := &l.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	v.init()
	switch {
	case v.w == nil:
		l.vaultOnce("nowire", "the vault is on but this backend has no vault verbs: pickups work as before")
		return false
	case v.isMeasured():
		l.vaultOnce("measured", "the vault is forced off: a measured run is in progress (D2BOT_RUN)")
		return false
	}
	return v.inert == ""
}

// vaultCheck reads the fork's caps once; a build without the peek verb makes the feature inert for good (a Needs-you
// info line, no stall). A transport error leaves the check for the next call.
func (l *Looter) vaultCheck(ctx context.Context) {
	if !l.vaultOn() {
		return
	}
	v := &l.vault
	v.mu.Lock()
	if v.checked {
		v.mu.Unlock()
		return
	}
	api := v.w.API
	v.mu.Unlock()
	caps, err := api.VaultCaps(ctx)
	v.mu.Lock()
	defer v.mu.Unlock()
	switch {
	case err != nil: // not final: the next pickUp call asks again, a failing peek falls back per item
		l.vaultOnce("caps", "vault caps unreadable; pickups work as before for now", "err", err)
	case !caps.GroundFull:
		v.checked, v.inert = true, "verbs absent"
		l.vaultOnce("verbs", "the vault is inert: this d2d build lacks the vault verbs (start d2d with --vault-verbs)")
		l.vaultNotice("The vault is on, but this d2d build has no vault verbs. Looting works as before.")
	default:
		v.checked = true
	}
}

// VaultInfo is the visible state of the vault feature for the Needs-you row and the dashboard.
type VaultInfo struct {
	Active   bool   `json:"active"`
	Inert    string `json:"inert,omitempty"`   // why it is off ("verbs absent", "measured run")
	Blocked  bool   `json:"blocked,omitempty"` // over capacity: new records are stopped
	Recorded int    `json:"recorded"`
	Dups     int    `json:"dups"`
	Fallback int    `json:"fallback"` // peeks that failed and fell back to the pickup decision
	// Fill is the pacing of the vault tabs (loot.vaultTabs): the running window of the `vault fill` line; nil with tabs off.
	Fill *VaultFill `json:"fill,omitempty"`
}

// VaultInfo reports the state.
func (l *Looter) VaultInfo() VaultInfo {
	on := l.vaultOn()
	var ts TabStore
	if on {
		ts = l.tabStore()
	}
	v := &l.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	in := VaultInfo{Active: on, Inert: v.inert, Recorded: v.recorded, Dups: v.dups, Fallback: v.fallback}
	if !on && l.e != nil && l.e.Tune != nil && v.w != nil && v.isMeasured() {
		in.Inert = "measured run"
	}
	in.Blocked = !v.blocked.IsZero() && v.clock().Before(v.blocked)
	if ts != nil {
		f := v.fill.view(v.clock(), freeCells(ts))
		in.Fill = &f
	}
	return in
}

func (l *Looter) vaultBlockedNow() bool {
	v := &l.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	return !v.blocked.IsZero() && v.clock().Before(v.blocked)
}

func (l *Looter) vaultSeen(u d2.Unit) (done, fell bool) {
	v := &l.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	v.init()
	k := keyOf(u)
	return v.done[k], v.fell[k]
}

// vaultEngine is the engine of the Vault preset, rebuilt when the record-everything toggle changes.
func (l *Looter) vaultEngine() *Engine {
	all := l.e.Tune.Loot.VaultAll != 0
	v := &l.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.eng == nil || v.engAll != all {
		v.eng, v.engAll = NewEngine(lootrules.VaultPreset(all)), all
	}
	return v.eng
}

// VaultDecision is the ground decision with the vault on: the Vault preset's verdict in the pickit's vocabulary, with
// vault=true when the preset says record it. ok=false (no pass, vault off, engine failed) keeps today's verdict.
func (p *ShadowPass) VaultDecision(u d2.Unit, stats d2.Stats) (vaulted bool, v Verdict, ok bool) {
	if p == nil || !p.vault || u.Item == nil {
		return false, v, false
	}
	it, err := p.item(ShadowGround, u, "", false, stats)
	if err == nil {
		it.Place = lootrules.PlaceGround
		eng := p.l.vaultEngine()
		var d lootrules.Decision
		if d, err = eng.decide(&it, p.cx); err == nil {
			if d.Action == lootrules.Vault {
				return true, Verdict{Action: Keep, Tier: d.Tier, Prio: d.Prio, Rule: d.Rule, Reason: d.Why}, true
			}
			return false, p.groundVerdict(d), true
		}
		eng.fallback(p.l.e.Log, err)
	}
	return false, v, false
}

// vaultPoorPick is the poor-mode rule of the vault (docs/vault.md, gold flow; loot.vaultPoorPickup): a hero below
// loot.poorGoldBelow gold takes an item worth loot.poorMinSell or more instead of only recording it, so it can earn the
// money for repairs and potions. An item today's pickit wants anyway keeps that verdict. Both thresholds are the knobs of
// today's poor mode, not new numbers.
func (l *Looter) vaultPoorPick(today Verdict, b *data.ItemBase, u d2.Unit, c Ctx) (Verdict, bool) {
	t := &l.e.Tune.Loot
	if t.VaultPoorPickup == 0 || b == nil || u.Item == nil || b.Quest || c.Gold >= l.poorBelow() {
		return Verdict{}, false
	}
	if today.Action == Keep {
		return today, true
	}
	if SellValue(l.e.Data, b, u.Item, 0) < t.PoorMinSell {
		return Verdict{}, false
	}
	return Verdict{Action: Sell, Tier: "B", Prio: 3, Rule: poorRule, Reason: "poor: the vault would only record it, it sells for gold", Take: true}, true
}

var (
	errVaultRetry = errors.New("loot: vault state changed, listing again") // not a failure of the item
)

// vaultFall is a peek or record failure after which the item falls back to the pickup decision.
type vaultFall struct {
	why string
	err error
}

func (f *vaultFall) Error() string { return "vault: " + f.why }

// vaultFallback remembers the floor unit as fallen back (today's pickup decision applies to it) and logs once per reason.
func (l *Looter) vaultFallback(c cand, u d2.Unit, f *vaultFall) (bool, error) {
	v := &l.vault
	v.mu.Lock()
	v.init()
	v.fell[keyOf(u)] = true
	v.fallback++
	v.mu.Unlock()
	l.vaultOnce("fall:"+f.why, "vault: "+f.why+"; this item falls back to the pickup decision (logged once)", "item", c.name, "err", f.err)
	return false, errVaultRetry
}

// vaultWalk walks next to the floor unit as a pickup would and closes an open panel.
func (l *Looter) vaultWalk(ctx context.Context, u d2.Unit, s *d2.Snapshot) error {
	if d := math.Hypot(float64(u.X-s.Player.X), float64(u.Y-s.Player.Y)); d > float64(l.e.Tune.Loot.WalkDist) {
		if err := l.mv.GoTo(ctx, input.Point{X: u.X, Y: u.Y}); err != nil {
			return fmt.Errorf("walk: %w", err)
		}
	}
	if hand.PanelOpen(s.UI) {
		return l.hand.CloseAll(ctx)
	}
	return nil
}

// vaultPeek reads the floor unit with `ground full` (no walk is needed for the verb) and builds the vault item. A
// *vaultFall error means the item falls back to the pickup decision.
func (l *Looter) vaultPeek(ctx context.Context, c cand, u d2.Unit, s *d2.Snapshot) (vault.Item, error) {
	v := &l.vault
	recs, err := v.w.API.GroundFull(ctx, int(u.ID))
	switch {
	case ctx.Err() != nil:
		return vault.Item{}, ctx.Err()
	case errors.Is(err, d2dctl.ErrVaultUnsupported), errors.Is(err, d2dctl.ErrVaultOff):
		v.mu.Lock()
		v.inert = "verbs absent"
		v.mu.Unlock()
		l.vaultNotice("The vault is on, but d2d refused the vault verbs. Looting works as before.")
		return vault.Item{}, &vaultFall{"the fork refuses the vault verbs", err}
	case err != nil:
		return vault.Item{}, &vaultFall{"peek failed", err}
	}
	var rec *d2dctl.VaultRecord
	for i := range recs {
		if recs[i].UnitID == int(u.ID) {
			rec = &recs[i]
			break
		}
	}
	if rec == nil {
		return vault.Item{}, &vaultFall{"peek returned no record", nil}
	}
	it := vault.Item{Raw: rec.Norm, Code: rec.Code, Name: c.name, Quality: rec.Quality, Ilvl: rec.ILvl, Identified: rec.Identified,
		Sockets: rec.Sockets, Eth: rec.Ethereal, Found: vault.Found{Time: v.clock().UTC(), Zone: "area " + strconv.Itoa(s.Player.Area)}}
	if rec.Identified {
		it.Props = rec.Props
	} else {
		it.Sealed = rec.Props // held, never shown until the reveal is paid
	}
	if it.Sealed == "" && !rec.Identified {
		// The peek carried no affixes: the fork's read-only decode of the record's own bytes gives them (no game state changes),
		// so no record is ever left that only the in-game identify can reveal. A fork without the verb leaves it empty.
		if dec, ok := v.w.API.(d2dctl.Decoder); ok {
			if got, derr := dec.ItemDecode(ctx, rec.Norm); derr == nil && got.Code == rec.Code {
				it.Sealed = got.Props
			}
		}
	}
	it.Pic, it.Tint, it.FileIndex = rec.Pic, rec.Tint, rec.FileIndex()
	if b := l.base(u.Class); b != nil && l.e.Data != nil {
		it.Chain = merc.TypeChain(l.e.Data, b.Type)
	}
	return it, nil
}

// vaultOne walks next to the cand like a pickup, peeks it and records it. It sends no pickup click. A nil error means the
// item is handled (recorded or already in the vault); errVaultRetry means the state changed (fell back to the pickup
// decision, or the vault is full) and the caller lists the candidates again. With vault tabs on the placement chain
// decides instead (vaulttabs.go): peek and plan first, walk only to a drop that has a place.
func (l *Looter) vaultOne(ctx context.Context, c cand, o PickOpts) (recorded bool, err error) {
	if ts := l.tabStore(); ts != nil {
		return l.vaultTabOne(ctx, c, o, ts, false)
	}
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
	if err := l.vaultWalk(ctx, u, s); err != nil {
		return false, err
	}
	v := &l.vault
	it, err := l.vaultPeek(ctx, c, u, s)
	var vf *vaultFall
	if errors.As(err, &vf) {
		return l.vaultFallback(c, u, vf)
	} else if err != nil {
		return false, err
	}
	st, err := v.w.Store()
	if err != nil {
		return l.vaultFallback(c, u, &vaultFall{"vault store unavailable", err})
	}
	_, err = st.Add(it)
	v.mu.Lock()
	defer v.mu.Unlock()
	v.init()
	switch {
	case err == nil:
		v.done[keyOf(u)] = true
		v.recorded++
		v.noticed, v.blocked = false, time.Time{}
		return true, nil
	case errors.Is(err, vault.ErrDuplicate):
		v.done[keyOf(u)] = true
		v.dups++
		return false, nil
	case errors.Is(err, vault.ErrOverCapacity), errors.Is(err, vault.ErrFull):
		// Decision 2026-11-21: nothing leaves the vault to make room. The drop stays on the ground (not picked up, so
		// the pack does not clog) and is counted as a missed drop.
		v.blocked = v.clock().Add(vaultBlockedFor)
		if !v.missed[keyOf(u)] {
			v.missed[keyOf(u)] = true
			_ = st.Miss(it)
		}
		if !v.noticed {
			v.noticed = true
			l.e.Log.Info("vault full: new drops are not recorded until room is made", "err", err)
			l.vaultNotice("The vault is full: new drops are not recorded until you make room.")
		}
		return false, errVaultRetry
	}
	v.fell[keyOf(u)] = true
	v.fallback++
	l.vaultOnce("add", "vault: record failed; this item falls back to the pickup decision", "err", err)
	return false, errVaultRetry
}

// vaultMissSkip counts a drop the looter skips as "vault full" without walking to it (the block of vaultBlockedFor
// is still on): once per floor unit, with what the unit itself tells (name, code, quality, item level).
func (l *Looter) vaultMissSkip(u d2.Unit, name string) {
	v := &l.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	v.init()
	if v.missed[keyOf(u)] || v.w == nil || u.Item == nil {
		return
	}
	v.missed[keyOf(u)] = true
	st, err := v.w.Store()
	if err != nil {
		return
	}
	it := vault.Item{Name: name, Quality: u.Item.Quality, Ilvl: u.Item.ILvl, Found: vault.Found{Time: v.clock().UTC()}}
	if b := l.base(u.Class); b != nil {
		it.Code = b.Code
	}
	_ = st.Miss(it)
}
