package d2dctl

import (
	"context"
	"testing"
)

// The replies follow the fork's item_service_verbs.hpp and tests/game/test_item_service.cpp (shape only).
func TestItemServiceReplies(t *testing.T) {
	ctx := context.Background()
	_, c := startStub(t, map[string]string{
		"item imbue 5":        "{\"verb\":\"item.imbue\",\"result\":\"spent\",\"npc\":3,\"hc_idx\":154,\"item\":5,\"code\":\"hax\",\"dist\":4.5}\nok\n",
		"item socket 6":       "{\"verb\":\"item.socket\",\"result\":\"spent\",\"npc\":9,\"hc_idx\":511,\"item\":6,\"code\":\"cap\",\"dist\":1.0}\nok\n",
		"item imbue 7":        "err no_such_item no such item in the backpack\n",
		"item imbue 8":        "err not_in_range the NPC is more than 50 cells away\n",
		"item imbue 9":        "err reward_unavailable the quest's reward is not pending\n",
		"item imbue 10":       "err not_eligible the service does not take this item\n",
		"item personalize 11": "err cursor_busy the hand holds an item: put it down first\n",
		"item imbue 12":       "err joined a joined game: the host's world answers, use the pointer path\n",
		"item reward-state":   "{\"verb\":\"item.reward-state\",\"rewards\":[{\"service\":\"imbue\",\"quest\":3,\"pending\":true,\"granted\":false},{\"service\":\"socket\",\"quest\":35,\"pending\":false,\"granted\":true},{\"service\":\"personalize\",\"quest\":38,\"pending\":false,\"granted\":false}]}\nok\n",
	}, nil)
	if r, err := c.ItemService(ctx, ServiceImbue, 5); err != nil || r.Result != ItemSpent || r.HcIdx != 154 || r.Code != "hax" || r.Dist != 4.5 {
		t.Fatalf("imbue: %+v %v", r, err)
	}
	if r, err := c.ItemService(ctx, ServiceSocket, 6); err != nil || r.Result != ItemSpent || r.NPC != 9 {
		t.Fatalf("socket: %+v %v", r, err)
	}
	for _, tc := range []struct {
		service string
		item    uint32
		code    string
	}{
		{ServiceImbue, 7, ItemNoSuchItem}, {ServiceImbue, 8, ItemNotInRange}, {ServiceImbue, 9, ItemRewardUnavailable},
		{ServiceImbue, 10, ItemNotEligible}, {ServicePersonalize, 11, ItemCursorBusy},
	} {
		_, err := c.ItemService(ctx, tc.service, tc.item)
		if !IsItemServiceRefusal(err, tc.code) || IsItemServiceRefusal(err, ItemSpent) || IsQuestRefusal(err) {
			t.Fatalf("%s %d: want refusal %s, got %v", tc.service, tc.item, tc.code, err)
		}
		if r, _ := IsVerbRefusal(err); !r.RuleRefusal() || r.RefusalCode() != tc.code {
			t.Fatalf("%s %d: not a rule refusal with the code: %v", tc.service, tc.item, err)
		}
	}
	// A joined game is not a rule refusal: the caller uses the dialogue path.
	if _, err := c.ItemService(ctx, ServiceImbue, 12); err == nil || IsItemServiceRefusal(err) {
		t.Fatalf("joined: want a plain error, got %v", err)
	}
	if _, err := c.ItemService(ctx, "bogus", 1); err == nil || IsItemServiceRefusal(err) {
		t.Fatalf("unknown service: want a plain error, got %v", err)
	}
	st, err := c.ItemRewardState(ctx)
	if err != nil || len(st.Rewards) != 3 {
		t.Fatalf("state: %+v %v", st, err)
	}
	if !st.Of(ServiceImbue).Pending || st.Of(ServiceImbue).Granted || st.Of(ServiceSocket).Pending || !st.Of(ServiceSocket).Granted || st.Of("none").Service != "" {
		t.Fatalf("state bits: %+v", st)
	}
}

// An older build answers "unknown verb" or its lab-verbs error: never an item service refusal.
func TestItemServiceUnknownIsNotRefusal(t *testing.T) {
	_, c := startStub(t, map[string]string{
		"item reward-state": "err unknown item verb reward-state\n",
		"item imbue 1":      "err lab verbs off: item needs d2d --item-verbs\n",
	}, nil)
	if _, err := c.ItemRewardState(context.Background()); err == nil || IsItemServiceRefusal(err) {
		t.Fatalf("want a plain error, got %v", err)
	}
	if _, err := c.ItemService(context.Background(), ServiceImbue, 1); err == nil || IsItemServiceRefusal(err) {
		t.Fatalf("lab-verbs error is not a refusal: %v", err)
	}
}
