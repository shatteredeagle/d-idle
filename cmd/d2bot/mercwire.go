package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2denv"
	"d2lod-bot/internal/d2dinput"
	"d2lod-bot/internal/d2dmerc"
	"d2lod-bot/internal/d2dsrc"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/nav"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/supply"
	"d2lod-bot/internal/task"
	"d2lod-bot/internal/town"
)

// Merc wiring for the d2d bot loop (docs/merc-wire.md). Everything here is behind the knob merc.enabled (default 0):
// with it off no seam is wrapped, task.MercAlive stays nil and the bot behaves byte for byte as before.
//
// How it hooks in without touching d2dbackend.go: init() wraps d2dSeams.Town, so the wrapper sees whatever town
// package is installed there (by an init() in an earlier-sorted file or the var initialiser; a later-sorted init()
// that overwrites d2dSeams.Town would drop the wrapper: call installMercSeam(&d2dSeams) after it then).

const (
	mercStateTTL  = 5 * time.Second // how long a read of the merc is reused (each read is a full d2d snapshot)
	mercLineEvery = time.Minute
)

// Claimer takes the free Rogue from Kashya. d2dmerc.Claimer implements it (V-d2d). granted false with a nil error:
// a merc was already owned, the reward is gone and nothing more is to be done.
type Claimer interface {
	ClaimFreeRogue(ctx context.Context) (granted bool, err error)
}

// Reviver revives the dead merc at the hireling NPC and returns the gold paid. d2dmerc.Reviver implements it (U).
type Reviver interface {
	Revive(ctx context.Context) (paid int, err error)
}

// QuoteProber reads the revive price from the NPC menu without paying (d2dmerc.Reviver.Probe).
type QuoteProber interface {
	Probe(ctx context.Context) (quote int, err error)
}

// GoldBank takes gold out of the stash into the pack. *town.Town implements it. The revive pays from the pack only (V:
// d2dmerc.Reviver compares the quote with the pack gold, and banking keeps the pack at the keep line, 1100 at clvl 16,
// below a 1920 price), so the stash part of the purse has to be fetched first.
type GoldBank interface {
	WithdrawGold(ctx context.Context, amount int) error
}

// Hirer drives the Act 2 hire window. No d2d implementation exists yet (the rows are only readable on screen, docs/d2d-probes.md
// section 4), so production wiring leaves it nil and the hire step does nothing; tests use a fake.
type Hirer interface {
	// Window opens the hireling's window and reads its rows (name, level, aura, price). The window stays open.
	Window(ctx context.Context) ([]merc.HireOffer, error)
	// Hire clicks a row and returns the gold actually paid.
	Hire(ctx context.Context, row int) (paid int, err error)
	Unequip(ctx context.Context, slot merc.Slot) error
	Close(ctx context.Context) error
}

const areaLutGholein = 40 // levels.txt id (V)

// hireQuote is the Desert Mercenary price used only to size the gold farm: the dearest row a hero of this level can be
// offered (plandata.HirePriceRange, V: Normal 350 floor, 455 at clvl 12, 875 at clvl 20). An unknown difficulty sizes
// the farm for the Normal floor.
func hireQuote(p *d2.Player) int {
	_, hi, err := plandata.HirePriceRange(2, [...]string{"normal", "nightmare", "hell"}[min(max(int(p.Difficulty), 0), 2)], p.Level)
	if err != nil {
		return 350
	}
	return hi
}

// latestMercState is combat.Fighter.MercState: the state of the running wiring, an error while there is none.
func latestMercState() (merc.MercState, error) {
	if m := latestMerc.Load(); m != nil {
		return m.State()
	}
	return merc.MercState{}, errors.New("merc wiring not running")
}

// latestMerc is the wiring of the running bot, for the API mount. nil: merc policy not running.
var latestMerc atomic.Pointer[mercWire]

// mercMount is the handler for inst.Mounts["merc"] (/api/v1/instances/{id}/merc/): the merc state as JSON.
// {"enabled":false} when the knob is off. Add `"merc": mercMount()` to the Mounts map of runD2D.
func mercMount() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if m := latestMerc.Load(); m != nil {
			json.NewEncoder(w).Encode(m.Status())
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"enabled": false})
	})
}

