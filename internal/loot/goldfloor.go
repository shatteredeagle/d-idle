package loot

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"d2lod-bot/internal/d2"
)

//go:embed goldfloor.json
var goldFloorJSON []byte

type goldFloorRow struct {
	Difficulty  string `json:"difficulty"`
	PoorBelow   int    `json:"poorBelow"`
	PoorMinSell int    `json:"poorMinSell"`
}

var (
	gfOnce sync.Once
	gfRows []goldFloorRow
	gfErr  error
)

func loadGoldFloor() ([]goldFloorRow, error) {
	gfOnce.Do(func() {
		var f struct {
			Rows []goldFloorRow `json:"rows"`
		}
		if gfErr = json.Unmarshal(goldFloorJSON, &f); gfErr != nil {
			gfErr = fmt.Errorf("loot: goldfloor.json: %w", gfErr)
			return
		}
		for i, r := range f.Rows {
			if !knownDifficulty(r.Difficulty) || r.PoorBelow < 0 || r.PoorMinSell < 0 {
				gfErr = fmt.Errorf("loot: goldfloor.json row %d invalid (difficulty %q)", i, r.Difficulty)
				return
			}
		}
		gfRows = f.Rows
	})
	return gfRows, gfErr
}

// GoldFloor returns the poor-mode gold line and the sell value a junk item needs in the difficulty: the knob values given,
// raised by the difficulty's row when one exists. A broken data file returns the knob values and the error.
func GoldFloor(diff d2.Difficulty, poorBelow, minSell int) (int, int, error) {
	rows, err := loadGoldFloor()
	if err != nil {
		return poorBelow, minSell, err
	}
	for _, r := range rows {
		if strings.EqualFold(r.Difficulty, diff.String()) {
			return max(poorBelow, r.PoorBelow), max(minSell, r.PoorMinSell), nil
		}
	}
	return poorBelow, minSell, nil
}
