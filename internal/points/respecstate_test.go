package points

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

var t0 = time.Unix(2000, 0)

func TestRespecStateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir, "Palli")
	if err := s.BeginRespec(RespecIntent{Difficulty: "normal", AtClvl: 26, To: "tgt", Table: "src"}, t0); err != nil {
		t.Fatal(err)
	}
	got := NewStore(dir, "Palli").Get() // a fresh store reads the file
	if in := got.RespecIntent; in == nil || in.Phase != PhaseReset || in.To != "tgt" || !in.At.Equal(t0) || got.ActiveTable != "" {
		t.Fatalf("intent %+v active %q", in, got.ActiveTable)
	}
	if ch, err := s.ResetDone(t0); err != nil || !ch {
		t.Fatalf("ResetDone %v %v", ch, err)
	}
	got = s.Get()
	if got.RespecIntent.Phase != PhaseSpend || got.ActiveTable != "tgt" {
		t.Fatalf("after reset: %+v active %q", got.RespecIntent, got.ActiveTable)
	}
	if err := s.CompleteRespec("normal", "tgt", t0); err != nil {
		t.Fatal(err)
	}
	got = NewStore(dir, "Palli").Get()
	if got.RespecIntent != nil || got.ActiveTable != "tgt" || got.FreeRespecs["normal"] != RespecDone || got.Respecs != 0 {
		t.Fatalf("complete: %+v", got)
	}
	if ch, _ := s.MarkRespecMissed("normal", t0); ch {
		t.Error("a done difficulty was marked missed")
	}
	if ch, _ := s.MarkRespecMissed("nightmare", t0); !ch || s.Get().RespecStatus()["nightmare"] != RespecMissed {
		t.Error("nightmare not marked missed")
	}
}

// Old files (no respec keys) read clean and the new keys stay out of a file that does not use them.
func TestRespecStateOldFile(t *testing.T) {
	dir := t.TempDir()
	old := `{"autopilot":true,"build":"pal_a","locked":true,"lockedAtLevel":5,"respecs":2}`
	if err := os.WriteFile(filepath.Join(dir, "Palli.points.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(dir, "Palli")
	g := s.Get()
	if g.ActiveTable != "" || g.RespecIntent != nil || len(g.FreeRespecs) != 0 || g.Respecs != 2 || g.Build != "pal_a" {
		t.Fatalf("old file: %+v", g)
	}
	if b, a := tableOf(g); b != "pal_a" || a != "" {
		t.Errorf("tableOf %q %q", b, a)
	}
	if _, _, err := s.SetAutoSpend(false, g.Rev, t0); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "Palli.points.json"))
	for _, k := range []string{"activeTable", "freeRespecs", "respecIntent"} {
		if strings.Contains(string(raw), k) {
			t.Errorf("unused key %s written: %s", k, raw)
		}
	}
}

// A paid (gold) respec clears the target and the intent but keeps the spent free tokens and counts one gold respec.
func TestRespecStateGoldRespecKeepsTokens(t *testing.T) {
	s := NewStore("", "Palli")
	_ = s.CompleteRespec("normal", "tgt", t0)
	if err := s.ClearBuild(t0); err != nil {
		t.Fatal(err)
	}
	g := s.Get()
	if g.ActiveTable != "" || g.FreeRespecs["normal"] != RespecDone || g.Respecs != 1 {
		t.Fatalf("%+v", g)
	}
}

// Crash-restart: the process dies at each stage; a fresh Store plus the token as read from the game decides.
func TestRespecCrashRestart(t *testing.T) {
	dir := t.TempDir()
	in := RespecIntent{Difficulty: "normal", AtClvl: 26, To: "tgt", Table: "src"}

	if got := ResumeRespec(NewStore(dir, "H").Get().RespecIntent, true, false); got != ResumeNone {
		t.Fatalf("no intent: %v", got)
	}
	// crash after the intent, before the click: token still open -> retry
	if err := NewStore(dir, "H").BeginRespec(in, t0); err != nil {
		t.Fatal(err)
	}
	g := NewStore(dir, "H").Get()
	if got := ResumeRespec(g.RespecIntent, true, false); got != ResumeRetry || g.ActiveTable != "" {
		t.Fatalf("before the click: %v active %q", got, g.ActiveTable)
	}
	// crash after the click but before the read-back: token used -> spend toward the target
	if got := ResumeRespec(g.RespecIntent, false, true); got != ResumeSpend {
		t.Fatalf("token used: %v", got)
	}
	// token unknown (unreadable): wait, never click again blind
	if got := ResumeRespec(g.RespecIntent, false, false); got != ResumeWait {
		t.Fatalf("unknown: %v", got)
	}
	// crash after the read-back: phase spend resumes even if the word is unreadable
	if _, err := NewStore(dir, "H").ResetDone(t0); err != nil {
		t.Fatal(err)
	}
	g = NewStore(dir, "H").Get()
	if got := ResumeRespec(g.RespecIntent, true, false); got != ResumeSpend || g.ActiveTable != "tgt" {
		t.Fatalf("phase spend: %v active %q", got, g.ActiveTable)
	}
	// the restarted allocator now asks for the target, not the source
	if _, a := tableOf(g); a != "tgt" {
		t.Fatalf("tableOf active %q", a)
	}
}

// The allocator resolves the active table: it passes the source and the target to the planner, skips the horizon
// handoff, and a hero without a respec still passes an empty active table (two classes).
func TestAutoAllocFollowsActiveTable(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		class       d2.Class
		build       string
		active      string
		wantActive  string
		wantSkipped bool
	}{
		{d2.Paladin, "pal_a", "", "", false},
		{d2.Paladin, "pal_a", "pal_tgt", "pal_tgt", true},
		{d2.Sorceress, "sor_a", "sor_tgt", "sor_tgt", true},
	} {
		f := newAllocFake(c.class)
		d := f.desk(t, t.TempDir())
		f.p.Level, f.p.SkillPoints = 5, 1
		if r := d.SetBuild(c.build, false); !r.OK {
			t.Fatal(r)
		}
		if c.active != "" {
			_ = d.store.BeginRespec(RespecIntent{Difficulty: "normal", AtClvl: 5, To: c.active, Table: c.build}, t0)
			if err := d.store.CompleteRespec("normal", c.active, t0); err != nil {
				t.Fatal(err)
			}
		}
		var gotBuild, gotActive string
		orig := d.c.Next
		d.c.Next = func(b, a string, p *d2.Player) ([]Step, error) {
			gotBuild, gotActive = b, a
			return orig(b, a, p)
		}
		d.AutoAllocOnce(ctx)
		if gotBuild != c.build || gotActive != c.wantActive {
			t.Errorf("%s/%s: planner asked for (%q, %q)", c.build, c.active, gotBuild, gotActive)
		}
		if c.wantSkipped && d.store.Get().Plan != "" {
			t.Errorf("%s: handoff ran while a respec target is active", c.build)
		}
		if !d.store.Get().Locked {
			t.Errorf("%s: the lock was lost", c.build)
		}
	}
}