// installMercSeam wraps s.Town. The wrapper decides at construction (knob read from the env) whether to do anything.
func installMercSeam(s *d2denv.Seams) {
	if f := s.Fighter; f != nil {
		s.Fighter = func(e *env.Env, nv *nav.Navigator) bot.Fighter {
			ft := f(e, nv)
			if a, ok := ft.(fighterAdapter); ok && a.f != nil && e.Tune != nil && e.Tune.Merc.Enabled != 0 {
				a.f.MercState = latestMercState // reads the wiring the Town seam builds, whichever seam runs first
			}
			return ft
		}
	}
	inner := s.Town
	s.Town = func(e *env.Env, nv *nav.Navigator) bot.Townsman {
		var t bot.Townsman
		if inner != nil {
			t = inner(e, nv)
		} else {
			t = d2denv.NotYetTown(e.Log)
		}
		if e.Tune == nil || e.Tune.Merc.Enabled == 0 {
			return t
		}
		w := newMercWireD2D(e)
		if w == nil {
			return t
		}
		if b, ok := t.(GoldBank); ok {
			w.bank = b
		}
		return &mercTown{Townsman: t, w: w}
	}
}

// newMercWireD2D builds the wiring over a d2d env; nil when e is not a d2d env.
func newMercWireD2D(e *env.Env) *mercWire {
	src, ok := e.Read.(interface {
		Read(context.Context) (*d2dsrc.Result, error)
	})
	if !ok {
		return nil
	}
	rd := &d2dmerc.Reader{Read: src.Read, LevelEstimate: levelEstimate}
	var rev Reviver
	if c, ok := e.In.(*d2dinput.Controller); ok && c.C != nil {
		rev = &d2dmerc.Reviver{C: c.C}
	}
	var cat bot.Catalog
	if e.Data != nil {
		cat = bot.NewDataCatalog(e.Data)
	}
	w := newMercWire(e, rd, rev, cat)
	if c, ok := e.In.(*d2dinput.Controller); ok && c.C != nil && w.knobs.RehireRatio > 0 {
		w.rehirer = &d2dmerc.Hirer{C: c.C} // no Rows reader: inert until one exists (docs/merc-rehire.md)
	}
	task.MercAlive = w.AliveHook()
	bot.MercGoldFarm = w.GoldFarm
	bot.MercWait = w.WaitForMerc
	latestMerc.Store(w)
	e.Log.Info("merc policy on (merc.enabled=1)", "reviver", rev != nil)
	return w
}

// levelEstimate: the d2d dump has no merc level. U: take the player's level, an overestimate for a merc hired at
// clvl-5+rand(5) that gained little XP; it only makes the revive gold bar higher (level^2/2 x 15).
func levelEstimate(s *d2.Snapshot) int {
	if s == nil || s.Player == nil {
		return 0
	}
	return max(s.Player.Level, 1)
}

// mercWire is the policy state of one bot.
type mercWire struct {
	e   *env.Env
	log interface {
		Info(string, ...any)
		Warn(string, ...any)
	}
	knobs merc.Knobs
	rd    merc.Reader
	rev   Reviver
	// rehirer buys a new merc for a dead bare one (rehireStep).
	// nil unless merc.rehireRatio > 0 (newMercWireD2D); d2dmerc.Hirer refuses to act until it has a window row reader.
	rehirer Hirer
	quote   int       // the revive price read from the NPC menu while the merc is dead, 0 = not read (mu)
	last    readQuote // the newest real quote; outlives the revive and the death so the farm trigger and the next revive never go back to the formula (mu)
	bank    GoldBank  // nil: the stash cannot be emptied, so only pack gold counts for a revive
	cat     bot.Catalog
	now     func() time.Time // the env clock (virtual under lockstep), wall time when the env has none

	mu         sync.Mutex
	hiredClass int // the class and aura window text of the last merc this process hired; memory cannot read a merc's aura (U on d2d) (mu)
	hiredAura  string
	cur        merc.MercState
	curErr     error
	curAt      time.Time
	wasAlive   bool
	deaths     []time.Time
	revives    []time.Time
	quick      []time.Time // deaths within merc.quickDeathSec of a revive (mu)
	lastLine   time.Time
	lastDec    string

	farmOn       bool
	budget       merc.FarmBudget // time budget and cooldown of the gold farm
	skipLogAt    time.Time       // last revive refusal written (logSkip)
	rehireFailAt time.Time       // last failed rehire attempt: no new window for mercSkipGap (mu)
	reviveFailAt time.Time       // last failed revive attempt: no new attempt for mercSkipGap (no loop on an unreachable NPC)
	quoteLogAt   time.Time       // last unreadable-quote line written (once per town visit)
	shortFirst   bool            // the pre-shop revive was refused for gold (the chores then sell junk first)
	noMercAt     time.Time       // last `merc: none` explanation
	waitNeed     int             // need of the last logged `merc: gold wait`; 0 = none pending

	pr       *merc.PlayerRevive  // the player's Revive mercenary request (mercplayer.go)
	order    atomic.Bool         // a player order (Revive button) is being carried out: the bot's own caps do not apply
	lastSnap *d2.Snapshot        // newest snapshot the runner's trip poll showed us (mu)
	snapSrc  func() *d2.Snapshot // the runner's own newest snapshot, set by mercGear (mu)
}

