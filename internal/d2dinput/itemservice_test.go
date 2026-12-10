package d2dinput

import (
	"reflect"
	"testing"

	"d2lod-bot/internal/d2dctl/fake"
	"d2lod-bot/internal/input"
)

// The controller sends the fork's item service lines and maps their replies (the fake's item reply is fixed per rig).
func TestItemServiceVerbLines(t *testing.T) {
	fix := fake.Sample()
	fix.ItemReply = `{"verb":"item.imbue","result":"spent","npc":3,"hc_idx":154,"item":5,"code":"hax","dist":4.5}`
	c, srv := rig(t, fix)
	if err := c.SpendReward(input.ServiceImbue, 5); err != nil {
		t.Fatal(err)
	}
	if err := c.SpendReward(input.ServiceSocket, 6); err != nil {
		t.Fatal(err)
	}
	if want := []string{"item imbue 5", "item socket 6"}; !reflect.DeepEqual(srv.Lines(), want) {
		t.Fatalf("lines\n got %q\nwant %q", srv.Lines(), want)
	}
	if _, ok := input.AsItemServiceVerbs(c); !ok {
		t.Fatal("the d2d controller must offer the item service verbs")
	}
}

func TestItemServiceRefusalIsARuleRefusal(t *testing.T) {
	fix := fake.Sample()
	fix.ItemErr = "not_in_range the NPC is more than 50 cells away"
	c, _ := rig(t, fix)
	err := c.SpendReward(input.ServicePersonalize, 9)
	if got := input.ItemOutcome(err); got != input.ItemNotInRange {
		t.Fatalf("outcome %q, err %v", got, err)
	}
}

func TestRewardStatesRead(t *testing.T) {
	fix := fake.Sample()
	fix.ItemReply = `{"verb":"item.reward-state","rewards":[{"service":"imbue","quest":3,"pending":true,"granted":false},{"service":"socket","quest":35,"pending":false,"granted":true}]}`
	c, _ := rig(t, fix)
	got, err := c.RewardStates()
	want := []input.RewardState{{Service: "imbue", Pending: true}, {Service: "socket", Granted: true}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("states %+v err %v", got, err)
	}
}
