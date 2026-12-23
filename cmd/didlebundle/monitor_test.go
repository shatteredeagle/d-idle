package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func glanceJSON(word string, needs ...string) []byte {
	var n []string
	for _, id := range needs {
		n = append(n, `{"id":"`+id+`","kind":"question","sev":"warn","text":"Question `+id+`","sub":"Answer it on the dashboard"}`)
	}
	return []byte(`{"schema":"watch.glance/1","sentence":{"word":"` + word + `","place":"Rogue Encampment"},"needs":[` + strings.Join(n, ",") + `]}`)
}

func newProbe(t *testing.T, body *[]byte, errp *error, prefs *NotifyPrefs) (*probe, *noteRec, *stateKeeper) {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "watch.token"), "secret-token-0123456789", 0o600)
	n, rec, _ := testNotifier("linux", prefs)
	k := newStateKeeper(filepath.Join(dir, "state.json"), stateDoc{PID: 1}, time.Now)
	var gotTok string
	p := &probe{Dash: "http://127.0.0.1:9", TokenFile: filepath.Join(dir, "watch.token"), Root: dir, Keeper: k, N: n,
		Get: func(_ context.Context, url, tok string) ([]byte, error) {
			gotTok = tok
			if !strings.HasSuffix(url, "/api/glance") {
				t.Errorf("url %s", url)
			}
			return *body, *errp
		},
		Ready: func(string) (string, bool) { return "", false }}
	t.Cleanup(func() {
		if gotTok != "" && gotTok != "secret-token-0123456789" {
			t.Errorf("token %q", gotTok)
		}
	})
	return p, rec, k
}

func TestProbeHeroDeathAndNeeds(t *testing.T) {
	body := glanceJSON("Active")
	var err error
	p, rec, k := newProbe(t, &body, &err, &NotifyPrefs{Events: map[string]bool{"hero-died": true, "needs-attention": true}})
	ctx := context.Background()
	p.once(ctx)
	if rec.n() != 0 || k.doc.Hero != "" || k.doc.Attention != 0 {
		t.Fatalf("quiet: %d %+v", rec.n(), k.doc)
	}
	body = glanceJSON("Dead", "thought:1")
	p.once(ctx)
	p.once(ctx) // still dead and still the same question: no repeat
	if rec.n() != 2 || k.doc.Hero != "death" || k.doc.Attention != 1 {
		t.Fatalf("dead: %d %+v %v", rec.n(), k.doc, rec.calls)
	}
	if !strings.Contains(rec.calls[0], "died") || !strings.Contains(rec.calls[1], "Question thought:1") {
		t.Errorf("texts %v", rec.calls)
	}
	body = glanceJSON("Recovering", "thought:1", "thought:2", "thought:3")
	p.once(ctx)
	if rec.n() != 3 || k.doc.Hero != "recovery" || k.doc.Attention != 3 || !strings.Contains(rec.calls[2], "and 1 more") {
		t.Errorf("new needs: %d %+v %v", rec.n(), k.doc, rec.calls)
	}
	// the dashboard goes away: nothing is claimed, nothing is sent, the supervisor is not touched
	err = errors.New("connection refused")
	p.once(ctx)
	if k.doc.Hero != "" || k.doc.Attention != 0 || rec.n() != 3 {
		t.Errorf("down: %+v", k.doc)
	}
	body = []byte("<html>not json")
	err = nil
	p.once(ctx)
}

// User decision 2026-12-03: the death and the needs-you notices are on by default; the master switch silences them.
func TestProbeDefaultsSendDeathAndNeeds(t *testing.T) {
	body := glanceJSON("Dead", "q")
	var err error
	p, rec, k := newProbe(t, &body, &err, nil)
	p.once(context.Background())
	if rec.n() != 2 {
		t.Errorf("default alerts: %v", rec.calls)
	}
	off, rec2, _ := newProbe(t, &body, &err, &NotifyPrefs{Off: true})
	off.once(context.Background())
	if rec2.n() != 0 {
		t.Errorf("master switch off still sent: %v", rec2.calls)
	}
	if k.doc.Hero != "death" || k.doc.Attention != 1 { // the state file is filled whatever the alerts say
		t.Errorf("%+v", k.doc)
	}
}

