package bot

import (
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
)

// One budget of own exits per boss chunk (card andarielloop): the quest's auto-retry cap (Andariel: 3), else the Smith's
// encounter row (3). Blood Raven and a chunk with no boss have none.
func TestBossExitBudget(t *testing.T) {
	cases := []struct {
		name string
		q    questboard.Quest
		c    questboard.Chunk
		want int
	}{
		{"andariel quest cap", questboard.Quest{Boss: "andariel", AutoRetry: &questboard.AutoRetry{Levels: 1, Max: 3}}, questboard.Chunk{}, 3},
		{"smith encounter row", questboard.Quest{}, questboard.Chunk{Boss: "the_smith"}, 3},
		{"blood raven own budget", questboard.Quest{}, questboard.Chunk{Boss: "blood_raven"}, 0},
		{"no boss", questboard.Quest{}, questboard.Chunk{}, 0},
	}
	for _, tc := range cases {
		if _, got := bossExitBudget(tc.q, tc.c); got != tc.want {
			t.Errorf("%s: budget %d, want %d", tc.name, got, tc.want)
		}
	}
}

// The slice that spends the budget marks the boss spent, so the board parks the chunk; it does so for either class.
func TestCountOwnExitSpendsTheBudget(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			a, _ := bossRig(t, class, 0)
			buf := &lockedBuf{}
			a.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			for i := 0; i < 3; i++ {
				if a.r.loop.bossSpent != "" {
					t.Fatalf("spent after %d exits", i)
				}
				a.r.countOwnExit("andariel", 3)
			}
			if a.r.loop.bossSpent != "andariel" || !strings.Contains(buf.String(), "own exit 3/3") {
				t.Fatalf("third exit did not spend the budget: %q\n%s", a.r.loop.bossSpent, buf.String())
			}
		})
	}
}
