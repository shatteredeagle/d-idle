package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestPlanJSON(t *testing.T) {
	p, err := BuildPlan(testInput(true, nil))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := p.WriteJSON(&b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "sekret") {
		t.Error("the tap token is not masked")
	}
	var got planJSON
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Bot.Name != "d2bot" || got.Env["D2DVIEW_TOKEN"] != "***" || got.Env["D2BOT_WATCH_TOKEN_FILE"] == "***" || got.Ctl != p.Ctl {
		t.Errorf("%+v", got)
	}
}

func TestRunDryRunJSON(t *testing.T) {
	d, fr, out, errb, game := setupMachine(t)
	if rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "1", "--dry-run", "--json"}, d); rc != exitOK || fr.events() != "" {
		t.Fatalf("rc %d %s %s", rc, errb, fr.events())
	}
	var got planJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got.Tap.Name != "d2dview" || len(got.Bot.Args) == 0 {
		t.Errorf("%+v", got)
	}
	if args := strings.Join(got.Bot.Args, " "); !strings.Contains(args, "--d2d-args --item-verbs --vault-verbs") || strings.Contains(args, "vault-pay") {
		t.Errorf("engine flags missing from the dry-run plan: %s", args)
	}
	errb.Reset()
	if rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "1", "--json"}, d); rc != exitSetup || !strings.Contains(errb.String(), "--dry-run") {
		t.Errorf("--json alone: rc %d %s", rc, errb)
	}
}
