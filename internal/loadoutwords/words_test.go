package loadoutwords

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/unlock"
)

// fakePayer is the stash and the fork's paygold: idempotent by order id, refuses more than the stash.
type fakePayer struct {
	stash int
	paid  map[string]int
	calls int
}

func (p *fakePayer) Stash(context.Context) (int, error) { return p.stash, nil }

func (p *fakePayer) PayGold(_ context.Context, amount int, order string) (d2dctl.PayResult, error) {
	p.calls++
	if p.paid == nil {
		p.paid = map[string]int{}
	}
	if _, ok := p.paid[order]; ok {
		return d2dctl.PayResult{Order: order, Already: true, StashAfter: p.stash}, nil
	}
	if amount > p.stash {
		return d2dctl.PayResult{}, d2dctl.ErrPayShort
	}
	p.paid[order] = amount
	p.stash -= amount
	return d2dctl.PayResult{Paid: amount, StashAfter: p.stash, Order: order}, nil
}

func (p *fakePayer) total() int {
	n := 0
	for _, v := range p.paid {
		n += v
	}
	return n
}

type rig struct {
	dir   string
	hero  string
	payer *fakePayer
	res   int
	clock time.Time
}

// account opens the account as a fresh process would (everything read back from dir).
func (r *rig) account(t *testing.T) *Account {
	t.Helper()
	a, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.Dir, a.Profile = r.dir, "acct"
	a.Hero = func() string { return r.hero }
	a.Payer = r.payer
	a.Upkeep = func(context.Context) (appetite.Costs, int, error) { return appetite.Costs{Shop: 100}, r.res, nil }
	a.Now = func() time.Time { r.clock = r.clock.Add(time.Second); return r.clock }
	return a
}

