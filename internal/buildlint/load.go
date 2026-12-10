package buildlint

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	capdata "d2lod-bot/data/capabilities"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

// LoadTables reads the skill table, the quests and the class list from the embedded data.
func LoadTables() (Tables, error) {
	var c struct {
		Skills map[string]struct {
			Class     string   `json:"class"`
			ReqLevel  int      `json:"reqLevel"`
			ReqSkills []string `json:"reqSkills"`
		} `json:"skills"`
		Generic map[string]json.RawMessage `json:"generic"`
	}
	if err := json.Unmarshal(capdata.JSON, &c); err != nil {
		return Tables{}, fmt.Errorf("buildlint: capabilities.json: %w", err)
	}
	t := Tables{Skills: map[string]Skill{}, Generic: map[string]bool{}}
	for n, s := range c.Skills {
		t.Skills[n] = Skill{Class: strings.ToLower(s.Class), ReqLevel: s.ReqLevel, ReqSkills: s.ReqSkills}
	}
	for n := range c.Generic {
		t.Generic[n] = true
	}
	raw, err := fs.ReadFile(plandata.FS, "quest-points.json")
	if err != nil {
		return Tables{}, err
	}
	if t.Quests, err = ParseQuests(raw); err != nil {
		return Tables{}, err
	}
	for i := d2.Class(0); !strings.HasPrefix(i.String(), "Class("); i++ {
		t.Classes = append(t.Classes, strings.ToLower(i.String()))
	}
	return t, nil
}

// LoadBuilds parses every plan table in the plandata snapshot.
func LoadBuilds() ([]Build, error) {
	var out []Build
	for _, id := range plandata.TableIDs(plandata.FS) {
		raw, err := fs.ReadFile(plandata.FS, "build-"+id+".json")
		if err != nil {
			return nil, err
		}
		b, err := ParseBuild(raw)
		if err != nil {
			return nil, fmt.Errorf("buildlint: build-%s.json: %w", id, err)
		}
		b.Name = id // the file name is the table id the catalogue and the config use
		out = append(out, b)
	}
	return out, nil
}

// LoadCatalog reads the build catalogue; a catalogue that fails its own validation comes back as Err.
func LoadCatalog() Catalog {
	c := Catalog{Default: map[string]string{}, Tables: map[string][]string{}}
	var doc struct {
		Builds []struct {
			ID           string   `json:"id"`
			Class        string   `json:"class"`
			Tables       []string `json:"tables"`
			ClassDefault bool     `json:"classDefault"`
		} `json:"builds"`
	}
	raw, err := fs.ReadFile(plandata.FS, plandata.CatalogFile)
	if err == nil {
		err = json.Unmarshal(raw, &doc)
	}
	if err != nil {
		c.Err = err
		return c
	}
	for _, b := range doc.Builds {
		c.Tables[b.ID] = b.Tables
		if b.ClassDefault {
			c.Default[strings.ToLower(b.Class)] = b.ID
		}
	}
	_, c.Err = plandata.Catalog()
	return c
}

// Run lints the embedded data end to end.
func Run() ([]Violation, error) {
	t, err := LoadTables()
	if err != nil {
		return nil, err
	}
	bs, err := LoadBuilds()
	if err != nil {
		return nil, err
	}
	return LintAll(t, bs, LoadCatalog()), nil
}
