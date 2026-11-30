// Package loadoutdata embeds the loadout data: the condition word table (words.json), the preview situations, the advisor
// rules and the survival words. The loaders are in
// internal/loadout.
package loadoutdata

import _ "embed"

// Words is words.json.
//
//go:embed words.json
var Words []byte

// Preview is preview.json: the editor's sample situations (card loadoutpreview).
//
//go:embed preview.json
var Preview []byte

// Advisor is advisor.json: the advisor note rules (card loadoutadvisor).
//
//go:embed advisor.json
var Advisor []byte

// Survival is survival.json: the survival dial and sliders as words over the stance knobs (card loadoutsurvival).
//
//go:embed survival.json
var Survival []byte
