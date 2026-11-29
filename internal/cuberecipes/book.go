package cuberecipes

import (
	"fmt"
	"hash/fnv"
	"strings"
	"unicode"

	"d2lod-bot/internal/data"
)

// Catalog answers the two questions the grouping asks of the game's item tables.
type Catalog interface {
	TypeOf(code string) (typ string, ok bool) // the item type of a base code
	IsA(typ, ancestor string) bool
}

// FromDB is the Catalog of the loaded game tables.
func FromDB(db *data.DB) Catalog { return dbCatalog{db} }

type dbCatalog struct{ db *data.DB }

func (c dbCatalog) TypeOf(code string) (string, bool) {
	if c.db == nil {
		return "", false
	}
	if b := c.db.ItemByCode(code); b != nil {
		return b.Type, true
	}
	return "", false
}

func (c dbCatalog) IsA(typ, anc string) bool { return c.db != nil && c.db.IsA(typ, anc) }

// Recipe is one enabled row of the loaded cubemain table.
type Recipe struct {
	ID          string // stable: a hash of the row's own text, so a reordered table keeps every id
	Group       string
	Name        string // the output side of the description ("standard amethyst")
	Ingredients string // the input side ("3 flawed amethysts")
	Inputs      []string
	Output      string
	OutCode     string // the first token of the output column (a base code for a deterministic row)
}

// Book is the grouped list.
type Book struct {
	Cfg     *Config
	Recipes []Recipe
	byID    map[string]int
}

// Build lists the enabled rows of the loaded cubemain, grouped by the config's rules. rows that are disabled (the
// game's own switch) are left out.
func Build(rows []*data.CubeRecipe, cat Catalog, cfg *Config) (*Book, error) {
	if cfg == nil {
		return nil, fmt.Errorf("cuberecipes: no recipe book config")
	}
	b := &Book{Cfg: cfg, byID: map[string]int{}}
	for _, r := range rows {
		if r == nil || !r.Enabled {
			continue
		}
		name, ing := split(r.Description)
		rc := Recipe{Name: name, Ingredients: ing, Inputs: cleanInputs(r.Inputs), Output: r.Output, OutCode: token0(r.Output)}
		rc.ID = recipeID(r)
		for n := 2; ; n++ { // two rows with the same text and columns still get distinct ids
			if _, dup := b.byID[rc.ID]; !dup {
				break
			}
			rc.ID = fmt.Sprintf("%s-%d", recipeID(r), n)
		}
		rc.Group = groupOf(r, cat, cfg)
		b.byID[rc.ID] = len(b.Recipes)
		b.Recipes = append(b.Recipes, rc)
	}
	return b, nil
}

// ByID finds a recipe.
func (b *Book) ByID(id string) (Recipe, bool) {
	i, ok := b.byID[id]
	if !ok {
		return Recipe{}, false
	}
	return b.Recipes[i], true
}

// split cuts "3 chipped amethysts -> flawed amethyst" into the output and the ingredient text. A row without an arrow
// is its own name and has no ingredient text.
func split(desc string) (name, ingredients string) {
	desc = strings.TrimSpace(desc)
	if l, r, ok := strings.Cut(desc, "->"); ok {
		return upperFirst(strings.TrimSpace(r)), strings.TrimSpace(l)
	}
	return upperFirst(desc), ""
}

func upperFirst(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

func cleanInputs(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, strings.ToLower(strings.Trim(strings.TrimSpace(s), `"`)))
	}
	return out
}

func token0(s string) string {
	s = strings.ToLower(strings.Trim(strings.TrimSpace(s), `"`))
	c, _, _ := strings.Cut(s, ",")
	return c
}

func recipeID(r *data.CubeRecipe) string {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(r.Description) + "|" + strings.Join(r.Inputs, ";") + "|" + r.Output))
	return fmt.Sprintf("r%08x", h.Sum32())
}

func groupOf(r *data.CubeRecipe, cat Catalog, cfg *Config) string {
	desc, out := strings.ToLower(r.Description), strings.ToLower(r.Output)
	for _, ru := range cfg.Rules {
		if ru.OutType != "" && cat != nil {
			if typ, ok := cat.TypeOf(token0(r.Output)); ok && cat.IsA(typ, ru.OutType) {
				return ru.Group
			}
		}
		for _, s := range ru.DescHas {
			if strings.Contains(desc, s) {
				return ru.Group
			}
		}
		for _, s := range ru.OutHas {
			if strings.Contains(out, s) {
				return ru.Group
			}
		}
	}
	return Other
}
