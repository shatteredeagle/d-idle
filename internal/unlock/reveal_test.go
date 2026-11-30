package unlock

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var vaultRows = []string{"vaultshop", "vaultaffinity", "lootfilter"}

func shipped(t *testing.T) *Ladder {
	t.Helper()
	l, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	l.Regroup(true) // the grouped mode: one card "vault" for the three rows (the default mode is in reveal_anim_test.go)
	return l
}

func fixedClock() func() time.Time {
	return func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) }
}

// The three vault reveal rows open together, on the first drop with nowhere to go or on the first Andariel kill (any
// difficulty), and present one overlay whose lead names the trigger.
func TestVaultRevealOpensTogether(t *testing.T) {
	for _, tc := range []struct {
		name string
		ev   Event
		lead string
	}{
		{"nowhere", Event{Type: EvSeen, Name: "vault_nowhere"}, "No room."},
		{"andariel", Event{Type: EvBossKill, Name: "Andariel", Sub: "nightmare"}, "Andariel is dead."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := Open("", "p", shipped(t), fixedClock())
			if err != nil {
				t.Fatal(err)
			}
			if len(e.Overlays()) != 0 {
				t.Fatal("an overlay before any trigger")
			}
			for _, id := range vaultRows {
				if e.Allowed(id) {
					t.Fatalf("%s open before the trigger", id)
				}
			}
			if _, err := e.Observe(Event{Type: EvSeen, Name: "expedition_card"}); err != nil {
				t.Fatal(err)
			}
			if e.Allowed("lootfilter") {
				t.Fatal("an unrelated seen event opened the filter")
			}
			opened, err := e.Observe(tc.ev)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, en := range opened {
				got[en.ID] = true
			}
			for _, id := range vaultRows {
				if !got[id] || !e.Allowed(id) {
					t.Fatalf("%s did not open on %v (opened %s)", id, tc.ev, ids(opened))
				}
			}
			ov := e.Overlays()
			if len(ov) != 1 || ov[0].ID != "vault" || ov[0].Acked || len(ov[0].Entries) != 3 {
				t.Fatalf("overlays %+v", ov)
			}
			if !strings.HasPrefix(ov[0].Lead, tc.lead) || ov[0].How == "" || ov[0].Show == "" {
				t.Fatalf("lead %q how %q show %q", ov[0].Lead, ov[0].How, ov[0].Show)
			}
			for _, s := range ov[0].Entries {
				if s.Text == "" {
					t.Fatalf("entry %s has no findable text", s.ID)
				}
			}
		})
	}
}