func newRig(t *testing.T, stash int) *rig {
	return &rig{dir: t.TempDir(), hero: "Palli", payer: &fakePayer{stash: stash}, clock: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
}

var (
	champion  = unlock.Event{Type: unlock.EvCodexFirst, Sub: "champion", Name: "Bishibosh"}
	level6    = unlock.Event{Type: unlock.EvLevel, N: 6}
	level12   = unlock.Event{Type: unlock.EvLevel, N: 12}
	nearDeath = unlock.Event{Type: unlock.EvSeen, Name: "near_death_survived"}
)

func observe(t *testing.T, a *Account, evs ...unlock.Event) {
	t.Helper()
	for _, ev := range evs {
		if err := a.Observe(ev); err != nil {
			t.Fatal(err)
		}
	}
}

func states(t *testing.T, a *Account) map[string]WordView {
	t.Helper()
	v, err := a.View(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]WordView{}
	for _, w := range v.Words {
		if w.State != StateHidden {
			out[w.ID] = w
		}
	}
	return out
}

// A word the hero has not revealed is listed as not yet earned with its word-of-mouth caption, and nothing to buy
// (wireframe v2, card loadoutadvisor).
func TestHiddenWordsShowTheEarnedCaption(t *testing.T) {
	r := newRig(t, 100_000)
	a := r.account(t)
	observe(t, a, champion)
	v, err := a.View(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	hidden := 0
	for _, w := range v.Words {
		if w.State != StateHidden {
			continue
		}
		hidden++
		if w.How == "" || w.Meaning == "" || w.Price != 0 || w.OK {
			t.Errorf("hidden %s: caption and meaning, no price, nothing to buy: %+v", w.ID, w)
		}
	}
	if hidden != len(v.Words)-1 {
		t.Errorf("%d hidden of %d words, want every word but tough", hidden, len(v.Words))
	}
	if _, err := a.Buy(context.Background(), Request{Word: "far", Key: "k9"}); code(err) != ErrLocked.Code {
		t.Errorf("a hidden word cannot be bought: %v", err)
	}
}

func code(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// The reveal is per HERO, the purchase per ACCOUNT: a Paladin reveals and buys; a Sorceress of the same account sees
// nothing until her own moment, then uses the word without paying again.
func TestRevealPerHeroPurchasePerAccount(t *testing.T) {
	r := newRig(t, 100_000)
	a := r.account(t)
	observe(t, a, champion, level6)
	w := states(t, a)
	if w["tough"].State != StateOwned || !w["tough"].Free || w["mana"].State != StateRevealed || len(w) != 2 {
		t.Fatalf("Palli after two moments: %+v", w)
	}
	if w["mana"].How == "" || w["mana"].Meaning == "" || w["mana"].Price != 2500 || !w["mana"].OK || !w["mana"].Active {
		t.Errorf("a revealed word shows its meaning, how and price, and is active (card wordsexec): %+v", w["mana"])
	}
	r.hero = "Sorci"
	if w := states(t, a); len(w) != 0 {
		t.Fatalf("a hero that met no moment sees no word: %+v", w)
	}
	if _, err := a.Buy(context.Background(), Request{Word: "mana", Key: "k1"}); code(err) != ErrLocked.Code {
		t.Fatalf("Sorci buys an unrevealed word: %v", err)
	}
	r.hero = "Palli"
	o, err := a.Buy(context.Background(), Request{Word: "mana", Key: "k1", Price: 2500})
	if err != nil || o.State != Done || r.payer.total() != 2500 {
		t.Fatalf("Palli buys mana: %+v %v paid %d", o, err, r.payer.total())
	}
	r.hero = "Sorci"
	b := r.account(t) // a restart: everything read back from disk
	observe(t, b, nearDeath)
	if w := states(t, b); len(w) != 1 || w["hurt"].State != StateRevealed || w["hurt"].Free {
		t.Fatalf("Sorci's first reveals are not free (the account owns words): %+v", w)
	}
	if b.Usable("mana") {
		t.Error("Sorci has not revealed mana: not usable although the account owns it")
	}
	observe(t, b, level6)
	if !b.Usable("mana") || b.Usable("tough") || states(t, b)["mana"].State != StateOwned {
		t.Errorf("Sorci revealed mana: usable without paying; tough is not revealed on her")
	}
	if _, err := b.Buy(context.Background(), Request{Word: "mana", Key: "k2"}); code(err) != ErrOwned.Code || r.payer.total() != 2500 {
		t.Errorf("buying an owned word again: %v, paid %d", err, r.payer.total())
	}
}

func TestFirstWordFreeOnce(t *testing.T) {
	r := newRig(t, 0) // no gold at all
	a := r.account(t)
	observe(t, a, level12) // three words at once (level 6 and 12): the first of the table is the free one
	w := states(t, a)
	if w["mana"].State != StateOwned || !w["mana"].Free || w["far"].State != StateRevealed || len(w) != 3 {
		t.Fatalf("first reveal: %+v", w)
	}
	if r.payer.calls != 0 {
		t.Errorf("a free word paid: %d calls", r.payer.calls)
	}
	if _, err := a.Buy(context.Background(), Request{Word: "far", Key: "x"}); code(err) != ErrBroke.Code {
		t.Errorf("the second word is not free: %v", err)
	}
}

// The bot's own reserve is protected first (ADR 0029 amended 2026-11-28): nothing is paid that would starve it.
func TestReserveProtectedFirst(t *testing.T) {
	for _, tc := range []struct {
		stash, reserve int
		code           string
	}{
		{2000, 0, ErrBroke.Code},      // the stash holds less than the price
		{3000, 1000, ErrReserve.Code}, // 3000 - 100 round - 1000 reserve < 2500
		{3600, 1000, ""},              // 3600 - 1100 = 2500: exactly enough
	} {
		r := newRig(t, tc.stash)
		r.res = tc.reserve
		a := r.account(t)
		observe(t, a, champion, level6)
		if w := states(t, a)["mana"]; w.OK != (tc.code == "") || w.Code != tc.code {
			t.Errorf("view at stash %d reserve %d: %+v", tc.stash, tc.reserve, w)
		}
		_, err := a.Buy(context.Background(), Request{Word: "mana", Key: "k"})
		if code(err) != tc.code || (tc.code != "" && r.payer.calls != 0) {
			t.Errorf("stash %d reserve %d: %v, %d payment calls", tc.stash, tc.reserve, err, r.payer.calls)
		}
	}
}

// A crash after each step of the order pays once and owns once after a restart.
func TestCrashAfterEachStep(t *testing.T) {
	for _, step := range []string{"journaled", "paid-unjournaled", "paid"} {
		r := newRig(t, 10_000)
		a := r.account(t)
		observe(t, a, champion, level6)
		a.crash = func(s string) bool { return s == step }
		o, err := a.Buy(context.Background(), Request{Word: "mana", Key: "k"})
		if code(err) != ErrPending.Code || o == nil {
			t.Fatalf("%s: want pending, got %+v %v", step, o, err)
		}
		b := r.account(t) // the restart
		if done := b.Resume(context.Background()); done == nil || done.State != Done {
			t.Fatalf("%s: resume: %+v", step, done)
		}
		if again, err := b.Buy(context.Background(), Request{Word: "mana", Key: "k"}); err != nil || !again.Already {
			t.Errorf("%s: the same key again: %+v %v", step, again, err)
		}
		if r.payer.total() != 2500 || len(r.payer.paid) != 1 {
			t.Errorf("%s: paid %v", step, r.payer.paid)
		}
		if w := states(t, b)["mana"]; w.State != StateOwned || w.Free {
			t.Errorf("%s: mana %+v", step, w)
		}
		l, _ := b.ledger()
		if len(l.Owned) != 2 {
			t.Errorf("%s: owned %+v", step, l.Owned)
		}
	}
}

func TestTypedRefusals(t *testing.T) {
	r := newRig(t, 10_000)
	a := r.account(t)
	observe(t, a, champion, level6)
	ctx := context.Background()
	for _, tc := range []struct {
		req  Request
		code string
	}{
		{Request{Word: "mana", Key: "bad key"}, ErrKey.Code},
		{Request{Word: "sometimes", Key: "a"}, ErrUnknown.Code},
		{Request{Word: "far", Key: "b"}, ErrLocked.Code},
		{Request{Word: "tough", Key: "c"}, ErrOwned.Code},
		{Request{Word: "mana", Key: "d", Price: 99}, ErrPrice.Code},
	} {
		if _, err := a.Buy(ctx, tc.req); code(err) != tc.code {
			t.Errorf("%+v: want %s, got %v", tc.req, tc.code, err)
		}
	}
	a.Measured = func() bool { return true }
	if _, err := a.Buy(ctx, Request{Word: "mana", Key: "e"}); code(err) != ErrMeasured.Code {
		t.Errorf("measured run: %v", err)
	}
	a.Measured, a.Payer = nil, nil
	if _, err := a.Buy(ctx, Request{Word: "mana", Key: "f"}); code(err) != ErrNoPay.Code {
		t.Errorf("no payer: %v", err)
	}
	a.Payer = r.payer
	if _, err := a.Buy(ctx, Request{Word: "mana", Key: "g"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Buy(ctx, Request{Word: "tough", Key: "g"}); code(err) != ErrKey.Code {
		t.Errorf("a key reused for another word: %v", err)
	}
	r.hero = ""
	if _, err := a.Buy(ctx, Request{Word: "mana", Key: "h"}); code(err) != ErrNoHero.Code {
		t.Errorf("no hero: %v", err)
	}
	if r.payer.calls != 1 {
		t.Errorf("refusals paid: %d calls", r.payer.calls)
	}
}

func TestFilesAreSeparate(t *testing.T) {
	r := newRig(t, 0)
	a := r.account(t)
	observe(t, a, champion)
	for _, f := range []string{"loadout-words-acct.json", "unlocks-acct~words~Palli.json"} {
		if _, err := os.Stat(filepath.Join(r.dir, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(r.dir, "unlocks-acct.json")); err == nil {
		t.Error("the words never write the profile's own unlock file")
	}
}

// Every word of the table has its ladder row and a how sentence, and every word row names a word (New checks both).
func TestShippedTableAndLadderAgree(t *testing.T) {
	if _, err := New(nil, nil); err != nil {
		t.Fatal(err)
	}
	l, _ := unlock.Shipped()
	bad := *l
	bad.Entries = nil
	for _, e := range l.Entries {
		if e.ID != "word.far" {
			bad.Entries = append(bad.Entries, e)
		}
	}
	if _, err := New(nil, &bad); err == nil {
		t.Error("a word without its ladder row must not load")
	}
}