func newMercWire(e *env.Env, rd merc.Reader, rev Reviver, cat bot.Catalog) *mercWire {
	return &mercWire{e: e, log: e.Log, knobs: merc.KnobsFrom(e.Tune.Merc), rd: rd, rev: rev, cat: cat,
		now: func() time.Time { return envNow(e) }}
}

// envNow is the game clock of the env: virtual minutes under lockstep, so the hourly revive and death windows count
// game hours (g2g M1). Wall time only when the env has no clock.
func envNow(e *env.Env) time.Time {
	if e != nil && e.Clock != nil {
		return e.Clock.Now()
	}
	return time.Now()
}

// readQuote is a price read from the Kashya menu with the merc level and game time of the read.
type readQuote struct {
	price, level int
	at           time.Time
}

// State is the merc state of at most mercStateTTL ago. A death while the player is away from town is logged once.
func (w *mercWire) State() (merc.MercState, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.curAt.IsZero() && w.now().Sub(w.curAt) < mercStateTTL {
		return w.cur, w.curErr
	}
	st, err := w.rd.State()
	if err == nil && st.Owned && st.Aura == "" && w.hiredAura != "" && (st.Class == 0 || st.Class == w.hiredClass) {
		st.Aura = w.hiredAura
	}
	w.cur, w.curErr, w.curAt = st, err, w.now()
	if err == nil && st.Known {
		w.observe(st)
	}
	return st, err
}

// observe tracks alive -> dead transitions for the deaths-per-hour input. Caller holds mu.
func (w *mercWire) observe(st merc.MercState) {
	switch {
	case st.Owned && st.Alive:
		w.wasAlive, w.quote = true, 0
	case st.Owned && !st.Alive:
		if w.wasAlive {
			w.quote = 0
			w.deaths = append(w.deaths, w.now())
			w.log.Info(merc.Prefix + "died")
			w.noteQuickDeath()
		}
		w.wasAlive = false
	default:
		w.wasAlive = false
	}
}

// AliveHook is task.MercAlive: guards read it; an unemployed merc counts as unknown (merc.AliveHook).
func (w *mercWire) AliveHook() func() (bool, bool) {
	return merc.AliveHook(readerFunc(w.State))
}

type readerFunc func() (merc.MercState, error)

func (f readerFunc) State() (merc.MercState, error)    { return f() }
func (f readerFunc) Offers() ([]merc.HireOffer, error) { return nil, d2dmerc.ErrNoOffers }

// Status is the dashboard/API body.
func (w *mercWire) Status() map[string]any {
	st, err := w.State()
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now()
	w.deaths, w.revives = within(w.deaths, now), within(w.revives, now)
	out := map[string]any{"enabled": true, "known": st.Known, "owned": st.Owned, "alive": st.Alive, "class": st.Class,
		"lifePct": st.LifePct, "level": st.Level, "aura": st.Aura, "deathsLastHour": len(w.deaths), "revivesLastHour": len(w.revives),
		"lastDecision": w.lastDec}
	if err != nil {
		out["error"] = err.Error()
	}
	return out
}

// Tick writes the `merc: seen ...` line once a minute while a merc is owned.
func (w *mercWire) Tick() {
	st, err := w.State()
	if err != nil || !st.Known || !st.Owned {
		return
	}
	w.mu.Lock()
	due := w.now().Sub(w.lastLine) >= mercLineEvery
	if due {
		w.lastLine = w.now()
	}
	w.mu.Unlock()
	if due {
		w.log.Info(merc.LogSeen(st))
	}
}

