// Package savingspotdata embeds the savings-pot rate (data/savingspot/savingspot.json). The code is internal/savingspot.
package savingspotdata

import _ "embed"

// JSON is savingspot.json.
//
//go:embed savingspot.json
var JSON []byte
