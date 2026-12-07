package main

import (
	"os"
	"regexp"
	"testing"
)

// The Vault page words (card uivault2): no jargon the player never met, and no question in a page string (the sheets say what the
// button does, in a statement). tools/uishots/vaultcheck.py checks the same on the rendered page at 390 and 1280 px.
func TestVaultPageWords(t *testing.T) {
	b, err := os.ReadFile("../../internal/watch/web/vault.json")
	if err != nil {
		t.Fatal(err)
	}
	deny := regexp.MustCompile(`\bEther\b[^e]`)
	for _, m := range deny.FindAll(b, -1) {
		t.Errorf("vault.json says %q: the page calls the wallet Vault points", m)
	}
	for _, m := range regexp.MustCompile(`"[A-Za-z]+": "[^"]*\?"`).FindAll(b, -1) {
		if string(m) != `"legend"` {
			t.Errorf("vault.json has a question: %s", m)
		}
	}
}
