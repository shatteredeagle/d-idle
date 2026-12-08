package reach

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// FromCharstatsTSV builds the class table from an extracted charstats.txt (the tab-separated table internal/data
// extracts; V: columns class, str, dex, int, vit, LifePerLevel, ManaPerLevel, LifePerVitality, ManaPerMagic,
// StatPerLevel read from the cache of the repo's own extraction, 2026-12-08). The level 1 pools are NOT columns of
// charstats.txt (hpadd 30 is the same for every class and does not give the known 40 of the Sorceress), so they come
// from start and stay S except the Sorceress (sorc-b probe). The "Expansion" separator row is skipped.
func FromCharstatsTSV(r io.Reader, start map[string][2]int) (*Tables, error) {
	sc := bufio.NewScanner(r)
	if !sc.Scan() {
		return nil, fmt.Errorf("reach: charstats tsv is empty")
	}
	col := map[string]int{}
	for i, h := range strings.Split(sc.Text(), "\t") {
		col[h] = i
	}
	for _, h := range []string{"class", "str", "dex", "int", "vit", "LifePerLevel", "ManaPerLevel", "LifePerVitality", "ManaPerMagic", "StatPerLevel"} {
		if _, ok := col[h]; !ok {
			return nil, fmt.Errorf("reach: charstats tsv has no column %q", h)
		}
	}
	t := &Tables{Classes: map[string]Class{}, BaseStats: map[string][4]int{}}
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		get := func(h string) string {
			if i := col[h]; i < len(f) {
				return f[i]
			}
			return ""
		}
		name := strings.ToLower(get("class"))
		if name == "" || name == "expansion" {
			continue
		}
		var err error
		n := func(h string) int {
			v, e := strconv.Atoi(get(h))
			if e != nil && err == nil {
				err = fmt.Errorf("reach: charstats %s column %s: %w", name, h, e)
			}
			return v
		}
		c := Class{LifePerLevel: n("LifePerLevel"), ManaPerLevel: n("ManaPerLevel"), LifePerVit: n("LifePerVitality"),
			ManaPerEnergy: n("ManaPerMagic"), StatPerLevel: n("StatPerLevel")}
		t.BaseStats[name] = [4]int{n("str"), n("dex"), n("vit"), n("int")}
		if err != nil {
			return nil, err
		}
		s, ok := start[name]
		if !ok {
			return nil, fmt.Errorf("reach: no level 1 pools for class %q", name)
		}
		c.StartLife, c.StartMana = s[0], s[1]
		t.Classes[name] = c
	}
	return t, sc.Err()
}

// StartPools are the level 1 life and mana of the current table (S except the Sorceress life).
func (t *Tables) StartPools() map[string][2]int {
	m := map[string][2]int{}
	for k, c := range t.Classes {
		m[k] = [2]int{c.StartLife, c.StartMana}
	}
	return m
}

// JSON renders the table in the layout of charstats.json (classes sorted, one line each).
func (t *Tables) JSON(comment string) ([]byte, error) {
	names := make([]string, 0, len(t.Classes))
	for k := range t.Classes {
		names = append(names, k)
	}
	sort.Strings(names)
	var b strings.Builder
	cm, _ := json.Marshal(comment)
	b.WriteString("{\n \"_comment\": " + string(cm) + ",\n \"classes\": {\n")
	for i, k := range names {
		c, _ := json.Marshal(t.Classes[k])
		kk, _ := json.Marshal(k)
		sep := ","
		if i == len(names)-1 {
			sep = ""
		}
		b.WriteString("  " + string(kk) + ": " + string(c) + sep + "\n")
	}
	b.WriteString(" },\n \"baseStats\": {\n")
	for i, k := range names {
		kk, _ := json.Marshal(k)
		v, _ := json.Marshal(t.BaseStats[k])
		sep := ","
		if i == len(names)-1 {
			sep = ""
		}
		b.WriteString("  " + string(kk) + ": " + string(v) + sep + "\n")
	}
	b.WriteString(" }\n}\n")
	return []byte(b.String()), nil
}

// GenerateCharstats regenerates charstats.json from the extracted charstats.txt at path, keeping the embedded start
// pools and comment.
func GenerateCharstats(path string) ([]byte, error) {
	cur, err := LoadTables()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	t, err := FromCharstatsTSV(f, cur.StartPools())
	if err != nil {
		return nil, err
	}
	return t.JSON(embeddedComment())
}

func embeddedComment() string {
	var c struct {
		Comment string `json:"_comment"`
	}
	_ = json.Unmarshal(charstatsJSON, &c)
	return c.Comment
}