// spendCappedFn is the quest board's gold cap (bot.Runner.SpendCapped), set by the quest wiring.
var spendCappedFn atomic.Pointer[func() bool]

// mercTown adds the merc step to the Townsman's chores; everything else passes through.
type mercTown struct {
	bot.Townsman
	w *mercWire
}

// AmmoFirst forwards the wrapped town's ammo restock price (bot.ammoNeeder), UNKNOWN-safe: no ammo line when the wrapped town has none.
func (t *mercTown) AmmoFirst(s *d2.Snapshot, act int) town.AmmoNeed {
	if an, ok := t.Townsman.(interface {
		AmmoFirst(*d2.Snapshot, int) town.AmmoNeed
	}); ok {
		return an.AmmoFirst(s, act)
	}
	return town.AmmoNeed{}
}

// TakePortalCancelled forwards the wrapped town's flag (bot/portalretry.go).
func (t *mercTown) TakePortalCancelled() bool {
	c, ok := t.Townsman.(interface{ TakePortalCancelled() bool })
	return ok && c.TakePortalCancelled()
}

// SupplyPlan forwards the town planner (knob town.plan >= 2, bot/routeguard.go): without it the guards would silently keep the constants.
func (t *mercTown) SupplyPlan(s *d2.Snapshot, profile string, reserve int) (supply.Plan, error) {
	p, ok := t.Townsman.(interface {
		SupplyPlan(*d2.Snapshot, string, int) (supply.Plan, error)
	})
	if !ok {
		return supply.Plan{}, errors.New("town planner not wired")
	}
	return p.SupplyPlan(s, profile, reserve)
}

func (t *mercTown) Chores(ctx context.Context, plan bot.ChorePlan) (bot.ChoreReport, error) {
	var first string
	if t.w.reviveAfterKit() {
		// SL order: the inner town buys the kit with the whole purse, then ReviveStep below pays the merc from what is
		// left (a broke hero leaves him dead until gold allows). No revive before the shop, no hook after the repair.
		rep, err := t.Townsman.Chores(ctx, plan)
		if s, serr := t.w.e.Snapshot(); serr == nil {
			if what := t.w.ReviveStep(ctx, s); what != "" {
				rep.Done = append(rep.Done, what)
			}
		}
		return rep, err
	}
	if s, serr := t.w.e.Snapshot(); serr == nil {
		first = t.w.ReviveFirst(ctx, s)
	}
	// Short of gold before the shop: sell the junk first (the SME order), then ask again before any potion is bought.
	if first == "" && plan.Sell && t.w.takeShortFirst() {
		sell := bot.ChorePlan{Reason: plan.Reason, Sell: true}
		if rep, err := t.Townsman.Chores(ctx, sell); err == nil || len(rep.Done) > 0 {
			if s, serr := t.w.e.Snapshot(); serr == nil {
				first = t.w.ReviveFirst(ctx, s)
			}
		}
	}
	plan.Revive = mercReviveHook{t.w}
	rep, err := t.Townsman.Chores(ctx, plan)
	if first != "" {
		rep.Done = append(rep.Done, first)
	}
	if s, serr := t.w.e.Snapshot(); serr == nil {
		if what := t.w.ReviveStep(ctx, s); what != "" {
			rep.Done = append(rep.Done, what)
		}
	}
	return rep, err
}

// mercReviveHook is the second merc revive of a town visit, right after the repair (town step mercrevive, card mercchores):
// the same policy as ReviveFirst (the purse before the shop, the stash covers a shortfall, silent when short).
type mercReviveHook struct{ w *mercWire }

func (h mercReviveHook) ReviveDue(s *d2.Snapshot) bool {
	if s == nil || s.Player == nil || !s.Player.InTown() || h.w.rev == nil || !h.w.auto() {
		return false
	}
	st, err := h.w.State()
	return err == nil && st.Known && st.Owned && !st.Alive
}

func (h mercReviveHook) ReviveNow(ctx context.Context) string {
	s, err := h.w.e.Snapshot()
	if err != nil {
		return ""
	}
	return h.w.ReviveFirst(ctx, s)
}

// TPCount and TakeTPBought forward bot.TPDiag: the runner finds the minute line fields tp and tpBuy by a type assertion
// on its Townsman, and this wrapper hid them (g2f: tp 0 on every minute line while the autopsy counted 2 scrolls).
func (t *mercTown) TPCount(s *d2.Snapshot) int {
	if d, ok := t.Townsman.(bot.TPDiag); ok {
		return d.TPCount(s)
	}
	return 0
}

