package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/savingspot"
)

type fakeStash struct {
	gold  int
	paid  map[string]bool
	calls int
	fail  error
}

func (f *fakeStash) Stash(context.Context) (int, error) { return f.gold, nil }
func (f *fakeStash) Pay(_ context.Context, n int, order string) (d2dctl.PayResult, error) {
	f.calls++
	if f.fail != nil {
		return d2dctl.PayResult{}, f.fail
	}
	if !f.paid[order] {
		f.paid[order] = true
		f.gold -= n
	}
	return d2dctl.PayResult{}, nil
}

type fakeEther struct {
	bal  int
	keys map[string]bool
}

func (f *fakeEther) Spend(key string, n int) error {
	if f.keys[key] {
		return nil
	}
	if f.bal < n {
		return errors.New("balance too low")
	}
	f.bal -= n
	f.keys[key] = true
	return nil
}

func payerWith(t *testing.T, stash *fakeStash, round, reserve int) (*buyPayer, *savingspot.Pot) {
	t.Helper()
	pot := &savingspot.Pot{Path: filepath.Join(t.TempDir(), savingspot.FileName)}
	return &buyPayer{
		Pot: pot, Stash: stash.Stash, PayStash: stash.Pay,
		Upkeep: func(context.Context) (appetite.Costs, int, error) { return appetite.Costs{Shop: round}, reserve, nil },
	}, pot
}

// ADR 0046 item 2 and ADR 0029: the gold of a buy comes out of the savings pot AND the stash, after the bot's own reserve; a
// refusal pays nothing; a retry after a crash pays once.
func TestBuyPayerGold(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	stash := &fakeStash{gold: 1500, paid: map[string]bool{}}
	b, pot := payerWith(t, stash, 100, 200)
	if err := b.PayGold(ctx, 900, "o1"); err == nil || !strings.Contains(err.Error(), "Not saved up yet") || stash.calls != 0 {
		t.Fatalf("an empty pot must refuse before touching the stash: %v calls %d", err, stash.calls)
	}
	pot.Credit("c1", 1000, "", now)
	if err := b.PayGold(ctx, 900, "o1"); err != nil || stash.gold != 600 {
		t.Fatalf("pay: %v stash %d", err, stash.gold)
	}
	if bal, _ := pot.Balance(); bal != 100 {
		t.Fatalf("pot %d, want 100", bal)
	}
	if err := b.PayGold(ctx, 900, "o1"); err != nil || stash.gold != 600 {
		t.Fatalf("retry paid again: %v stash %d", err, stash.gold)
	}
	// Reserve first: 1500 in the stash, 300 kept for upkeep, so 1300 is free; a 1400 price is refused with the pot untouched.
	stash2 := &fakeStash{gold: 1500, paid: map[string]bool{}}
	b2, pot2 := payerWith(t, stash2, 100, 200)
	pot2.Credit("c", 5000, "", now)
	if err := b2.PayGold(ctx, 1400, "o2"); err == nil || !strings.Contains(err.Error(), "keeps") || stash2.calls != 0 {
		t.Fatalf("the reserve must hold: %v", err)
	}
	if bal, _ := pot2.Balance(); bal != 5000 {
		t.Fatalf("a refused buy moved the pot: %d", bal)
	}
	// The stash short of the price.
	stash3 := &fakeStash{gold: 500, paid: map[string]bool{}}
	b3, pot3 := payerWith(t, stash3, 0, 0)
	pot3.Credit("c", 5000, "", now)
	if err := b3.PayGold(ctx, 900, "o3"); err == nil || stash3.calls != 0 {
		t.Fatalf("stash short: %v", err)
	}
}

// A crash between the stash payment and the pot line: the order is paid, the pot is not spent; the retry books the pot once.
func TestBuyPayerRetryAfterStashPaid(t *testing.T) {
	ctx := context.Background()
	stash := &fakeStash{gold: 3000, paid: map[string]bool{"o": true}}
	b, pot := payerWith(t, stash, 0, 0)
	pot.Credit("c", 1000, "", time.Now())
	if err := b.PayGold(ctx, 900, "o"); err != nil || stash.gold != 3000 {
		t.Fatalf("retry: %v stash %d (the fork's order books once)", err, stash.gold)
	}
	if bal, _ := pot.Balance(); bal != 100 {
		t.Fatalf("pot %d, want 100", bal)
	}
}

func TestBuyPayerGuards(t *testing.T) {
	ctx := context.Background()
	stash := &fakeStash{gold: 9999, paid: map[string]bool{}}
	b, pot := payerWith(t, stash, 0, 0)
	pot.Credit("c", 9999, "", time.Now())
	b.Measured = func() bool { return true }
	if err := b.PayGold(ctx, 100, "m"); err == nil || stash.calls != 0 {
		t.Fatalf("a measured run must never pay: %v", err)
	}
	if err := b.SpendEther("k", 1); err == nil {
		t.Fatal("a measured run must never spend Ether")
	}
	b.Measured = nil
	b.Upkeep = nil
	if err := b.PayGold(ctx, 100, "u"); err == nil || stash.calls != 0 {
		t.Fatalf("an unknown upkeep buys nothing: %v", err)
	}
	b.Upkeep = func(context.Context) (appetite.Costs, int, error) { return appetite.Costs{}, 0, nil }
	stash.fail = errors.New("boom")
	if err := b.PayGold(ctx, 100, "f"); err == nil {
		t.Fatal("a failed payment must not book the pot")
	}
	if bal, _ := pot.Balance(); bal != 9999 {
		t.Fatalf("pot %d after a failed payment", bal)
	}
}

func TestBuyPayerEther(t *testing.T) {
	w := &fakeEther{bal: 10, keys: map[string]bool{}}
	b := &buyPayer{Ether: func() etherSpender { return w }}
	if err := b.SpendEther("k", 6); err != nil || w.bal != 4 {
		t.Fatalf("ether: %v %d", err, w.bal)
	}
	if err := b.SpendEther("k", 6); err != nil || w.bal != 4 {
		t.Fatalf("retry: %v %d", err, w.bal)
	}
	if err := b.SpendEther("k2", 6); err == nil {
		t.Fatal("short wallet must refuse")
	}
	if err := (&buyPayer{}).SpendEther("k", 1); !errors.Is(err, errNoEtherWallet) {
		t.Fatalf("no wallet: %v", err)
	}
}

func TestSavingsFeedFromSnapshots(t *testing.T) {
	pot := &savingspot.Pot{Path: filepath.Join(t.TempDir(), savingspot.FileName)}
	var gold, reads atomic.Int64 // read by the feed's goroutine, written here
	gold.Store(1000)
	f := &savingspot.Feed{Pot: pot, RatePct: 10}
	snap := func() *d2.Snapshot {
		reads.Add(1)
		g := int(gold.Load())
		return &d2.Snapshot{Player: &d2.Player{Gold: g / 2, StashGold: g - g/2}}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startSavings(ctx, f, snap, 5*time.Millisecond, nil)
	waitFor := func(what string, ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !ok() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(2 * time.Millisecond)
		}
	}
	waitFor("the baseline reading", func() bool { return reads.Load() >= 2 })
	gold.Store(1400) // +400 income
	waitFor("10 percent of +400 in the pot", func() bool { b, _ := pot.Balance(); return b == 40 })
}
