package main

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/loadoutwords"
	"d2lod-bot/internal/unlock"
	"d2lod-bot/internal/vaultkeep"
	"d2lod-bot/internal/watch"
)

// The ladder's events reach the hero's word reveals; the PUT lock check reads the account; the payment takes the vault
// shop's stash path with the words' ledger reason and leaves the shop's own payer as it was.
func TestLoadoutWordsWired(t *testing.T) {
	defer activeWords.Store(nil)
	lad, err := unlock.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	eng, err := unlock.Open("", "acct", lad, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := &watch.Fun{Unlocks: &watch.Unlocks{Engine: eng}, Loadout: watch.NewLoadoutAPI()}
	status := func() goals.Status { var s goals.Status; s.Character.Name = "Palli"; return s }
	bindLoadoutWords(f, t.TempDir(), "acct", heroName(status), nil)
	if activeWords.Load() == nil || f.Unlocks.Words == nil {
		t.Fatal("not bound")
	}
	if wordUsable("tough") {
		t.Fatal("tough before its moment")
	}
	f.Unlocks.Observe(unlock.Event{Type: unlock.EvCodexFirst, Sub: "champion", Name: "x"})
	if !wordUsable("tough") || !eng.Allowed("word.tough") {
		t.Fatal("the first champion reveals tough on the hero (free: the account's first word) and on the profile")
	}
	file := &loadout.File{Schema: loadout.Schema, Class: "paladin", Slots: []loadout.Slot{{Skill: "Zeal", When: []loadout.Word{{Word: "far"}}}}}
	if loadout.CheckLocked(file, wordUsable) == nil {
		t.Error("far is not revealed: the PUT must refuse it")
	}

	prev := activeShop.Swap(nil) // another test of the package may have wired a vault
	defer activeShop.Store(prev)
	if _, err := (wordsPayer{}).Stash(context.Background()); err == nil {
		t.Error("no vault wired: the words cannot pay")
	}
	shop, err := vaultkeep.NewShop(nil)
	if err != nil {
		t.Fatal(err)
	}
	base := &d2dctl.Pay{ReasonPrefix: d2dctl.ReasonShop}
	shop.Payer = shopPayer{stash: func(context.Context) (int, error) { return 1234, nil }, pay: base}
	activeShop.Store(shop)
	p, err := (wordsPayer{}).payer()
	if err != nil {
		t.Fatal(err)
	}
	if got := p.pay.(*d2dctl.Pay).ReasonPrefix; got != loadoutwords.ReasonPrefix || base.ReasonPrefix != d2dctl.ReasonShop {
		t.Errorf("reason %q, the shop's %q", got, base.ReasonPrefix)
	}
	if n, err := (wordsPayer{}).Stash(context.Background()); n != 1234 || err != nil {
		t.Errorf("stash %d %v", n, err)
	}
}
