package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/cheat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dsrc"
)

// TestLiveRespecD2D is the live check of card respecdriver (docs/probes/respec-verb-2026-12-04.md). Skipped unless D2D_SOCK names
// the control socket of a fork started with --lab-verbs and D2BOT_LIVE_RESPEC is "dialog" or "verb". It runs on a THROWAWAY lab hero
// only: every setup write is a ledgered debug verb, so the hero is CHEATED and the numbers test mechanics, never game balance.
//
//	dialog: spend points by setup writes, open the token (quest 41), run the real Akara dialog (GoToAkara, the respec line,
//	        the confirm menu, Yes), read back from the game.
//	verb:   the same hero state, `debug respec stats` through the verb client; the read-back must show skills kept, stats refunded,
//	        token consumed; a second call must be refused with the typed no-token error.
//
// D2BOT_RESPEC_OUT, when set, receives the JSON record of the run.
func TestLiveRespecD2D(t *testing.T) {
	sock, mode := os.Getenv("D2D_SOCK"), os.Getenv("D2BOT_LIVE_RESPEC")
	if sock == "" || mode == "" {
		t.Skip("D2D_SOCK and D2BOT_LIVE_RESPEC not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	c := d2dctl.New(sock, d2dctl.Options{Timeout: 20 * time.Second})
	defer c.Close()
	ledger := cheat.NewLedger(filepath.Join(t.TempDir(), "cheats.jsonl"))
	if p := os.Getenv("D2BOT_RESPEC_LEDGER"); p != "" {
		ledger = cheat.NewLedger(p)
	}
	rec := map[string]any{"mode": mode, "hero": "throwaway lab hero (CHEATED setup)"}
	defer func() { // the record is written even when a step fails: the menu lines are the evidence
		if p := os.Getenv("D2BOT_RESPEC_OUT"); p != "" {
			b, _ := json.MarshalIndent(rec, "", " ")
			_ = os.WriteFile(p, b, 0o644)
		}
	}()
	setup := func(verb, reason string) {
		t.Helper()
		e := cheat.Entry{Time: time.Now().UTC(), Actor: "agent:respecdriver", Instance: "d2d", Character: "lab", Kind: d2dctl.KindD2DDebug,
			Params: map[string]any{"verb": verb}, Reason: reason}
		if err := ledger.Append(e); err != nil {
			t.Fatal(err)
		}
		r, err := c.Do(ctx, verb)
		if err != nil {
			t.Fatalf("%s: %v", verb, err)
		}
		e.Time, e.Success = time.Now().UTC(), true
		if err := ledger.Append(e); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s -> %q", verb, r.Rest)
	}
	for _, kv := range strings.Split(envOr("D2BOT_RESPEC_SKILLS", "36:6,38:3"), ",") { // skill id:level, class skills of the hero's class
		id, lvl, _ := strings.Cut(kv, ":")
		setup("debug points "+id+" "+lvl, "SETUP: class skill "+id+" to base level "+lvl+" so there is something to refund")
	}
	setup("debug stat 3 40", "SETUP: vitality 40 so the stat refund is visible")
	setup("debug stat 4 0", "SETUP: no unspent stat points before the reset")
	setup("debug stat 5 0", "SETUP: no unspent skill points before the reset")
	setup("debug quest set 41 0x2002", "SETUP: the Den of Evil reward claimed (quest 41 open, bits 13 and 1), as the game leaves it")

	src := d2dsrc.New(c, d2dsrc.Options{Logf: func(string, ...any) {}})
	ak := &akaraD2D{C: c, Snap: src.Snapshot, Progress: src.Progress, Now: time.Now, Classes: nil}
	read := func(label string) bot.RespecReadback {
		rb, err := ak.ReadBack(ctx)
		if err != nil {
			t.Fatalf("%s: read-back: %v", label, err)
		}
		s, _ := src.Snapshot()
		levels := 0
		for _, sk := range s.Player.Skills {
			levels += sk.Level
		}
		base, _, _ := c.BaseAttrs(ctx)
		rec[label] = map[string]any{"skillPts": rb.SkillPts, "statPts": rb.StatPts, "skillsZero": rb.SkillsZero, "token": rb.Token.String(),
			"skillLevelSum": levels, "baseAttrs(str,dex,vit,ene)": base, "clvl": s.Player.Level}
		t.Logf("%s: %+v levels %d base %v", label, rb, levels, base)
		return rb
	}
	before := read("before")
	if before.Token != d2.TokenOpen {
		t.Fatalf("the token does not read open before the reset: %v", before.Token)
	}
	switch mode {
	case "dialog":
		if err := ak.GoToAkara(ctx); err != nil {
			t.Fatal(err)
		}
		m, _ := c.Menu(ctx)
		rec["akaraMenu"] = m.Items
		if err := ak.PickRespecLine(ctx); err != nil {
			t.Fatal(err)
		}
		for i := range 8 { // what the menu shows over the next seconds (the confirm menu must come up)
			time.Sleep(500 * time.Millisecond)
			cm, _ := c.Menu(ctx)
			rec[fmt.Sprintf("menuAfterPick%d", i)] = cm.Items
		}
		if err := ak.Confirm(ctx); err != nil {
			t.Fatal(err)
		}
		var rb bot.RespecReadback
		for range 10 {
			time.Sleep(500 * time.Millisecond)
			if rb = read("after"); rb.Token == d2.TokenUsed {
				break
			}
		}
		if rb.Token != d2.TokenUsed || !rb.SkillsZero {
			t.Fatalf("after Yes: %+v", rb)
		}
		if r, err := c.Debug(ctx, "quest", "words"); err == nil {
			rec["questWordsAfter"] = r.Lines
		}
	case "verb":
		v := &d2dctl.RespecVerb{C: c, Ledger: ledger, Actor: "agent:respecdriver", Instance: "d2d", Character: "lab", Reason: "live check of the verb, scope stats", Measured: func() bool { return false }}
		res, err := v.Respec(ctx, "stats")
		if err != nil {
			t.Fatal(err)
		}
		rec["verbReply"] = res
		rec["verbRawReply"] = v.LastReply
		after := read("after")
		if after.SkillsZero || res.TokenAfter != "used" || res.After.SkillLevels != res.Before.SkillLevels || res.After.StatPts <= res.Before.StatPts {
			t.Fatalf("stats scope: skills must be kept, stats refunded, token used: %+v", res)
		}
		_, err = v.Respec(ctx, "both")
		rec["secondCall"] = fmt.Sprint(err)
		if err == nil {
			t.Fatal("the second call must be refused")
		}
	}
}
