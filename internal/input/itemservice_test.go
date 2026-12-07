package input

import (
	"errors"
	"testing"
)

func TestFakeItemServiceSpendsOnce(t *testing.T) {
	f := NewFakeItemService()
	if err := f.SpendReward(ServiceImbue, 5); err != nil || ItemOutcome(err) != ItemSpent {
		t.Fatalf("first spend: %v", err)
	}
	err := f.SpendReward(ServiceImbue, 6)
	if ItemOutcome(err) != ItemRewardUnavailable {
		t.Fatalf("second spend: %v (outcome %q)", err, ItemOutcome(err))
	}
	st, _ := f.RewardStates()
	if len(st) != 3 || st[0].Pending || !st[0].Granted || !st[1].Pending || !st[2].Pending {
		t.Fatalf("states: %+v", st)
	}
	// The other services are not touched by the imbue.
	if err := f.SpendReward(ServiceSocket, 7); err != nil {
		t.Fatalf("socket: %v", err)
	}
	if len(f.Calls) != 3 || f.Calls[0] != "imbue 5" {
		t.Fatalf("calls: %v", f.Calls)
	}
}

func TestItemOutcomeKinds(t *testing.T) {
	f := NewFakeItemService()
	f.Fail = map[string]error{ServiceSocket: Refusal(ItemNotInRange), ServicePersonalize: errors.New("old build")}
	if got := ItemOutcome(f.SpendReward(ServiceSocket, 1)); got != ItemNotInRange {
		t.Fatalf("rule refusal: %q", got)
	}
	if got := ItemOutcome(f.SpendReward(ServicePersonalize, 1)); got != "" {
		t.Fatalf("plain error must name no outcome: %q", got)
	}
	if got := ItemOutcome(f.SpendReward("bogus", 1)); got != "" {
		t.Fatalf("unknown service: %q", got)
	}
}

func TestAsItemServiceVerbs(t *testing.T) {
	if _, ok := AsItemServiceVerbs(NewFake(Point{})); ok {
		t.Fatal("the plain fake controller has no item service verbs")
	}
}
