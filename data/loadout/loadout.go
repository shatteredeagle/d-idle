// Package loadoutdata embeds the loadout condition word table (data/loadout/words.json). The loader is in
// internal/loadout (words.go).
package loadoutdata

import _ "embed"

// Words is words.json.
//
//go:embed words.json
var Words []byte
