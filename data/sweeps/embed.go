// Package sweepsdata embeds the route-sweep data (docs/process/route-sweeps.md; the code is internal/sweep).
package sweepsdata

import _ "embed"

// Coverage is coverage.json (didle.sweeps.coverage/1): every Act 1 and 2 quest and area with its evidence.
//
//go:embed coverage.json
var Coverage []byte

// Segments is segments.json (didle.sweeps.segments/1): start state, goal and budget of each swept stretch.
//
//go:embed segments.json
var Segments []byte