// The acknowledgement survives a reload; the rows stay open and stay in the unlocks list; a second ack is a no-op.
func TestRevealAckPersisted(t *testing.T) {
	dir := t.TempDir()
	e, err := Open(dir, "hero1", shipped(t), fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Ack("vault"); !errors.Is(err, ErrNotOpen) {
		t.Fatalf("ack before the reveal: %v", err)
	}
	if _, err := e.Ack("nope"); !errors.Is(err, ErrUnknownOverlay) {
		t.Fatalf("unknown overlay: %v", err)
	}
	if _, err := e.Observe(Event{Type: EvSeen, Name: "vault_nowhere"}); err != nil {
		t.Fatal(err)
	}
	// a reload before the ack still shows the card (no dashboard was open)
	e2, err := Open(dir, "hero1", shipped(t), fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if ov := e2.Overlays(); len(ov) != 1 || ov[0].Acked || ov[0].Via != Seen {
		t.Fatalf("after reload: %+v", ov)
	}
	if n, err := e2.Ack("vault"); err != nil || n != 3 {
		t.Fatalf("ack: %d %v", n, err)
	}
	if n, err := e2.Ack("vault"); err != nil || n != 0 {
		t.Fatalf("second ack: %d %v", n, err)
	}
	e3, err := Open(dir, "hero1", shipped(t), fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	ov := e3.Overlays()
	if len(ov) != 1 || !ov[0].Acked || len(ov[0].Entries) != 3 {
		t.Fatalf("after ack and reload: %+v", ov)
	}
	open := 0
	for _, s := range e3.States("ui") {
		if s.Open && s.Text != "" && (s.ID == "vaultshop" || s.ID == "vaultaffinity" || s.ID == "lootfilter") {
			open++
		}
	}
	if open != 3 {
		t.Fatalf("unlocks list holds %d of the three rows", open)
	}
	// another hero's file is apart
	other, err := Open(dir, "hero2", shipped(t), fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if len(other.Overlays()) != 0 || other.Allowed("lootfilter") {
		t.Fatal("the reveal leaked to another profile")
	}
	b, err := os.ReadFile(filepath.Join(dir, "unlocks-hero1.json"))
	if err != nil || !strings.Contains(string(b), `"acked"`) || !strings.Contains(string(b), `"version": 1`) {
		t.Fatalf("file %s %v", b, err)
	}
}

// A file written before this card (no via, no acked) still loads; an adopted entry is not presented again.
func TestRevealOldFileAndMigration(t *testing.T) {
	dir := t.TempDir()
	old := `{"version":1,"profile":"p","opened":[{"id":"lootfilter","how":"trigger","at":"2026-11-28T00:00:00Z"}]}`
	if err := os.WriteFile(Path(dir, "p"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := Open(dir, "p", shipped(t), fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	ov := e.Overlays()
	if len(ov) != 1 || ov[0].Acked || !strings.HasPrefix(ov[0].Lead, "No room.") || len(ov[0].Entries) != 1 {
		t.Fatalf("old file: %+v", ov)
	}
	m, err := Open("", "m", shipped(t), fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Adopt("vaultshop"); err != nil {
		t.Fatal(err)
	}
	if ov := m.Overlays(); len(ov) != 1 || !ov[0].Acked {
		t.Fatalf("adopted: %+v", ov)
	}
}

func TestParseRejectsOverlays(t *testing.T) {
	entry := `{"id":"a","group":"ui","trigger":{"kind":"seen","args":{"what":"x"}},"alt":[{"kind":"level","args":{"min":2}}],"reveal":{"title":"A","text":"a","overlay":"o"}}`
	ok := `{"id":"o","title":"T","lead":{"seen":"S.","level":"L."},"how":"It opens when x happens."}`
	for name, tc := range map[string]struct{ entries, overlays, want string }{
		"no lead for an alt":  {entry, `{"id":"o","title":"T","lead":{"seen":"S."},"how":"It opens when x happens."}`, "no lead for trigger level"},
		"two sentences":       {entry, `{"id":"o","title":"T","lead":{"seen":"S.","level":"L."},"how":"It opens. Or not."}`, "one sentence"},
		"no full stop":        {entry, `{"id":"o","title":"T","lead":{"seen":"S.","level":"L."},"how":"It opens"}`, "one sentence"},
		"unknown overlay":     {strings.Replace(entry, `"overlay":"o"`, `"overlay":"zz"`, 1), ok, "unknown overlay"},
		"empty overlay":       {strings.Replace(entry, `,"overlay":"o"`, ``, 1), ok, "no entry names it"},
		"show off the screen": {entry, ok[:len(ok)-1] + `,"show":"http://x"}`, "not a /watch page"},
		"no title":            {entry, strings.Replace(ok, `"title":"T",`, ``, 1), "needs a title"},
	} {
		_, err := Parse([]byte(`{"schema":"unlock.ladder/1","entries":[` + tc.entries + `],"overlays":[` + tc.overlays + `]}`))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
	if _, err := Parse([]byte(`{"schema":"unlock.ladder/1","entries":[` + entry + `],"overlays":[` + ok + `]}`)); err != nil {
		t.Fatal(err)
	}
}

// Card revealonce: the intro mark is per overlay, idempotent, persisted, additive in the file, and never an
// acknowledgement (the overlay stays pending).
func TestIntroSeenMark(t *testing.T) {
	dir := t.TempDir()
	lad := shipped(t)
	e, err := Open(dir, "p", lad, fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.MarkIntroSeen("ghost"); !errors.Is(err, ErrUnknownOverlay) {
		t.Fatalf("unknown overlay: %v", err)
	}
	if _, err := e.MarkIntroSeen("vault"); !errors.Is(err, ErrNotOpen) {
		t.Fatalf("nothing open: %v", err)
	}
	e.Observe(Event{Type: EvSeen, Name: "vault_nowhere"})
	if ov := e.Overlays(); len(ov) != 1 || ov[0].IntroSeen || ov[0].Acked {
		t.Fatalf("fresh overlay: %+v", ov)
	}
	if n, err := e.MarkIntroSeen("vault"); err != nil || n != 3 {
		t.Fatalf("mark: %d %v", n, err)
	}
	if n, err := e.MarkIntroSeen("vault"); err != nil || n != 0 {
		t.Fatalf("mark again: %d %v", n, err)
	}
	if ov := e.Overlays(); !ov[0].IntroSeen || ov[0].Acked {
		t.Fatalf("after the mark the overlay is still pending: %+v", ov)
	}
	again, err := Open(dir, "p", lad, fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if ov := again.Overlays(); len(ov) != 1 || !ov[0].IntroSeen || ov[0].Acked {
		t.Fatalf("reload: %+v", ov)
	}
	if n, err := again.Ack("vault"); err != nil || n != 3 {
		t.Fatalf("ack after the mark: %d %v", n, err)
	}
	b, _ := os.ReadFile(Path(dir, "p"))
	if !strings.Contains(string(b), `"intro_seen"`) || !strings.Contains(string(b), `"version": 1`) {
		t.Fatalf("file: %s", b)
	}
}
