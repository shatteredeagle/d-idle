package combat

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/journal"
)

// engageLines runs Clear with the journal captured and returns the parsed engage and fight lines.
func engageLines(t *testing.T, h *harness, opts ClearOpts) (lines []journal.Line, res ClearResult) {
	t.Helper()
	var buf bytes.Buffer
	h.f.e.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	res, _ = h.f.Clear(context.Background(), opts)
	for _, b := range bytes.Split(buf.Bytes(), []byte("\n")) {
		if l, ok := journal.Parse(b); ok && l.Msg == journal.Msg && (l.Get("ev") == journal.EvEngage || l.Get("ev") == journal.EvFight) {
			lines = append(lines, l)
		}
	}
	return lines, res
}

var engageCodes = map[string]bool{}

func init() {
	for _, c := range []string{journal.CodeTargetAcquired, journal.CodeTargetSwitch, journal.CodeTargetLost, journal.CodeTargetDead, journal.CodeNoLOS,
		journal.CodeOutOfRange, journal.CodeNeverInRange, journal.CodeImmuneSkip, journal.CodeDangerSkip, journal.CodePreemptedBy, journal.CodeCastFailed,
		journal.CodeKite, journal.CodeWaitCooldown, journal.CodeAnimLock, journal.CodeAttack, journal.CodeIdle, journal.CodeNoProgress, journal.CodeTimeCap,
		journal.CodeNoSkill, journal.CodeNoTarget, journal.CodeStand, journal.CodeMercEngagedSkip} {
		engageCodes[c] = true
	}
}

func checkEnvelope(t *testing.T, lines []journal.Line, hero string, res ClearResult) {
	t.Helper()
	var start, end *journal.Line
	attacks, acquired := 0, 0
	for i := range lines {
		l := lines[i]
		switch {
		case l.Get("ev") == journal.EvFight && l.Get("phase") == "start":
			start = &lines[i]
		case l.Get("ev") == journal.EvFight && l.Get("phase") == "end":
			end = &lines[i]
		case l.Get("ev") == journal.EvEngage:
			if !engageCodes[l.Get("code")] {
				t.Errorf("code %q is not in the closed set", l.Get("code"))
			}
			if l.Get("fight") == "" || l.VT == 0 {
				t.Errorf("line without fight or vtMs: %+v", l.KV)
			}
			switch l.Get("code") {
			case journal.CodeAttack:
				attacks += l.Int("n")
			case journal.CodeTargetAcquired:
				acquired++
			}
		}
	}
	if start == nil || end == nil {
		t.Fatalf("fight envelope missing: start %v end %v", start != nil, end != nil)
	}
	if start.Get("hero") != hero {
		t.Errorf("hero %q, want %q", start.Get("hero"), hero)
	}
	if end.Int("kills") != res.Kills || res.Kills == 0 {
		t.Errorf("end kills %d, result %d", end.Int("kills"), res.Kills)
	}
	if end.Int("attacks") == 0 || attacks == 0 || attacks > end.Int("attacks") {
		t.Errorf("attacks: lines say %d, envelope %d", attacks, end.Int("attacks"))
	}
	if acquired == 0 {
		t.Error("no target_acquired line")
	}
	if end.Int("lines") > journal.EngageCap {
		t.Errorf("%d lines written, cap %d", end.Int("lines"), journal.EngageCap)
	}
}

func TestEngageJournalSorceress(t *testing.T) {
	h := newHarness(t)
	h.s.class = d2.Sorceress
	h.s.addMon(10, clsFallen, 104, 100, 20, 1, 5)
	h.s.addMon(11, clsFallen, 106, 101, 20, 1, 5)
	h.s.addMon(12, clsFallen, 107, 99, 20, 1, 5)
	lines, res := engageLines(t, h, ClearOpts{Timeout: 20 * time.Second})
	checkEnvelope(t, lines, d2.Sorceress.String(), res)
}

func TestEngageJournalPaladin(t *testing.T) {
	h, g := newHandGame(t)
	g.p.Class, g.p.Level, g.p.LeftSkill = d2.Paladin, 10, 112
	g.aura = 0
	h.s.mana, h.s.maxM, h.s.manaRegen = 0, 30, 0
	h.s.life, h.s.maxL = 150, 150
	for i := 0; i < 8; i++ {
		h.s.addMon(uint32(10+i), clsFallen, 104+float64(i%4), 100+float64(i/4), 20, 1, 5)
	}
	h.s.meleeDmg = 40
	h.f.e.In = &d2dClick{handGame: g}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var buf bytes.Buffer
	h.f.e.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	res, _ := h.f.Clear(ctx, ClearOpts{})
	var lines []journal.Line
	for _, b := range bytes.Split(buf.Bytes(), []byte("\n")) {
		if l, ok := journal.Parse(b); ok && l.Msg == journal.Msg {
			lines = append(lines, l)
		}
	}
	checkEnvelope(t, lines, d2.Paladin.String(), res)
}

func TestLimiterCapsLines(t *testing.T) {
	l := journal.NewLimiter(500*time.Millisecond, 3)
	t0 := time.Unix(100, 0)
	if !l.Allow(t0, "a") || l.Allow(t0.Add(100*time.Millisecond), "a") || !l.Allow(t0.Add(600*time.Millisecond), "a") {
		t.Fatal("rate limit per key")
	}
	l.Allow(t0, "b")
	if l.Allow(t0, "c") || l.Suppressed() != 2 || l.Written() != 3 {
		t.Fatalf("cap: written %d suppressed %d", l.Written(), l.Suppressed())
	}
}
