package main

import (
	"net/http"
	"net/url"

	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/watch"
)

// The main-tab filter of the vault page (card vaultfilterbase): GET /api/lootfilter answers the real view over a small
// fixture base list (made-up grouping, a handful of names, not the game's tables), PUT never saves and answers a typed
// refusal. Variants by the page's query `lootfilter`: nobases (an older bot: no base list), migrated (the one-time note),
// locked (before the reveal). The page opens the sheet by itself with `filter=1` next to `vault=tabs`.
func lootFilterFixture(w http.ResponseWriter, r *http.Request) {
	variant := ""
	if ref, err := url.Parse(r.Referer()); err == nil {
		variant = ref.Query().Get("lootfilter")
	}
	if r.Method == http.MethodPut {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"ok":false,"code":"invalid","error":"the filter names a base item that does not exist","errors":[{"path":"filter.bases.zzz","msg":"unknown base item"}]}`))
		return
	}
	if variant == "locked" {
		js(w, map[string]any{"schema": watch.LootFilterSchema, "locked": true})
		return
	}
	f := lootrules.VaultFilter{V: lootrules.FilterVersion, On: true, Bases: map[string]string{"ssd": lootrules.BaseSkip, "scm": lootrules.BaseSkip, "orb": lootrules.BaseKeep}}
	if variant == "migrated" {
		f.Migrated = &lootrules.FilterMigration{From: 1, DroppedAlways: []string{"Crystal"}, DroppedNever: []string{"Monarch", "Arrows"}}
	}
	view := map[string]any{"schema": watch.LootFilterSchema, "seq": 3, "filter": f.Normalized(), "rows": lootrules.FilterRows(), "gems": lootrules.GemRows(),
		"gemGrades": lootrules.GemGrades, "allowlist": lootrules.Allowlist}
	if variant != "nobases" {
		view["bases"] = lootrules.BuildCatalog([]lootrules.BaseIn{
			{Code: "ssd", Name: "Short Sword", Type: "swor", TypeName: "Sword", Chain: []string{"swor", "weap"}, Tier: "normal"},
			{Code: "scm", Name: "Scimitar", Type: "swor", TypeName: "Sword", Chain: []string{"swor", "weap"}, Tier: "normal"},
			{Code: "9sc", Name: "Phase Blade", Type: "swor", TypeName: "Sword", Chain: []string{"swor", "weap"}, Tier: "exceptional"},
			{Code: "clm", Name: "Claymore", Type: "swor", TypeName: "Sword", Chain: []string{"swor", "weap"}, Tier: "normal", TwoHanded: true},
			{Code: "ajv", Name: "Maiden Javelin", Type: "ajav", TypeName: "Amazon Javelin", Chain: []string{"ajav", "jave", "weap"}, Tier: "normal", Class: "Amazon"},
			{Code: "orb", Name: "Eagle Orb", Type: "orb", TypeName: "Orb", Chain: []string{"orb", "weap"}, Tier: "normal", Class: "Sorceress"},
			{Code: "cap", Name: "Cap", Type: "helm", TypeName: "Helm", Chain: []string{"helm"}, Tier: "normal"},
			{Code: "dr1", Name: "Wolf Head", Type: "pelt", TypeName: "Druid Pelt", Chain: []string{"pelt", "helm"}, Tier: "normal", Class: "Druid"},
		})
	}
	js(w, view)
}

// mountLootFilter mounts the filter route and the assets the vault page loads for it.
func mountLootFilter(m *http.ServeMux) {
	m.HandleFunc("/api/lootfilter", lootFilterFixture)
	m.Handle(watch.VaultShopScript, watch.VaultShopAsset())
	m.Handle(watch.VaultFilterScript, watch.VaultFilterAsset())
	m.Handle(watch.VaultFilterStyle, watch.VaultFilterAsset())
}
