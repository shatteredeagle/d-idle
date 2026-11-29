// Package vaultcube is the player-driven Horadric Cube over the vault (card cubeback; docs/design/vault-tabs-2026-11-28.md
// section 12.1 and docs/design/loot-vault-player-agency-2026-11-28.md section 8). The player picks vault records (units
// from currency slots and grid tabs), the fork's read-only `cube make` says what the game's cube would make of them,
// and on a deterministic row the inputs are consumed (archived, reason "cubed: order <id>": the vault never deletes
// silently) and each output becomes a NEW vault record placed by the player chain (any tab with room, then the shelf).
// A random-roll row answers d2dctl.CubeCannotYet and consumes nothing. The recipes are the fork's game data: none is in
// Go here. Nothing is created in the game: an output is an ordinary record that Keep creates later.
//
//	queued -> made -> done | failed        one order at a time, journal cube.json fsynced at every step
//
// Crash safety: the order is journaled before anything is held; the inputs are held with the store's compare-and-set
// reservation; the verb is pure, so a queued order asks it again; the answer (the output items) is journaled before any
// input leaves; consuming skips inputs already gone and each output carries the tag <order>#<n> in Found.Area, so a
// replay after a crash at any step consumes every input once and records every output once. The page's key makes the
// POST idempotent.
package vaultcube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
	"d2lod-bot/internal/vaulttabs"
)

// Order states.
const (
	Queued = "queued" // journaled; the inputs are (being) held and the verb is (being) asked
	Made   = "made"   // the verb answered a deterministic row: the outputs are in the journal
	Done   = "done"
	Failed = "failed" // nothing was consumed: the inputs are released
)

// FoundZone is the Found.Zone of a cube output record; Found.Area carries <order id>#<output index>.
const FoundZone = "cube"

// Error is a typed refusal; errors.Is matches on the code. The page shows Text.
type Error struct{ Code, Text string }

func (e *Error) Error() string {
	if e.Text == "" {
		return "vault cube: " + e.Code
	}
	return e.Text
}

func (e *Error) Is(t error) bool {
	o, ok := t.(*Error)
	return ok && o.Code == e.Code
}

var (
	ErrOff       = &Error{Code: "tabs_off"}   // loot.vaultTabs 0, or no vault yet
	ErrNoCube    = &Error{Code: "nocube"}     // the hero has never held the Horadric Cube
	ErrMeasured  = &Error{Code: "measured"}   // a measured run (D2BOT_RUN): the vault is not touched
	ErrNoEngine  = &Error{Code: "noengine"}   // no cube verb wired
	ErrKey       = &Error{Code: "key"}        // a bad key, or a key already used for other inputs
	ErrBusy      = &Error{Code: "busy"}       // another Combine is still open
	ErrInput     = &Error{Code: "input"}      // an input is unknown, repeated, pinned, queued or held
	ErrStale     = &Error{Code: "stale"}      // the vault changed since the page read it: redraw
	ErrNoRecipe  = &Error{Code: "norecipe"}   // "Nothing happens", as in the game
	ErrCannotYet = &Error{Code: "cannot_yet"} // a random-roll row: d2dctl.CubeCannotYet
	ErrEngine    = &Error{Code: "engine"}     // the verb failed otherwise (not in a game, transport)
	ErrPending   = &Error{Code: "pending"}    // the order is not finished yet; the same key settles it
	ErrJournal   = &Error{Code: "journal"}    // the order could not be written down first
)

func cubeErr(base *Error, format string, a ...any) error {
	return &Error{Code: base.Code, Text: fmt.Sprintf(format, a...)}
}

