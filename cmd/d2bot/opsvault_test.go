package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/vault"
)

// `d2bot ops vault check`: read only, exit 0 clean, 1 with findings, 2 on a usage error.
func TestOpsVaultCheck(t *testing.T) {
	for _, hero := range []string{"sorceress", "paladin"} {
		root := t.TempDir()
		st, err := vault.OpenHero(root, hero, vault.Options{NoSync: true, Now: time.Now})
		if err != nil {
			t.Fatal(err)
		}
		rec, err := st.Add(vault.Item{Raw: "aabbcc", Code: "rin", Name: "ring", Quality: 4, Ilvl: 10, Identified: true})
		if err != nil {
			t.Fatal(err)
		}
		dir := vault.HeroDir(root, hero)
		var out bytes.Buffer
		if code, err := opsMain([]string{"vault", "check", "--dir", dir}, &out); code != 0 || err != nil || !strings.Contains(out.String(), "0 finding(s)") {
			t.Fatalf("clean: %d %v %q", code, err, out.String())
		}
		if _, err := st.Reserve([]string{rec.ID}, "s-lost", 0); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		if code, _ := opsMain([]string{"vault", "check", "--dir", dir}, &out); code != 1 || !strings.Contains(out.String(), "orphan-hold") {
			t.Fatalf("orphan hold: %d %q", code, out.String())
		}
		if code, err := opsMain([]string{"vault", "repair"}, &out); code != 2 || err == nil {
			t.Fatalf("unknown verb: %d %v", code, err)
		}
		if code, err := opsMain([]string{"vault", "check", "--dir", root + "/none"}, &out); code != 1 || err == nil {
			t.Fatalf("missing vault: %d %v", code, err)
		}
		st.Close()
	}
}

// Tab positions (card tabstore): a log line whose position overlaps an earlier record is a finding (the record went to the shelf).
func TestOpsVaultCheckTabFindings(t *testing.T) {
	for _, hero := range []string{"sorceress", "paladin"} {
		root := t.TempDir()
		on := true
		st, err := vault.OpenHero(root, hero, vault.Options{NoSync: true, Now: time.Now, Tabs: func() bool { return on }})
		if err != nil {
			t.Fatal(err)
		}
		_, err = st.AddAt(vault.Item{Raw: "aabbcc", Code: "wsp", Name: "sword", Quality: 4, Ilvl: 10}, &vault.At{Tab: vault.MainTab, W: 1, H: 3}, 0)
		if err != nil {
			t.Fatal(err)
		}
		st.Close()
		dir := vault.HeroDir(root, hero)
		var out bytes.Buffer
		if code, err := opsMain([]string{"vault", "check", "--dir", dir}, &out); code != 0 || err != nil {
			t.Fatalf("clean tabs vault: %d %v %q", code, err, out.String())
		}
		line := `{"seq":99,"ev":"add","id":"v-dup","t":"2026-11-28T00:00:00Z","item":{"id":"v-dup","hero":"` + hero +
			`","raw":"ddeeff","code":"cap","q":2,"ilvl":5,"identified":false,"found":{"t":"2026-11-28T00:00:00Z"},"value":1},"at":{"tab":"main","x":0,"y":1,"w":2,"h":2}}` + "\n"
		f, err := os.OpenFile(filepath.Join(dir, vault.LogFile), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		f.WriteString(line)
		f.Close()
		out.Reset()
		if code, _ := opsMain([]string{"vault", "check", "--dir", dir}, &out); code != 1 || !strings.Contains(out.String(), "overlap") || !strings.Contains(out.String(), "v-dup") {
			t.Fatalf("overlap: %d %q", code, out.String())
		}
	}
}
