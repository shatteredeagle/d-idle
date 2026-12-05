package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultkeep"
)

// vaultSampleFile is the side file that holds the last GET /api/vault answer of the run.
func vaultSampleFile(trace string) string {
	return strings.TrimSuffix(trace, ".bot.log") + ".vault.json"
}

// sampleVault reads GET /api/vault every `every` until ctx ends and keeps the last good answer in path (the viewer
// listener is gone when the bot has exited, so the end state is the last sample before it).
func sampleVault(ctx context.Context, view, token string, every time.Duration, path string) {
	client := &http.Client{Timeout: 10 * time.Second}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
		req, _ := http.NewRequestWithContext(ctx, "GET", view+"/api/vault", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		if resp.StatusCode == 200 && len(body) > 0 {
			_ = os.WriteFile(path, body, 0o644)
		}
	}
}

// addVaultFacts reads the hero's vault store (the bot has exited and closed it), the journal of the run and the last API
// sample into the state. Nothing is added for a scenario that asserts nothing on the vault.
func addVaultFacts(st *scenario.State, s scenario.Scenario, dataDir, hero, trace string, so seedOut) {
	if !scenario.NeedsVault(s) {
		return
	}
	dir := vault.HeroDir(filepath.Join(dataDir, "vaults"), hero)
	vf := &scenario.VaultFacts{}
	if store, err := vault.Open(dir, hero, vault.Options{NoSync: true}); err == nil {
		seeded := map[string]bool{}
		for _, id := range so.VaultIDs {
			seeded[id] = true
		}
		for _, r := range store.Dump() {
			vf.Records = append(vf.Records, scenario.VaultRecFact{ID: r.ID, Code: r.Code, State: string(r.State), Pin: r.Pin, Identified: r.Identified, Unlocked: r.Unlocked, Seeded: seeded[r.ID], Gold: r.Gold})
		}
		_ = store.Close()
		vf.Checked, vf.Findings = vaultCheck(dir)
		log, _ := os.ReadFile(filepath.Join(dir, vault.LogFile))
		bot, _ := os.ReadFile(trace)
		vf.Journal = scenario.BuildJournal(log, so.Seq, bot)
		st.Has = append(st.Has, "vault")
	}
	if b, err := os.ReadFile(vaultSampleFile(trace)); err == nil {
		vf.API = b
	}
	st.Vault = vf
}

// vaultCheck is `d2bot ops vault check --dir dir` without the hero's items (read only): the findings as lines. An unreadable
// store is a finding, not a silent pass.
func vaultCheck(dir string) (bool, []string) {
	var out []string
	fnd, err := vaultkeep.Check(dir, nil)
	if err != nil {
		return true, []string{"unreadable: " + err.Error()}
	}
	fnd = append(fnd, vaultkeep.CheckShop(dir)...)
	pos, err := vault.InspectFindings(dir)
	if err != nil {
		return true, []string{"unreadable: " + err.Error()}
	}
	for _, p := range pos {
		fnd = append(fnd, vaultkeep.Finding{Kind: p.Kind, ID: p.ID, Text: p.Text})
	}
	for _, f := range fnd {
		out = append(out, fmt.Sprintf("%s %s %s", f.Kind, f.ID, f.Text))
	}
	return true, out
}
