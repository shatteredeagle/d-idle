package savingspot

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestShippedRate(t *testing.T) {
	if r, err := RatePct(); err != nil || r != 10 {
		t.Fatalf("RatePct() = %d, %v; want 10 (owner 2026-12-27)", r, err)
	}
}

func newPot(t *testing.T) *Pot { return &Pot{Path: filepath.Join(t.TempDir(), FileName)} }

func TestCreditSpendIdempotent(t *testing.T) {
	p := newPot(t)
	now := time.Unix(1e9, 0)
	if ok, err := p.Credit("a", 500, "", now); !ok || err != nil {
		t.Fatalf("credit %v %v", ok, err)
	}
	if ok, _ := p.Credit("a", 500, "", now); ok {
		t.Fatal("a repeated key booked twice")
	}
	if err := p.Spend("buy/x", 600, "", now); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("overspend: %v", err)
	}
	if b, _ := p.Balance(); b != 500 {
		t.Fatalf("a refused spend moved the pot: %d", b)
	}
	if err := p.Spend("buy/x", 220, "", now); err != nil {
		t.Fatal(err)
	}
	if err := p.Spend("buy/x", 220, "", now); err != nil { // the retry after a crash
		t.Fatal(err)
	}
	if b, _ := p.Balance(); b != 280 {
		t.Fatalf("balance %d, want 280 (the retry paid once)", b)
	}
}

func TestFeedSetsAsideAShareOfIncomeAfterUpkeep(t *testing.T) {
	p := newPot(t)
	reserve := 1000
	f := &Feed{Pot: p, RatePct: 10, Reserve: func() int { return reserve }}
	now := time.Unix(1e9, 0)
	obs := func(g int) int {
		now = now.Add(time.Second)
		n, err := f.Observe(g, now)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := obs(5000); n != 0 { // the first reading is only the baseline
		t.Fatalf("baseline credited %d", n)
	}
	if n := obs(5400); n != 40 { // +400 income, 10 percent
		t.Fatalf("income credit %d, want 40", n)
	}
	if n := obs(4000); n != 0 { // a purchase: no credit, no refund
		t.Fatalf("a fall credited %d", n)
	}
	if n := obs(4200); n != 20 { // +200 from the lower baseline
		t.Fatalf("after the fall %d, want 20", n)
	}
	reserve = 4500 // upkeep needs more than the hero holds: nothing is free
	if n := obs(4400); n != 0 {
		t.Fatalf("income below the upkeep reserve credited %d", n)
	}
	reserve = 0
	for i := 0; i < 10; i++ { // 5 gold at 10 percent is half a gold: the carry pays it out, nothing is lost
		obs(4400 + 5*(i+1))
	}
	if b, _ := p.Balance(); b != 40+20+5 {
		t.Fatalf("balance %d, want 65", b)
	}
}

func TestFeedNeverSavesInAMeasuredRunOrWithoutAPot(t *testing.T) {
	p := newPot(t)
	f := &Feed{Pot: p, RatePct: 10, Measured: true}
	f.Observe(100, time.Now())
	if n, _ := f.Observe(9000, time.Now()); n != 0 {
		t.Fatalf("a measured run credited %d", n)
	}
	var none *Feed
	if n, err := none.Observe(1, time.Now()); n != 0 || err != nil {
		t.Fatal("a nil feed must be inert")
	}
}
