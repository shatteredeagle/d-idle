package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/vault"
)

// seedVault writes a vault with one record plus the side files a hero's vault dir holds.
func seedVault(t *testing.T, root, hero string) string {
	t.Helper()
	st, err := vault.OpenHero(root, hero, vault.Options{NoSync: true, Now: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Add(vault.Item{Raw: "aabbcc", Code: "rin", Name: "ring", Quality: 4, Ilvl: 10, Identified: true}); err != nil {
		t.Fatal(err)
	}
	st.Close()
	dir := vault.HeroDir(root, hero)
	for _, f := range []string{"sale.json", "shop.json", "cube.json", "carried.json", "merc-intents.json", "other.dat"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func clearArgs(dir string, extra ...string) []string {
	return append([]string{"vault", "clear", "--dir", dir, "--reason", "vault tabs graduation"}, extra...)
}

func TestOpsVaultClear(t *testing.T) {
	t.Setenv("D2BOT_RUN", "")
	for _, hero := range []string{"sorceress", "paladin"} {
		root := t.TempDir()
		dir := seedVault(t, root, hero)
		before, _ := os.ReadDir(dir)
		var out bytes.Buffer
		if code, err := opsMain(clearArgs(dir), &out); code != 2 || err == nil || !strings.Contains(err.Error(), "--confirm") {
			t.Fatalf("%s: no --confirm: %d %v", hero, code, err)
		}
		if got, _ := os.ReadDir(dir); len(got) != len(before) {
			t.Fatalf("%s: dry call changed the vault", hero)
		}
		if code, err := opsMain(clearArgs(dir, "--confirm"), &out); code != 0 || err != nil {
			t.Fatalf("%s: %d %v %s", hero, code, err, out.String())
		}
		for _, want := range []string{`"event":"vault-clear"`, `"reason":"vault tabs graduation"`, `"records":1`, `"items":1`} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%s: log line misses %s: %s", hero, want, out.String())
			}
		}
		if strings.Count(strings.TrimSpace(out.String()), "\n") != 0 {
			t.Errorf("%s: more than one line: %s", hero, out.String())
		}
		if left, _ := os.ReadDir(dir); len(left) != 0 {
			t.Errorf("%s: fresh vault is not empty: %d files", hero, len(left))
		}
		arch, _ := filepath.Glob(dir + ".cleared-*")
		if len(arch) != 1 {
			t.Fatalf("%s: archives %v", hero, arch)
		}
		moved, _ := os.ReadDir(arch[0])
		if len(moved) != len(before) {
			t.Errorf("%s: archive has %d files, vault had %d", hero, len(moved), len(before))
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "vault-clear.log")); err != nil {
			t.Errorf("%s: no vault-clear.log: %v", hero, err)
		}
		// idempotent: the second call has nothing to clear and moves nothing more
		out.Reset()
		if code, err := opsMain(clearArgs(dir, "--confirm"), &out); code != 0 || err != nil || !strings.Contains(out.String(), "nothing to clear") {
			t.Errorf("%s: second call: %d %v %s", hero, code, err, out.String())
		}
		if arch2, _ := filepath.Glob(dir + ".cleared-*"); len(arch2) != 1 {
			t.Errorf("%s: second call made another archive", hero)
		}
		// the bot recreates the vault on start: the store opens the empty dir
		st, err := vault.OpenHero(root, hero, vault.Options{NoSync: true, Now: time.Now})
		if err != nil {
			t.Fatalf("%s: reopen: %v", hero, err)
		}
		if st.Status().Count != 0 {
			t.Errorf("%s: fresh vault holds records", hero)
		}
		st.Close()
	}
}

func TestOpsVaultClearMissingDirIsNothing(t *testing.T) {
	t.Setenv("D2BOT_RUN", "")
	var out bytes.Buffer
	if code, err := opsMain(clearArgs(filepath.Join(t.TempDir(), "h", "vault"), "--confirm"), &out); code != 0 || err != nil {
		t.Fatalf("%d %v", code, err)
	}
}

func TestOpsVaultClearUsage(t *testing.T) {
	t.Setenv("D2BOT_RUN", "")
	var out bytes.Buffer
	dir := filepath.Join(t.TempDir(), "h", "vault")
	for _, a := range [][]string{
		{"vault", "clear", "--confirm"},
		{"vault", "clear", "--dir", dir, "--confirm"},                                // no reason
		{"vault", "clear", "--dir", filepath.Dir(dir), "--reason", "r", "--confirm"}, // not a vault dir
	} {
		if code, err := opsMain(a, &out); code != 2 || err == nil {
			t.Errorf("%v: %d %v", a, code, err)
		}
	}
}

func TestOpsVaultClearRefusesWhileHeld(t *testing.T) {
	root := t.TempDir()
	dir := seedVault(t, root, "sorceress")

	t.Run("D2BOT_RUN", func(t *testing.T) {
		t.Setenv("D2BOT_RUN", "gate1")
		var out bytes.Buffer
		if code, err := opsMain(clearArgs(dir, "--confirm"), &out); code != 1 || !errors.Is(err, errVaultBusy) {
			t.Fatalf("%d %v", code, err)
		}
	})
	t.Run("process holds a file", func(t *testing.T) {
		t.Setenv("D2BOT_RUN", "")
		fake := t.TempDir()
		fdDir := filepath.Join(fake, "4242", "fd")
		if err := os.MkdirAll(fdDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(dir, vault.LogFile), filepath.Join(fdDir, "7")); err != nil {
			t.Fatal(err)
		}
		old := procRoot
		procRoot = fake
		defer func() { procRoot = old }()
		var out bytes.Buffer
		code, err := opsMain(clearArgs(dir, "--confirm"), &out)
		if code != 1 || !errors.Is(err, errVaultBusy) || !strings.Contains(err.Error(), "4242") {
			t.Fatalf("%d %v", code, err)
		}
	})
	if left, _ := os.ReadDir(dir); len(left) == 0 {
		t.Fatal("a refused clear moved the vault")
	}
	if a, _ := filepath.Glob(dir + ".cleared-*"); len(a) != 0 {
		t.Fatalf("a refused clear left an archive: %v", a)
	}
}
