package main

import "testing"

// Card vaultgrad: the tab model is the vault (no knob); only a measured run (D2BOT_RUN set) keeps the item-count store.
// The vault is per hero and reads no class table, so the rule is the same for every class and build.
func TestTabsEnabledIsOnExceptInAMeasuredRun(t *testing.T) {
	t.Setenv("D2BOT_RUN", "")
	if !tabsEnabled() {
		t.Fatal("a hero's own play keeps the vault in tabs")
	}
	t.Setenv("D2BOT_RUN", "gate-0001")
	if tabsEnabled() {
		t.Fatal("a measured run keeps the item-count store")
	}
}