func TestProbeUpdateReady(t *testing.T) {
	body := glanceJSON("Active")
	var err error
	p, rec, k := newProbe(t, &body, &err, nil)
	p.Ready = func(string) (string, bool) { return "0.3.0", true }
	p.once(context.Background())
	p.once(context.Background())
	if k.doc.Update != "ready" || rec.n() != 1 || !strings.Contains(rec.calls[0], "0.3.0") {
		t.Errorf("update: %+v %v", k.doc, rec.calls)
	}
	if st := classify(time.Now(), &stateDoc{State: stRunning, PID: 1, Update: "ready", Updated: time.Now().UTC().Format(time.RFC3339)}, nil, yes); st.Level != lvUpdateReady {
		t.Errorf("status level %s", st.Level)
	}
}

func TestProbeWithoutTokenIsQuiet(t *testing.T) {
	body := glanceJSON("Dead")
	var err error
	p, rec, _ := newProbe(t, &body, &err, nil)
	called := false
	p.Get = func(context.Context, string, string) ([]byte, error) { called = true; return body, nil }
	p.TokenFile = filepath.Join(t.TempDir(), "absent")
	p.once(context.Background())
	if called || rec.n() != 0 {
		t.Error("the probe asked the dashboard without a token")
	}
}

// Info rows (points to spend, an optional farm reset) stay on the dashboard and never raise the level (user report:
// a healthy install said "needs your attention"); warn and danger rows are named.
func TestProbeInfoRowsAreNotAttention(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		body := []byte(`{"sentence":{"word":"Active"},"needs":[{"id":"points","kind":"points","sev":"info","text":"` + class + ` has 5 points to spend"},` +
			`{"id":"stuck","kind":"stuck","sev":"warn","text":"` + class + ` is stuck","sub":"Press Reset"}]}`)
		var err error
		p, _, k := newProbe(t, &body, &err, &NotifyPrefs{})
		p.once(context.Background())
		if k.doc.Attention != 1 || len(k.doc.AttentionItems) != 1 || k.doc.AttentionItems[0].ID != "stuck" || k.doc.AttentionItems[0].Hint != "Press Reset" {
			t.Fatalf("%s: %+v", class, k.doc)
		}
		body = []byte(`{"sentence":{"word":"Active"},"needs":[{"id":"points","kind":"points","sev":"info","text":"x"}]}`)
		p.once(context.Background())
		if k.doc.Attention != 0 || k.doc.AttentionItems != nil {
			t.Fatalf("%s: info raised attention: %+v", class, k.doc)
		}
	}
}

func glanceVault(full bool) []byte {
	if full {
		return []byte(`{"sentence":{"word":"Active"},"needs":[],"vaultFull":true}`)
	}
	return []byte(`{"sentence":{"word":"Active"},"needs":[]}`)
}

func TestProbeVaultFullEdge(t *testing.T) {
	body := glanceVault(false)
	var err error
	p, rec, _ := newProbe(t, &body, &err, nil) // nil prefs: the defaults, vault-full is on
	ctx := context.Background()
	p.once(ctx)
	if rec.n() != 0 {
		t.Fatalf("not full: %v", rec.calls)
	}
	body = glanceVault(true)
	p.once(ctx)
	p.once(ctx) // still full: no repeat
	if rec.n() != 1 || !strings.Contains(rec.calls[0], "vault") {
		t.Fatalf("one edge, one notice: %v", rec.calls)
	}
	err = errors.New("down") // a failed read keeps the state
	p.once(ctx)
	err = nil
	p.once(ctx)
	if rec.n() != 1 {
		t.Fatalf("outage re-fired: %v", rec.calls)
	}
	body = glanceVault(false)
	p.once(ctx) // re-arm
	body = glanceVault(true)
	p.once(ctx)
	if rec.n() != 2 {
		t.Fatalf("second fill must notify again: %v", rec.calls)
	}
}

func TestProbeVaultFullOff(t *testing.T) {
	body := glanceVault(true)
	var err error
	p, rec, _ := newProbe(t, &body, &err, &NotifyPrefs{Events: map[string]bool{"vault-full": false}})
	p.once(context.Background())
	if rec.n() != 0 {
		t.Fatalf("switched off still sent: %v", rec.calls)
	}
}
