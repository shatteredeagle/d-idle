// Package playcapdata embeds the play-time cap value (data/playcap/playcap.json). The code is internal/playcap.
package playcapdata

import _ "embed"

// JSON is playcap.json.
//
//go:embed playcap.json
var JSON []byte
