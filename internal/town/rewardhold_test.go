package town

import (
	"errors"
	"io"
	"log/slog"
	"testing"

	"d2lod-bot/internal/env"
)

// Owner decision 2026-11-28: the town never opens an NPC that holds a quest reward for the player; an act with a second
// seller still shops there, and the status gets one line.
func TestHeldOutSkipsRewardNPC(t *testing.T) {
	tw := &Town{e: &env.Env{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}}
	if err := tw.heldOut([]int{148}); err != nil {
		t.Fatalf("no hold: %v", err)
	}
	var what, need string
	tw.SetRewardHold(map[int]string{148: "search_for_cain"}, func(w, n string) { what, need = w, n })
	if err := tw.heldOut([]int{148}); !errors.Is(err, ErrRewardHold) {
		t.Fatalf("Akara: %v, want ErrRewardHold", err)
	}
	if what != "quest reward" || need == "" {
		t.Fatalf("status line %q %q", what, need)
	}
	if err := tw.heldOut([]int{154}); err != nil {
		t.Fatalf("Charsi is not held: %v", err)
	}
	if err := tw.heldOut([]int{148, 178}); err != nil {
		t.Fatalf("a second seller is still used: %v", err)
	}
	tw.SetRewardHold(nil, nil)
	if err := tw.heldOut([]int{148}); err != nil {
		t.Fatalf("hold cleared: %v", err)
	}
}

// A held healer means no heal visit; another act's healer is not affected (two towns).
func TestHealHeld(t *testing.T) {
	tw := &Town{e: &env.Env{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}}
	if tw.HealHeld(1) {
		t.Fatal("no hold, healer reported held")
	}
	a1, a2 := ActOfLevel(1), ActOfLevel(40)
	tw.SetRewardHold(map[int]string{a1.Heal[0]: "search_for_cain"}, nil)
	if !tw.HealHeld(1) {
		t.Fatal("act 1 healer holds the reward but is reported free")
	}
	if tw.HealHeld(40) {
		t.Fatalf("act 2 healer %v is not held", a2.Heal)
	}
	if tw.HealHeld(999) {
		t.Fatal("unknown town level")
	}
}