// Desk runs Combine orders for one hero's vault. Every hook is late-bound; a missing one refuses rather than guesses.
type Desk struct {
	Store    func() *vault.Store // the hero's vault (its TabsOn is the knob loot.vaultTabs)
	Maker    d2dctl.CubeMaker    // the fork's `cube make` (*d2dctl.Client)
	Placer   *vaultplace.Placer  // the player chain; nil records outputs on the shelf
	Size     vaulttabs.Sizer     // the game's item footprint; nil records outputs on the shelf
	Chain    func(code string) []string
	Namer    func(d2dctl.VaultRecord) string // display name of an output (default: its code)
	Level    func() (clvl, diff int)         // nil: the fork reads the hero (in a game)
	Measured func() bool
	Journal  func() string // the hero's cube.json; "" keeps the journal in memory (tests)
	Log      func(string)  // one line per order step; the card's evidence line starts "vault cube:"
	// OnDone is called once an order has been consumed and recorded (state done, also on a replay after a crash), with the
	// order and the vault records the cube took: the recipe book files what the hero has worked out (card vaultrecipes).
	// It must be quick and idempotent.
	OnDone func(o *Order, taken []vault.Rec)
	Now    func() time.Time

	mu     sync.Mutex
	mem    *journal
	loaded string
	crash  func(step string) bool // tests: true stops the order right after step, as a process kill would
}

// Request is one press of Combine: the record ids the player put into the cube (one unit each).
type Request struct {
	IDs []string `json:"ids"`
	Key string   `json:"key"`           // the page's order key: the same key is the same order, never a second one
	Ver uint64   `json:"ver,omitempty"` // the vault version the page read the records at (0: no check)
	// Op "put" or "take" changes the cube's contents instead (slots.go); "" or "combine" is a Combine.
	Op   string   `json:"op,omitempty"`
	CVer uint64   `json:"cver,omitempty"` // put and take: the cube version the page drew
	Put  []Put    `json:"put,omitempty"`
	Take []string `json:"take,omitempty"`
}

// Order is a journal entry.
type Order struct {
	Key      string       `json:"key"`
	ID       string       `json:"id"`     // the hold order id and the archive reason's order
	Inputs   []string     `json:"inputs"` // record ids, in the cube's order
	Raws     []string     `json:"raws"`   // their bytes, so a replay asks the verb exactly the same
	Ver      uint64       `json:"ver,omitempty"`
	State    string       `json:"state"`
	Row      int          `json:"row,omitempty"`
	Consumed []int        `json:"consumed,omitempty"` // input indexes the transmute takes (the fork's answer)
	Out      []vault.Item `json:"out,omitempty"`      // the outputs, fixed before any input leaves
	Made     []string     `json:"made,omitempty"`     // the output record ids, once recorded
	Where    []string     `json:"where,omitempty"`    // where each output went (tab id or "shelf")
	// Prov is the provenance of the outputs: "" for vanilla (every result today); "meta:<unlock id>" is reserved for a
	// later meta recipe (design section 15) and is never produced here.
	Prov    string `json:"prov,omitempty"`
	Code    string `json:"code,omitempty"` // a failed order's refusal code
	Note    string `json:"note,omitempty"`
	At      int64  `json:"at"`
	Ended   int64  `json:"ended,omitempty"`
	Already bool   `json:"already,omitempty"` // the reply only: the key named an earlier order
}

func (o *Order) active() bool { return o.State == Queued || o.State == Made }

// Reason is the archive reason of a consumed input.
func (o *Order) Reason() string { return "cubed: order " + o.ID }

func (o *Order) err() error {
	switch o.State {
	case Done:
		return nil
	case Failed:
		return &Error{Code: o.Code, Text: o.Note}
	}
	return &Error{Code: ErrPending.Code, Text: "the cube order is not finished yet; it is settled again with the same key"}
}

type journal struct {
	V       int     `json:"v"`
	Owned   bool    `json:"owned,omitempty"` // sticky: the hero has held the Horadric Cube (design v1 8.5)
	OwnedAt int64   `json:"ownedAt,omitempty"`
	Orders  []Order `json:"orders"`
	Slots   []Slot  `json:"slots,omitempty"` // the cube's contents (slots.go)
	CVer    uint64  `json:"cver,omitempty"`
}

const keep = 64 // finished orders the journal keeps

