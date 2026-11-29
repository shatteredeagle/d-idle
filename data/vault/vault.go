// Package vaultdata embeds the Ethereal Vault tables (data/vault/*.json). The engine is in internal/vault.
package vaultdata

import _ "embed"

// Capacity is capacity.json (tier table).
//
//go:embed capacity.json
var Capacity []byte

// Value is value.json (trim value function).
//
//go:embed value.json
var Value []byte

// Ether is ether.json (ETHER earn sources).
//
//go:embed ether.json
var Ether []byte

// Tabs is tabs.json (the vault tab geometry, starting tabs, stackable types, caps and prices; card tabplace). The
// recorder and the store read it through internal/vaultplace (card tabwire): it is the only source of those values.
//
//go:embed tabs.json
var Tabs []byte

// RecipeBook is recipebook.json (the cube recipe book: group rules, the hide_name flag and the Can make now unlock; card
// vaultrecipes). The recipes themselves are the loaded cubemain table, never a copy.
//
//go:embed recipebook.json
var RecipeBook []byte
