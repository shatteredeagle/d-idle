package main

import (
	"log/slog"
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/apppreset"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/effcfg"
	"d2lod-bot/internal/env"
)

// effcfg describes the app config by replaying the layers; this test binds that replay to the real d2bot code: every knob
// of the real tuning equals the dump's value, and the d2d arguments d2bot builds equal the dump's argv.
func TestEffectiveConfigMatchesTheRealApp(t *testing.T) {
	c, err := effcfg.Resolve(effcfg.Input{Mode: effcfg.ModeApp, Repo: "../..", Getenv: func(string) string { return "" }})
	if err != nil {
		t.Fatal(err)
	}
	tune, _, err := withPlayerTuning(bot.Config{}, ladderOptions{on: true, overlayDir: "/ov"}).BuildTuning()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range env.Knobs() {
		got, err := bot.GetKnob(&tune, k)
		if err != nil {
			t.Fatal(err)
		}
		if want := c.Knobs[k.Key].Value; got != want {
			t.Errorf("knob %s: d2bot resolves %v, effcfg dump says %v", k.Key, got, want)
		}
	}
	var o options
	o.managed = true
	o.d2d.toggle, o.d2d.overlay, o.d2d.extraArgs = apppreset.Toggles, "<bundle>/overlay", apppreset.D2DArgs
	got := d2dConfig(o, slog.New(slog.DiscardHandler), &tune, nil, "/home").ExtraArgs
	if !slices.Equal(got, c.Engine.Argv) {
		t.Errorf("d2d argv: d2bot builds %q, effcfg dump says %q", strings.Join(got, " "), strings.Join(c.Engine.Argv, " "))
	}
}
