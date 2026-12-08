// Package modevarsdata embeds the mode overlay files (docs/modevars.md); internal/bot parses them.
package modevarsdata

import _ "embed"

// Hardcore is data/modevars/hardcore.json.
//
//go:embed hardcore.json
var Hardcore []byte
