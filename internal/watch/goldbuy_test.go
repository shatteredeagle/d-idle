package watch

import (
	"context"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/unlock"
)

// fakeGoldPayer is the bot's buy payer as the unlock routes see it: a pot of gold, a refusal when it is short, an order id that
// books once (the savings pot and the stash payment are tested in cmd/d2bot).
type fakeGoldPayer struct {
	gold int
	paid map[string]bool
	took int
}

func newFakeGold(gold int) *fakeGoldPayer { return &fakeGoldPayer{gold: gold, paid: map[string]bool{}} }

func (f *fakeGoldPayer) PayGold(_ context.Context, n int, order string) error {
	if f.paid[order] {
		return nil
	}
	if f.gold < n {
		return &automation.Refusal{Msg: "Not saved up yet."}
	}
	f.gold -= n
	f.took += n
	f.paid[order] = true
	return nil
}

func (f *fakeGoldPayer) SpendEther(string, int) error { return nil }

func (f *fakeGoldPayer) spender() unlock.Spender {
	return GoldSpender{Payer: func() automation.Payer { return f }}
}
