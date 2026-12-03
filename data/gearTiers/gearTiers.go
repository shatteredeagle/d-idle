// Package geartiersdata embeds the fixed gear tiers per class (card gearsetup, docs/research/fixed-loadouts-2026-12-02.md).
// The loader and the rules are in internal/scenario/geartier.go.
package geartiersdata

import "embed"

// Files holds <class>.json, the class name in lower case.
//
//go:embed *.json
var Files embed.FS
