package main

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
)

// fakeCorpseAPI lists corpses; a click removes the corpse (take) or leaves it (miss).
type fakeCorpseAPI struct {
	list  []d2dctl.Corpse
	take  bool
	click int
}

func (f *fakeCorpseAPI) Corpses(context.Context) (d2dctl.List[d2dctl.Corpse], error) {
	return d2dctl.List[d2dctl.Corpse]{Items: f.list}, nil
}

func (f *fakeCorpseAPI) CorpseInteract(_ context.Context, i int) error {
	f.click++
	if f.take {
		f.list = nil
	}
	return nil
}

// gearB 2026-12-17: TakeCorpse reported found for every listed corpse, so a click that did not land counted as a pickup. It
// reports taken only when the body is gone from the list. The corpse list is class-independent; the two cases are the two
// kinds of body the bot meets (a full Paladin kit and a Sorceress one).
func TestTakeCorpseReportsTakenOnlyWhenTheBodyIsGone(t *testing.T) {
	old := corpseSettleSleep
	corpseSettleSleep = func(context.Context, time.Duration) {}
	defer func() { corpseSettleSleep = old }()
	for _, tc := range []struct {
		name  string
		items int
	}{{"Paladin", 9}, {"Sorceress", 6}} {
		for _, take := range []bool{true, false} {
			f := &fakeCorpseAPI{list: []d2dctl.Corpse{{Level: 1, Items: tc.items}}, take: take}
			got, err := d2dCorpse{f}.TakeCorpse(context.Background(), 1)
			if err != nil || got != take || f.click != 1 {
				t.Fatalf("%s take=%v: got %v err %v clicks %d", tc.name, take, got, err, f.click)
			}
		}
	}
	f := &fakeCorpseAPI{list: []d2dctl.Corpse{{Level: 2, Items: 5}}}
	if got, _ := (d2dCorpse{f}).TakeCorpse(context.Background(), 1); got || f.click != 0 {
		t.Fatalf("a corpse of another area was clicked: %v %d", got, f.click)
	}
}