var keyRe = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,48}$`)

func (d *Desk) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

func (d *Desk) log(format string, a ...any) {
	if d.Log != nil {
		d.Log("vault cube: " + fmt.Sprintf(format, a...))
	}
}

func (d *Desk) crashed(step string) bool { return d.crash != nil && d.crash(step) }

// ---- journal ----

func (d *Desk) path() string {
	if d.Journal == nil {
		return ""
	}
	return d.Journal()
}

// journal loads the hero's journal (callers hold mu). An unreadable file is an error: guessing could consume twice.
func (d *Desk) journal() (*journal, error) {
	p := d.path()
	if p == "" {
		if d.mem == nil {
			d.mem = &journal{V: 1}
		}
		return d.mem, nil
	}
	if d.loaded == p && d.mem != nil {
		return d.mem, nil
	}
	j := &journal{V: 1}
	b, err := os.ReadFile(p)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(b, j); err != nil {
			return nil, fmt.Errorf("vault cube journal %s: %w", filepath.Base(p), err)
		}
	}
	d.mem, d.loaded = j, p
	return j, nil
}

// save writes next durably (temp file, fsync, rename, fsync dir) and makes it the journal.
func (d *Desk) save(next *journal) error {
	if p := d.path(); p != "" {
		if err := writeSynced(p, next); err != nil {
			return err
		}
	}
	d.mem = next
	return nil
}

func (d *Desk) put(o Order) error {
	j, err := d.journal()
	if err != nil {
		return err
	}
	next := *j
	next.Orders = slices.Clone(j.Orders)
	if i := slices.IndexFunc(next.Orders, func(x Order) bool { return x.Key == o.Key }); i >= 0 {
		next.Orders[i] = o
	} else {
		next.Orders = append(next.Orders, o)
	}
	for len(next.Orders) > keep {
		i := slices.IndexFunc(next.Orders, func(x Order) bool { return !x.active() })
		if i < 0 {
			break
		}
		next.Orders = slices.Delete(next.Orders, i, i+1)
	}
	return d.save(&next)
}

func writeSynced(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	if dh, err := os.Open(dir); err == nil {
		_ = dh.Sync()
		dh.Close()
	}
	return nil
}

func (d *Desk) find(pred func(*Order) bool) (*Order, error) {
	j, err := d.journal()
	if err != nil {
		return nil, err
	}
	for i := range j.Orders {
		if pred(&j.Orders[i]) {
			o := j.Orders[i]
			return &o, nil
		}
	}
	return nil, nil
}

// ---- the cube-owned flag ----

// Observe feeds the hero's current "holds the Horadric Cube" answer (loot.HasCube over the snapshot, the test
// town.sellLowGems uses). The flag is sticky: once true it stays true, so a hero that later lacks the cube in a snapshot
// (moved, cursor) keeps the panel. It reports the flag.
func (d *Desk) Observe(has bool) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	j, err := d.journal()
	if err != nil || j.Owned || !has {
		return err == nil && j.Owned
	}
	next := *j
	next.Owned, next.OwnedAt = true, d.now().Unix()
	if err := d.save(&next); err != nil {
		d.log("the cube-owned flag could not be written (%v); it is tried again at the next snapshot", err)
		return false
	}
	d.log("the hero holds the Horadric Cube: the cube is open")
	return true
}

// CubeOwned is the sticky flag (false when the journal cannot be read).
func (d *Desk) CubeOwned() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.ownedLocked()
}

func (d *Desk) ownedLocked() bool {
	j, err := d.journal()
	return err == nil && j.Owned
}

// ---- orders ----

func (d *Desk) gate() (*vault.Store, error) {
	var st *vault.Store
	if d.Store != nil {
		st = d.Store()
	}
	switch {
	case st == nil || !st.TabsOn():
		return nil, cubeErr(ErrOff, "the vault cube needs vault tabs (loot.vaultTabs 0)")
	case !d.ownedLocked():
		return nil, cubeErr(ErrNoCube, "the cube unlocks when your hero finds the Horadric Cube")
	case d.Measured != nil && d.Measured():
		return nil, cubeErr(ErrMeasured, "the vault cube is off in a measured run")
	case d.Maker == nil:
		return nil, cubeErr(ErrNoEngine, "this bot cannot ask the cube")
	}
	return st, nil
}

// inputs checks the chosen records and returns their bytes: 1 to d2dctl.MaxCubeInputs distinct records, each in the
// vault and idle (recorded, not pinned, not queued, not held, no step in flight).
func inputs(st *vault.Store, ids []string) ([]string, error) {
	if len(ids) == 0 || len(ids) > d2dctl.MaxCubeInputs {
		return nil, cubeErr(ErrInput, "put 1 to %d items into the cube", d2dctl.MaxCubeInputs)
	}
	raws := make([]string, 0, len(ids))
	for i, id := range ids {
		r, ok := st.Get(id)
		switch {
		case slices.Contains(ids[:i], id):
			return nil, cubeErr(ErrInput, "%s is in the cube twice", id)
		case !ok:
			return nil, cubeErr(ErrInput, "%s is not in the vault", id)
		case r.State != vault.Recorded || r.Hold != "" || r.Stage != "" || r.InFlight || r.RevQ:
			return nil, cubeErr(ErrInput, "the %s is busy (%s): let it finish first", label(r), r.Status())
		case r.Pin:
			return nil, cubeErr(ErrInput, "the %s is pinned: unpin it to cube it", label(r))
		}
		raws = append(raws, r.Raw)
	}
	return raws, nil
}

func label(r vault.Rec) string {
	if r.Name != "" {
		return r.Name
	}
	return r.Code
}

// Combine places and settles one order. The reply is the order as it stands; err is a typed *Error. A key the journal
// knows answers that order (settling it again if it is still open) and never combines twice.
func (d *Desk) Combine(ctx context.Context, r Request) (*Order, error) {
	if !keyRe.MatchString(r.Key) {
		return nil, cubeErr(ErrKey, "send key: 1 to 48 of A-Z a-z 0-9 . _ : -")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	st, err := d.gate()
	if err != nil {
		return nil, err
	}
	if prev, err := d.find(func(o *Order) bool { return o.Key == r.Key }); err != nil {
		return nil, err
	} else if prev != nil {
		if !slices.Equal(prev.Inputs, r.IDs) {
			return nil, cubeErr(ErrKey, "the key %s was used for other items", r.Key)
		}
		o := d.settle(ctx, st, *prev)
		o.Already = true
		return o, o.err()
	}
	if a, err := d.find((*Order).active); err != nil {
		return nil, err
	} else if a != nil {
		if o := d.settle(ctx, st, *a); o.active() {
			return nil, cubeErr(ErrBusy, "another cube order is still open: wait a moment")
		}
	}
	if r.Ver != 0 && r.Ver != st.Version() {
		return nil, cubeErr(ErrStale, "the vault changed: look again")
	}
	raws, err := inputs(st, r.IDs)
	if err != nil {
		return nil, err
	}
	o := Order{Key: r.Key, ID: "vc-" + r.Key, Inputs: slices.Clone(r.IDs), Raws: raws, Ver: r.Ver, State: Queued, At: d.now().Unix()}
	if err := d.put(o); err != nil {
		return nil, cubeErr(ErrJournal, "the order could not be saved (%v): nothing was used", err)
	}
	d.log("order %s queued: %d inputs", o.ID, len(o.Inputs))
	if d.crashed("journaled") {
		return &o, ErrPending
	}
	out := d.settle(ctx, st, o)
	return out, out.err()
}

// Pending reports an order a restart or a lost step left open (the bot's vault step asks it before Resume). It never
// waits: while a Combine runs, that Combine settles its own order and Pending answers false.
func (d *Desk) Pending() bool {
	if !d.mu.TryLock() {
		return false
	}
	defer d.mu.Unlock()
	a, err := d.find((*Order).active)
	return err == nil && a != nil
}

// Resume finishes an order a restart left open (the bot's vault step and the API call it).
func (d *Desk) Resume(ctx context.Context) *Order {
	d.mu.Lock()
	defer d.mu.Unlock()
	var st *vault.Store
	if d.Store != nil {
		st = d.Store()
	}
	if st == nil {
		return nil
	}
	a, err := d.find((*Order).active)
	if err != nil || a == nil {
		return nil
	}
	return d.settle(ctx, st, *a)
}

// settle moves an order on from where the journal says it stands. Callers hold mu.
func (d *Desk) settle(ctx context.Context, st *vault.Store, o Order) *Order {
	end := func(state string, code *Error, note string) *Order {
		if state == Failed {
			if _, err := st.Release(o.ID); err != nil {
				d.log("order %s: the inputs could not be released yet (%v); they are released at the next step", o.ID, err)
				return &o
			}
		}
		o.State, o.Note, o.Ended = state, note, d.now().Unix()
		if code != nil {
			o.Code = code.Code
		}
		if err := d.put(o); err != nil {
			d.log("order %s: the journal could not be written (%v); it is settled again at the next step", o.ID, err)
		}
		d.log("order %s %s %s", o.ID, state, note)
		return &o
	}
	if o.State == Queued {
		if bad, err := st.Reserve(o.Inputs, o.ID, 0); err != nil {
			return end(Failed, ErrInput, fmt.Sprintf("an item left the cube before it was combined (%s: %v): nothing was used", bad, err))
		}
		if d.crashed("reserved") {
			return &o
		}
		req := d2dctl.CubeRequest{Inputs: o.Raws, CubeOwned: d.ownedLocked(), Diff: -1}
		if d.Level != nil {
			req.CLvl, req.Diff = d.Level()
		}
		res, err := d.Maker.CubeMake(ctx, req)
		switch {
		case errors.Is(err, d2dctl.ErrCubeNoRecipe):
			return end(Failed, ErrNoRecipe, "Nothing happens")
		case errors.Is(err, d2dctl.ErrCubeNotOwned):
			return end(Failed, ErrNoCube, "the cube unlocks when your hero finds the Horadric Cube")
		case err != nil:
			return end(Failed, ErrEngine, fmt.Sprintf("the cube could not be asked (%v): nothing was used", err))
		case res.CannotYet():
			return end(Failed, ErrCannotYet, d2dctl.CubeCannotYet)
		}
		for _, i := range res.Consumed {
			if i < 0 || i >= len(o.Inputs) || slices.Contains(o.Consumed, i) {
				return end(Failed, ErrEngine, fmt.Sprintf("the cube answered a bad input index %d: nothing was used", i))
			}
			o.Consumed = append(o.Consumed, i)
		}
		if len(o.Consumed) == 0 {
			return end(Failed, ErrEngine, "the cube answered that it takes no input: nothing was used")
		}
		o.Row = res.Row
		for n, vr := range res.Out {
			o.Out = append(o.Out, d.item(vr, fmt.Sprintf("%s#%d", o.ID, n)))
		}
		o.State = Made
		if err := d.put(o); err != nil { // the verb is pure: a lost answer is asked again
			d.log("order %s: the answer could not be written (%v); it is asked again at the next step", o.ID, err)
			return &o
		}
		d.log("order %s made: row %d, %d inputs used, %d outputs", o.ID, o.Row, len(o.Consumed), len(o.Out))
		if d.crashed("made") {
			return &o
		}
	}
	if o.State != Made {
		return &o
	}
	if !d.consume(st, &o) {
		return &o
	}
	if !d.record(st, &o) {
		return &o
	}
	d.settleSlots(st, &o)
	if d.OnDone != nil {
		var taken []vault.Rec
		for _, i := range o.Consumed {
			if r, ok := st.Get(o.Inputs[i]); ok {
				taken = append(taken, r)
			}
		}
		d.OnDone(&o, taken)
	}
	return end(Done, nil, strings.Join(o.Where, ","))
}

// consume archives the inputs the transmute takes and frees the rest in one logged batch (vault.Store.Consume): a taken
// input is held until the moment it is discarded, so no other path can take it in between. A replay skips what is
// already gone. An input that lost its hold (it cannot, short of an old journal) is held again first. false: try again
// at the next step.
func (d *Desk) consume(st *vault.Store, o *Order) bool {
	ids := make([]string, 0, len(o.Consumed))
	for _, i := range o.Consumed {
		ids = append(ids, o.Inputs[i])
	}
	n, bad, err := st.Consume(o.ID, ids, o.Reason())
	if errors.Is(err, vault.ErrState) && bad != "" {
		var live []string
		for _, id := range ids {
			if r, ok := st.Get(id); ok && r.State.Live() {
				live = append(live, id)
			}
		}
		if b, rerr := st.Reserve(live, o.ID, 0); rerr != nil {
			d.log("order %s: input %s could not be held again (%v)", o.ID, b, rerr)
			return false
		}
		n, bad, err = st.Consume(o.ID, ids, o.Reason())
	}
	if err != nil {
		d.log("order %s: the inputs could not be consumed yet (%s: %v)", o.ID, bad, err)
		return false
	}
	if n < len(ids) {
		d.log("order %s: %d of %d inputs were consumed already", o.ID, len(ids)-n, len(ids))
	}
	return !d.crashed("consumed")
}

// record files each output through the player chain (claimers, main, plain tabs, any grid tab, then the shelf). An
// output whose tag is in the vault already (an earlier pass) is not recorded again, whatever became of it since.
func (d *Desk) record(st *vault.Store, o *Order) bool {
	have := map[string]vault.Rec{}
	for _, r := range st.Dump() {
		if r.Found.Zone == FoundZone && strings.HasPrefix(r.Found.Area, o.ID+"#") {
			have[r.Found.Area] = r
		}
	}
	o.Made, o.Where = o.Made[:0], o.Where[:0]
	for n, it := range o.Out {
		if r, ok := have[it.Found.Area]; ok {
			o.Made, o.Where = append(o.Made, r.ID), append(o.Where, whereOf(r))
			continue
		}
		rec, where, err := vaulttabs.AddPlayer(d.Placer, d.Size, st, it)
		if err != nil {
			d.log("order %s: output %d could not be recorded yet (%v)", o.ID, n, err)
			return false
		}
		o.Made, o.Where = append(o.Made, rec.ID), append(o.Where, where)
		if d.crashed(fmt.Sprintf("recorded-%d", n)) {
			return false
		}
	}
	return true
}

func whereOf(r vault.Rec) string {
	if r.At == nil {
		return vaulttabs.WhereShelf
	}
	return r.At.Tab
}

// item is the vault record of an output: the fork's bytes and view, found in the cube, provenance vanilla.
func (d *Desk) item(r d2dctl.VaultRecord, tag string) vault.Item {
	name := r.Code
	if d.Namer != nil {
		if n := d.Namer(r); n != "" {
			name = n
		}
	}
	it := vault.Item{Raw: r.Norm, Code: r.Code, Name: name, Quality: r.Quality, Ilvl: r.ILvl, Identified: r.Identified,
		Sockets: r.Sockets, Eth: r.Ethereal, Found: vault.Found{Time: d.now().UTC(), Zone: FoundZone, Area: tag}}
	if r.Identified {
		it.Props = r.Props
	}
	it.Pic, it.Tint, it.FileIndex = r.Pic, r.Tint, r.FileIndex()
	if d.Chain != nil {
		it.Chain = d.Chain(r.Code)
	}
	return it
}

// ---- the view ----

// View is the cube as the page reads it.
type View struct {
	Owned     bool   `json:"owned"`
	Code      string `json:"code,omitempty"` // why Combine is refused now (tabs_off, nocube, measured, noengine)
	Why       string `json:"why,omitempty"`
	MaxInputs int    `json:"maxInputs"`
	Order     *Order `json:"order,omitempty"` // the open order, else the last one
	// The cube's contents (card vaultcubedrawer): its grid, the version a put or take sends back, what lies where.
	Cols  int        `json:"cols"`
	Rows  int        `json:"rows"`
	CVer  uint64     `json:"cver"`
	Slots []SlotView `json:"slots"`
}

// View reports the flag, the gate and the last order.
func (d *Desk) View() View {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.viewLocked()
}

func (d *Desk) viewLocked() View {
	v := View{Owned: d.ownedLocked(), MaxInputs: d2dctl.MaxCubeInputs, Cols: Cols, Rows: Rows, Slots: []SlotView{}}
	if _, err := d.gate(); err != nil {
		var e *Error
		errors.As(err, &e)
		v.Code, v.Why = e.Code, e.Text
	}
	if j, err := d.journal(); err == nil && len(j.Orders) > 0 {
		o := j.Orders[len(j.Orders)-1]
		if a, _ := d.find((*Order).active); a != nil {
			o = *a
		}
		v.Order = &o
	}
	if j, err := d.journal(); err == nil && d.Store != nil {
		if st := d.Store(); st != nil {
			v.CVer, v.Slots = j.CVer, slotViews(st, j.Slots)
		}
	}
	return v
}
