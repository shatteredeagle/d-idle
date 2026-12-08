package d2dctl_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/cheat"
	"d2lod-bot/internal/d2dctl"
)

func newRespecGold(t *testing.T, measured bool, replies ...string) (*d2dctl.RespecGoldVerb, func() []string, *cheat.Ledger) {
	t.Helper()
	path, lines := payServer(t, replies...)
	c := d2dctl.New(path, d2dctl.Options{Timeout: 2 * time.Second})
	t.Cleanup(func() { c.Close() })
	led := cheat.NewLedger(filepath.Join(t.TempDir(), "cheats.jsonl"))
	return &d2dctl.RespecGoldVerb{C: c, Ledger: led, Actor: "bot:respec", Instance: "i0", Character: "Hero", Measured: func() bool { return measured }}, lines, led
}

// The reply shape follows the fork's unit test (U: no live d2d ran it).
const respecGoldReply = `{"ok":true,"order":"plan-1","difficulty":0,"token_touched":false,"before":{"skill_pts":0,"stat_pts":0,"str":30,"ene":10,"dex":20,"vit":25,"max_life":100,"max_mana":50,"max_stamina":90,"skill_levels":12},` +
	`"after":{"skill_pts":12,"stat_pts":30,"str":20,"ene":10,"dex":25,"vit":10,"max_life":70,"max_mana":50,"max_stamina":80,"skill_levels":0}}` + "\nok\n"

func TestRespecGoldReplyAndLedger(t *testing.T) {
	v, lines, led := newRespecGold(t, false, respecGoldReply)
	r, err := v.RespecGold(context.Background(), "plan-1")
	if err != nil {
		t.Fatal(err)
	}
	if r.Order != "plan-1" || r.TokenTouched || r.After.SkillLevels != 0 || r.After.SkillPts != 12 || r.Before.SkillLevels != 12 {
		t.Fatalf("result %+v", r)
	}
	if got := strings.Join(lines(), "|"); got != "debug respecgold plan-1" {
		t.Fatalf("lines %q", got)
	}
	es, err := led.List(cheat.Filter{Kind: d2dctl.KindD2DDebug})
	if err != nil || len(es) != 2 || es[0].Success || !es[1].Success || !strings.HasPrefix(es[1].Reason, d2dctl.ReasonRespecGold) {
		t.Fatalf("ledger %v %+v", err, es)
	}
}

func TestRespecGoldRefusals(t *testing.T) {
	for _, c := range []struct {
		reply string
		want  error
	}{
		{"err respec gold off: debug respecgold needs d2d --respec-gold\n", d2dctl.ErrRespecGoldOff},
		{"err lab verbs off: debug respecgold needs d2d --lab-verbs\n", d2dctl.ErrRespecGoldOff},
		{"err not-paid: order x was not paid by debug paygold; nothing changed\n", d2dctl.ErrRespecGoldNotPaid},
		{"err used: order x already reset; nothing changed\n", d2dctl.ErrRespecGoldUsed},
		{"err measured-run: respecgold is refused\n", d2dctl.ErrRespecGoldMeasured},
	} {
		v, _, _ := newRespecGold(t, false, c.reply)
		if _, err := v.RespecGold(context.Background(), "x"); !errors.Is(err, c.want) {
			t.Errorf("%q: %v want %v", c.reply, err, c.want)
		}
	}
}

// Measured and a bad order id never reach the fork or the ledger.
func TestRespecGoldMeasuredSendsNothing(t *testing.T) {
	v, lines, led := newRespecGold(t, true, respecGoldReply)
	if _, err := v.RespecGold(context.Background(), "x"); !errors.Is(err, d2dctl.ErrRespecGoldMeasured) {
		t.Fatalf("measured: %v", err)
	}
	if _, err := v.RespecGold(context.Background(), "bad id"); err == nil {
		t.Fatal("bad id accepted")
	}
	if es, _ := led.List(cheat.Filter{}); len(es) != 0 || len(lines()) != 0 {
		t.Fatalf("sent %v ledger %v", lines(), es)
	}
}

func TestRespecGoldFakeNeedsAPaidOrderOnce(t *testing.T) {
	f := &d2dctl.RespecGoldFake{Paid: map[string]bool{"a": true}, Pts: d2dctl.RespecPoints{Str: 30, SkillLevels: 5}, Base: d2dctl.RespecPoints{Str: 20}}
	ctx := context.Background()
	if _, err := f.RespecGold(ctx, "b"); !errors.Is(err, d2dctl.ErrRespecGoldNotPaid) {
		t.Fatal(err)
	}
	r, err := f.RespecGold(ctx, "a")
	if err != nil || r.After.SkillPts != 5 || r.After.StatPts != 10 || r.TokenTouched {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := f.RespecGold(ctx, "a"); !errors.Is(err, d2dctl.ErrRespecGoldUsed) {
		t.Fatal(err)
	}
}
