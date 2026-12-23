package gearscore

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// Mana data for the ManaModel adapter (card gsmanafile, study docs/probes/gsmanadata-study-2026-12-23.md). The file is
// embedded, outside the hashed config (not under plandata.FS). Every row carries a tag: V (checked against a table file),
// S (disassembly doc or trace) or U (not checked). A missing class, tier or row is an error naming the table and the key,
// never a default. This package does not import internal/resource: the regen rule is mirrored from
// internal/resource/manamodel.go ManaPerFrame256 and the two must stay equal.

//go:embed manadata.json
var manadataJSON []byte

const manadataSchema = "gearscore-manadata/1"

type manaRegenRow struct {
	Tag               string `json:"tag"`
	RegenColumn       int    `json:"regen_column"`
	FPS               int    `json:"fps"`
	Min256thsPerFrame int    `json:"min_256ths_per_frame"`
	Source            string `json:"source"`
}

type manaPotionRow struct {
	Tag    string `json:"tag"`
	Mana   int    `json:"mana"`
	Frames int    `json:"frames"`
	Source string `json:"source"`
}

type manaClassRow struct {
	Tag        string `json:"tag"`
	Code       string `json:"code"`
	PotionX100 int    `json:"potion_x100"`
	Source     string `json:"source"`
}

// ManaData is the parsed manadata.json.
type ManaData struct {
	Schema  string                   `json:"schema"`
	Regen   *manaRegenRow            `json:"regen"`
	Potions map[string]manaPotionRow `json:"potions"`
	Classes map[string]manaClassRow  `json:"classes"`
}

// ParseManaData parses and validates manadata JSON: schema, tags, positive numbers.
func ParseManaData(b []byte) (*ManaData, error) {
	var d ManaData
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("gearscore: manadata.json: %w", err)
	}
	if d.Schema != manadataSchema {
		return nil, fmt.Errorf("gearscore: manadata.json: schema %q, want %q", d.Schema, manadataSchema)
	}
	okTag := func(t string) bool { return t == "V" || t == "S" || t == "U" }
	if d.Regen == nil {
		return nil, fmt.Errorf("gearscore: manadata.json: no regen row")
	}
	if !okTag(d.Regen.Tag) || d.Regen.RegenColumn <= 0 || d.Regen.FPS <= 0 || d.Regen.Min256thsPerFrame <= 0 {
		return nil, fmt.Errorf("gearscore: manadata.json: bad regen row")
	}
	for k, p := range d.Potions {
		if !okTag(p.Tag) || p.Mana <= 0 || p.Frames <= 0 {
			return nil, fmt.Errorf("gearscore: manadata.json: bad potion row %q", k)
		}
	}
	for k, c := range d.Classes {
		if !okTag(c.Tag) || c.PotionX100 <= 0 || c.Code == "" {
			return nil, fmt.Errorf("gearscore: manadata.json: bad class row %q", k)
		}
	}
	return &d, nil
}

var (
	manaOnce sync.Once
	manaData *ManaData
	manaErr  error
)

// DefaultManaData returns the embedded mana data.
func DefaultManaData() (*ManaData, error) {
	manaOnce.Do(func() { manaData, manaErr = ParseManaData(manadataJSON) })
	return manaData, manaErr
}

func (d *ManaData) class(class string) (manaClassRow, error) {
	for name, c := range d.Classes {
		if strings.EqualFold(name, class) || strings.EqualFold(c.Code, class) {
			return c, nil
		}
	}
	return manaClassRow{}, fmt.Errorf("gearscore: mana data: unknown class %q in manadata.json classes", class)
}

// PotionFactorX100 is the class's mana potion factor in percent (150, 200 or 100).
func (d *ManaData) PotionFactorX100(class string) (int, error) {
	c, err := d.class(class)
	if err != nil {
		return 0, err
	}
	return c.PotionX100, nil
}

// PotionBase is the flat restore of the potion tier ("mp1".."mp5") and the frames it arrives over, before the class factor.
func (d *ManaData) PotionBase(tier string) (mana, frames int, err error) {
	p, ok := d.Potions[tier]
	if !ok {
		return 0, 0, fmt.Errorf("gearscore: mana data: no potion row %q in manadata.json potions (misc.txt mp1..mp5)", tier)
	}
	return p.Mana, p.Frames, nil
}

// PotionMana is the mana one drink of the tier restores for the class: base times the class factor.
func (d *ManaData) PotionMana(class, tier string) (float64, error) {
	f, err := d.PotionFactorX100(class)
	if err != nil {
		return 0, err
	}
	m, _, err := d.PotionBase(tier)
	if err != nil {
		return 0, err
	}
	return float64(m) * float64(f) / 100, nil
}

// RegenPerFrame256 is the natural regen in 256ths of mana a frame at maxMana, no bonus (mirror of
// internal/resource ManaPerFrame256 with bonus 0).
func (d *ManaData) RegenPerFrame256(maxMana int) int {
	if maxMana <= 0 {
		return 0
	}
	frames := d.Regen.RegenColumn * d.Regen.FPS
	return max(maxMana*256/frames, d.Regen.Min256thsPerFrame)
}

// RegenPerSec is the natural regen in points a second at maxMana with no recovery bonus.
func (d *ManaData) RegenPerSec(maxMana int) float64 {
	return float64(d.RegenPerFrame256(maxMana)) * float64(d.Regen.FPS) / 256
}
