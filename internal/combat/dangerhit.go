package combat

import (
	_ "embed"
	"encoding/json"
	"strings"

	"d2lod-bot/internal/data"
)

//go:embed dangerhit.json
var dangerHitJSON []byte

type dangerHitRow struct {
	Prefix string `json:"prefix"`
	Ms     int    `json:"ms"`
}

// dangerHitRows is the cycle table (dangerhit.json), parsed once; a broken file panics at start, as the other tables do.
var dangerHitRows = func() []dangerHitRow {
	var f struct {
		Rows []dangerHitRow `json:"rows"`
	}
	if err := json.Unmarshal(dangerHitJSON, &f); err != nil {
		panic("combat: dangerhit.json: " + err.Error())
	}
	return f.Rows
}()

// HitSecOfFamily is one monster's seconds between two attacks from the cycle table, 0 when its family has no row (the
// caller then keeps the flat DangerHitMs). The longest matching prefix wins.
func HitSecOfFamily(m *data.Monster) float64 {
	if m == nil {
		return 0
	}
	best := dangerHitRow{}
	for _, r := range dangerHitRows {
		if strings.HasPrefix(m.Key, r.Prefix) && len(r.Prefix) > len(best.Prefix) {
			best = r
		}
	}
	return float64(best.Ms) / 1000
}
