package scenario

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// CorpseSeed is pre.corpse: the bot's death log (deaths.json of the instance directory) holds one unretrieved death whose
// body carries gear worth Value, so the bot believes a corpse is outstanding (internal/bot corpseOutstanding reads
// exactly that: a record not retrieved, not older than two hours, worth at least bot.corpseValueMin). The game holds no
// body: this stages the bot's belief, not the world. U: not run against a live bot; the run is CHEATED and mechanics
// evidence only (it answers "does the save point defer", never "does the bot fetch the corpse").
type CorpseSeed struct {
	Area     int    `json:"area,omitempty"`      // area id of the death (default 2, Blood Moor)
	AreaName string `json:"area_name,omitempty"` // default "Blood Moor"
	X        int    `json:"x,omitempty"`
	Y        int    `json:"y,omitempty"`
	Value    int    `json:"value"`             // estimated gold value of the gear on the body; must reach bot.corpseValueMin (default 1000)
	AgoMin   int    `json:"ago_min,omitempty"` // minutes since the death, 0 to 100 (the bot ignores bodies older than 2 h); default 10
	Level    int    `json:"level,omitempty"`   // default 1
}

// Validate refuses a record the bot would ignore.
func (c CorpseSeed) Validate() error {
	if c.Value < 1000 {
		return fmt.Errorf("value %d is below the bot's default corpse threshold 1000 (the record would be ignored)", c.Value)
	}
	if c.AgoMin < 0 || c.AgoMin > 100 {
		return fmt.Errorf("ago_min %d (want 0 to 100: the bot ignores bodies older than 2 hours)", c.AgoMin)
	}
	return nil
}

// corpseRecord and corpseLog mirror the fields of bot.DeathRecord and the death log file that the bot reads
// (cmd/d2scenario's test unmarshals the file into bot.DeathRecord so a rename shows up there).
type corpseRecord struct {
	Time        time.Time          `json:"time"`
	Area        int                `json:"area"`
	AreaName    string             `json:"areaName"`
	Pos         struct{ X, Y int } `json:"pos"`
	Level       int                `json:"level"`
	Difficulty  string             `json:"difficulty"`
	Killer      string             `json:"killer"`
	CorpseValue int                `json:"corpseValue"`
	Why         string             `json:"why"`
}

type corpseLog struct {
	Version int            `json:"version"`
	Records []corpseRecord `json:"records"`
	Total   int            `json:"total"`
}

// Seed writes deaths.json into instDir. now nil is the wall clock.
func (c CorpseSeed) Seed(instDir string, now func() time.Time) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if now == nil {
		now = time.Now
	}
	ago := c.AgoMin
	if ago == 0 {
		ago = 10
	}
	rec := corpseRecord{Time: now().Add(-time.Duration(ago) * time.Minute).UTC(), Area: c.Area, AreaName: c.AreaName,
		Level: c.Level, Difficulty: "normal", Killer: "scenario", CorpseValue: c.Value, Why: "SETUP: pre.corpse"}
	rec.Pos.X, rec.Pos.Y = c.X, c.Y
	if rec.Area == 0 {
		rec.Area, rec.AreaName = 2, "Blood Moor"
	}
	if rec.Level == 0 {
		rec.Level = 1
	}
	b, err := json.MarshalIndent(corpseLog{Version: 1, Records: []corpseRecord{rec}, Total: 1}, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(instDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(instDir, "deaths.json"), b, 0o644)
}
