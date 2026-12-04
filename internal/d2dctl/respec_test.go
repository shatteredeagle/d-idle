package d2dctl_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/cheat"
	"d2lod-bot/internal/d2dctl"
)

func newRespec(t *testing.T, measured bool, replies ...string) (*d2dctl.RespecVerb, func() []string, *cheat.Ledger) {
	t.Helper()
	path, lines := payServer(t, replies...)
	c := d2dctl.New(path, d2dctl.Options{Timeout: 2 * time.Second})
	t.Cleanup(func() { c.Close() })
	led := cheat.NewLedger(filepath.Join(t.TempDir(), "cheats.jsonl"))
	return &d2dctl.RespecVerb{C: c, Ledger: led, Actor: "bot:respec", Instance: "i0", Character: "Hero", Measured: func() bool { return measured }}, lines, led
}

// The recorded reply of the fork verb (docs/probes/respec-verb-2026-12-04.md): the line, the typed result, the ledger pair.
func TestRespecRecordedReply(t *testing.T) {
	raw, err := os.ReadFile("testdata/respec_stats_reply.txt")
	if err != nil {
		t.Fatal(err)
	}
	v, lines, led := newRespec(t, false, string(raw))
	r, err := v.Respec(context.Background(), "stats")
	if err != nil {
		t.Fatal(err)
	}
	if r.Scope != "stats" || r.GameBehaviour || r.TokenBefore != "open" || r.TokenAfter != "used" || r.After.StatPts <= r.Before.StatPts ||
		r.After.SkillLevels != r.Before.SkillLevels || r.Before.SkillPts != r.After.SkillPts {
		t.Fatalf("result %+v", r)
	}
	if got := strings.Join(lines(), "|"); got != "debug respec stats" {
		t.Fatalf("lines %q", got)
	}
	es, err := led.List(cheat.Filter{Kind: d2dctl.KindD2DDebug})
	if err != nil || len(es) != 2 || es[0].Success || !es[1].Success || es[1].Actor != "bot:respec" {
		t.Fatalf("ledger %v %+v", err, es)
	}
}

func TestRespecRefusals(t *testing.T) {
	cases := []struct {
		reply string
		want  error
	}{
		{"err respec verb off: debug respec needs d2d --respec-verb\n", d2dctl.ErrRespecOff},
		{"err lab verbs off: debug respec needs d2d --lab-verbs\n", d2dctl.ErrRespecOff},
		{"err no-token: quest 41 of difficulty 0 is used (word 0x2001); nothing changed\n", d2dctl.ErrRespecNoToken},
		{"err measured-run: respec is refused\n", d2dctl.ErrRespecMeasured},
		{"err scope: debug respec [skills|stats|both]\n", d2dctl.ErrRespecScope},
	}
	for _, c := range cases {
		v, _, led := newRespec(t, false, c.reply)
		if _, err := v.Respec(context.Background(), "both"); !errors.Is(err, c.want) {
			t.Fatalf("%q: %v", c.reply, err)
		}
		if es, _ := led.List(cheat.Filter{}); len(es) != 2 || es[1].Success || es[1].Error == "" {
			t.Fatalf("a refusal is ledgered as failed: %+v", es)
		}
	}
}

func TestRespecNeverSendsWhenMeasuredOrBadScope(t *testing.T) {
	v, lines, led := newRespec(t, true, "ok\n")
	if _, err := v.Respec(context.Background(), "both"); !errors.Is(err, d2dctl.ErrRespecMeasured) {
		t.Fatalf("measured: %v", err)
	}
	v2, lines2, _ := newRespec(t, false, "ok\n")
	if _, err := v2.Respec(context.Background(), "gold"); !errors.Is(err, d2dctl.ErrRespecScope) {
		t.Fatalf("scope: %v", err)
	}
	if _, err := (&d2dctl.RespecVerb{}).Respec(context.Background(), "both"); err == nil {
		t.Fatal("a verb without a ledger must refuse")
	}
	if es, _ := led.List(cheat.Filter{}); len(lines()) != 0 || len(lines2()) != 0 || len(es) != 0 {
		t.Fatalf("nothing sent, nothing ledgered: %v %v %d", lines(), lines2(), len(es))
	}
}

// The fake mirrors the fork for every scope: the token goes for any scope, a split leaves the other half alone.
func TestRespecFakeScopes(t *testing.T) {
	for _, c := range []struct {
		scope             string
		wantSkill, wantSt int
	}{{"both", 0, 0}, {"skills", 0, 15}, {"stats", 8, 0}} {
		f := &d2dctl.RespecFake{Token: "open", Pts: d2dctl.RespecPoints{SkillLevels: 8, Str: 15, Vit: 20}, Base: d2dctl.RespecPoints{Str: 10, Vit: 10}}
		r, err := f.Respec(context.Background(), c.scope)
		if err != nil || r.GameBehaviour != (c.scope == "both") || f.Token != "used" {
			t.Fatalf("%s: %+v %v", c.scope, r, err)
		}
		if f.Pts.SkillLevels != c.wantSkill || f.Pts.Str-f.Base.Str+f.Pts.Vit-f.Base.Vit != c.wantSt {
			t.Errorf("%s: skill levels %d (want %d), unrefunded stat points %d (want %d)", c.scope, f.Pts.SkillLevels, c.wantSkill, f.Pts.Str-f.Base.Str+f.Pts.Vit-f.Base.Vit, c.wantSt)
		}
		if _, err := f.Respec(context.Background(), "both"); !errors.Is(err, d2dctl.ErrRespecNoToken) {
			t.Errorf("%s: second call: %v", c.scope, err)
		}
	}
}