func (t *mercTown) TakeTPBought() int {
	if d, ok := t.Townsman.(bot.TPDiag); ok {
		return d.TakeTPBought()
	}
	return 0
}

// NeedsTrip is polled by the runner; it doubles as the cheap tick for the once-a-minute merc line.
func (t *mercTown) NeedsTrip(s *d2.Snapshot) (bool, string) {
	t.w.Tick()
	t.w.noteSnap(s)
	t.w.noteNoMerc(s)
	if ok, why := t.w.reviveTrip(s); ok {
		return true, why
	}
	return t.Townsman.NeedsTrip(s)
}

// claimVerify bounds the read-back after a claim: claimTries reads, claimPause apart. A var so tests do not sleep.
var (
	claimTries = 4
	claimPause = 500 * time.Millisecond
)

// claimFailLimit is how many claims may end unseen before the step stops retrying (the reward is spent at the first
// grant: a Rogue that died at once cannot be claimed again, only revived or hired).
const claimFailLimit = 3

// claimDep builds task deps ClaimMerc over a Claimer: the policy check, the claim, the read-back, the log line. A nil
// claimer answers task.ErrClaimUnsupported (the step logs and moves on). The claim step already requires Blood Raven
// dead and Normal difficulty (task.ClaimNeeded); ShouldClaimFreeRogue re-checks them from the reader. After a grant
// the merc is read back from the dump (merc.present): `merc: claim verified` or `merc: claim not seen after N tries`
// (an error, so the step retries, at most claimFailLimit times; Gate 2 logged "claimed" and the merc was gone 5 s later).
func claimDep(c Claimer, rd merc.Reader, diff func() merc.Difficulty, log interface{ Info(string, ...any) }) func(context.Context) error {
	unseen := 0
	return func(ctx context.Context) error {
		if c == nil {
			return task.ErrClaimUnsupported
		}
		var st merc.MercState
		if rd != nil {
			st, _ = rd.State()
		}
		d := merc.Normal
		if diff != nil {
			d = diff()
		}
		if dec := merc.ShouldClaimFreeRogue(st, merc.FreeRogueCtx{AtKashya: true, Difficulty: d, BloodRavenDone: true}); !dec.Do {
			log.Info(merc.Prefix + "claim skipped (" + dec.Reason + ")")
			return nil
		}
		granted, err := c.ClaimFreeRogue(ctx)
		if err != nil {
			return err
		}
		if !granted {
			log.Info(merc.Prefix + "claim: nothing granted (merc already owned)")
			return nil
		}
		log.Info(merc.Prefix + "claimed free rogue")
		if rd == nil {
			return nil
		}
		for i := 0; i < claimTries; i++ {
			if i > 0 {
				if err := sleepCtx(ctx, claimPause); err != nil {
					return err
				}
			}
			if s, err := rd.State(); err == nil && s.Known && s.Owned {
				log.Info(merc.Prefix + "claim verified")
				return nil
			}
		}
		log.Info(merc.Prefix + "claim not seen after " + strconv.Itoa(claimTries) + " tries")
		if unseen++; unseen >= claimFailLimit {
			return nil
		}
		return errClaimUnseen
	}
}

var errClaimUnseen = errors.New("merc: claimed but not seen in the dump")

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// guardMercHook is task.MercAlive for runs with the merc policy off: the route guards then read the dump (merc.present),
// not only the unit table, where the Rogue shows up only while it is near the player. Root cause of Gate 2: with
// merc.enabled=0 the hook stayed nil, d2.FindMerc found the Rogue once in town and never again (5 s later the character
// stood in the Burial Grounds), so every guard read "merc=none" for 8 h. A read error or a missing dump section is
// "unknown" and leaves the unit table as the only source. Reads are reused for mercStateTTL (each is a full snapshot).
func guardMercHook(rd merc.Reader, now func() time.Time) func() (bool, bool) {
	var mu sync.Mutex
	var at time.Time
	var alive, known bool
	return func() (bool, bool) {
		mu.Lock()
		defer mu.Unlock()
		if !at.IsZero() && now().Sub(at) < mercStateTTL {
			return alive, known
		}
		alive, known = merc.AliveHook(rd)()
		at = now()
		return alive, known
	}
}
