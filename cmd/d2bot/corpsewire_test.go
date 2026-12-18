package main

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/env"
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
	defer setCorpseClock(&steppingClock{})()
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

// steppingClock is a lockstep clock: time moves only when Sleep steps it, and each step runs the hook (the game frame).
type steppingClock struct {
	now    time.Time
	steps  int
	onStep func(n int)
}

func (c *steppingClock) Now() time.Time { return c.now }
func (c *steppingClock) Sleep(d time.Duration) {
	c.now = c.now.Add(d)
	c.steps++
	if c.onStep != nil {
		c.onStep(c.steps)
	}
}

func setCorpseClock(c env.Clock) (restore func()) {
	old := corpseClock
	corpseClock = c
	return func() { corpseClock = old }
}

// fable review D (GK 6150-6152): the settle wait ran on the wall clock while lockstep stood still, so a body that goes a few
// frames after the click was never seen gone. On a stepping clock the body disappears on the second step and one call sees it.
func TestTakeCorpseSettleStepsTheEnvClock(t *testing.T) {
	for _, items := range []int{9, 6} { // Paladin kit, Sorceress kit
		f := &fakeCorpseAPI{list: []d2dctl.Corpse{{Level: 1, Items: items}}}
		clk := &steppingClock{onStep: func(n int) {
			if n == 2 {
				f.list = nil
			}
		}}
		defer setCorpseClock(clk)()
		got, err := d2dCorpse{f}.TakeCorpse(context.Background(), 1)
		if err != nil || !got || f.click != 1 || clk.steps != 2 {
			t.Fatalf("items %d: got %v err %v clicks %d steps %d", items, got, err, f.click, clk.steps)
		}
	}
	f := &fakeCorpseAPI{list: []d2dctl.Corpse{{Level: 1, Items: 4}}}
	clk := &steppingClock{}
	defer setCorpseClock(clk)()
	if got, _ := (d2dCorpse{f}).TakeCorpse(context.Background(), 1); got || clk.steps != int(corpseSettleWait/corpseSettlePoll) {
		t.Fatalf("a body that stays: got %v after %d steps", got, clk.steps)
	}
}
