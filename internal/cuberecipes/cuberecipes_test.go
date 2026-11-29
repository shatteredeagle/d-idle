package cuberecipes

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/data"
)

type fakeCat struct{ typ, parent map[string]string }

func (f fakeCat) TypeOf(c string) (string, bool) { t, ok := f.typ[c]; return t, ok }
func (f fakeCat) IsA(t, a string) bool {
	for ; t != ""; t = f.parent[t] {
		if t == a {
			return true
		}
	}
	return false
}

var cat = fakeCat{
	typ:    map[string]string{"gcv": "gem1", "gfv": "gem1", "gsv": "gem1", "r01": "rune", "r02": "rune", "hp1": "hpot", "rvs": "rpot"},
	parent: map[string]string{"gem1": "gem", "swor": "weap"},
}

func rows() []*data.CubeRecipe {
	return []*data.CubeRecipe{
		{Description: "3 chipped amethysts -> flawed amethyst", Enabled: true, Inputs: []string{"gcv,qty=3"}, Output: "gfv"},
		{Description: "3 rune 01 -> rune 02", Enabled: true, Inputs: []string{"r01,qty=3"}, Output: "r02"},
		{Description: "r09 + weapon -> repair", Enabled: true, Inputs: []string{"r09", "weap,noe"}, Output: "useitem,rep,qty=255"},
		{Description: "magic ring + jewel -> crafted ring", Enabled: true, Inputs: []string{"ring,mag", "jew"}, Output: "usetype,crf"},
		{Description: "r07 + normal torso -> socketed torso", Enabled: true, Inputs: []string{"r07", "tors,nor,nos"}, Output: "useitem,sock=3"},
		{Description: "Pandemonium key", Enabled: true, Inputs: []string{"pk1"}, Output: "Pandemonium Portal"},
		{Description: "off row -> nothing", Enabled: false, Inputs: []string{"gcv"}, Output: "gfv"},
		{Description: "3 health + 3 mana -> rejuvenation", Enabled: true, Inputs: []string{"hp1,qty=3", "mp1,qty=3", "any"}, Output: "rvs"},
	}
}

func cfg(t *testing.T) *Config {
	t.Helper()
	c, err := Parse(vaultdata.RecipeBook)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func book(t *testing.T) *Book {
	t.Helper()
	b, err := Build(rows(), cat, cfg(t))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestShippedConfig(t *testing.T) {
	c := cfg(t)
	if c.HideName {
		t.Error("hide_name must ship false")
	}
	if c.Unlock.ID == "" || c.Unlock.After < 1 {
		t.Errorf("unlock %+v", c.Unlock)
	}
	if _, err := Parse([]byte(`{"unlock":{"id":"x","seen":"y","after":1},"rules":[{"group":"Nope"}]}`)); err == nil {
		t.Error("an unknown group must be refused")
	}
}

func TestGroupsAndIDs(t *testing.T) {
	b := book(t)
	if len(b.Recipes) != 7 {
		t.Fatalf("%d recipes, the disabled row must be left out", len(b.Recipes))
	}
	want := map[string]string{
		"Flawed amethyst": "Gems", "Rune 02": "Runes", "Repair": "Upgrades", "Crafted ring": "Crafting",
		"Socketed torso": "Runeword-related", "Pandemonium key": Other, "Rejuvenation": Other,
	}
	ids := map[string]bool{}
	for _, r := range b.Recipes {
		if want[r.Name] != r.Group {
			t.Errorf("%s in %s, want %s", r.Name, r.Group, want[r.Name])
		}
		if ids[r.ID] {
			t.Errorf("duplicate id %s", r.ID)
		}
		ids[r.ID] = true
	}
	// A reordered table keeps every id.
	rev := rows()
	slices.Reverse(rev)
	b2, _ := Build(rev, cat, cfg(t))
	for _, r := range b.Recipes {
		if _, ok := b2.ByID(r.ID); !ok {
			t.Errorf("id %s moved with the table order", r.ID)
		}
	}
	if r := b.Recipes[0]; r.Name != "Flawed amethyst" || r.Ingredients != "3 chipped amethysts" {
		t.Errorf("split: %+v", r)
	}
}

func TestStoreAtomicPerHero(t *testing.T) {
	dir := t.TempDir()
	s := &Store{Path: func(h string) string {
		if h == "" {
			return ""
		}
		return filepath.Join(dir, h, "recipes.json")
	}}
	if fresh, err := s.Discovered("Sorc", "a"); err != nil || !fresh {
		t.Fatal(fresh, err)
	}
	if fresh, _ := s.Discovered("Sorc", "a"); fresh {
		t.Error("a repeat is not new")
	}
	s.Discovered("Sorc", "b")
	s.Discovered("Barb", "c")
	// A new Store over the same files reads them back: the sets are separate per hero.
	s2 := &Store{Path: s.Path}
	a, _ := s2.Set("Sorc")
	c, _ := s2.Set("Barb")
	if len(a) != 2 || !a["a"] || !a["b"] || len(c) != 1 || !c["c"] {
		t.Errorf("sorc %v barb %v", a, c)
	}
	if _, err := s.Discovered("", "x"); !errors.Is(err, ErrNoPath) {
		t.Errorf("no hero: %v", err)
	}
	// A damaged file is never overwritten.
	os.WriteFile(filepath.Join(dir, "Sorc", "recipes.json"), []byte("{nope"), 0o644)
	s3 := &Store{Path: s.Path}
	if _, err := s3.Discovered("Sorc", "z"); err == nil {
		t.Error("a damaged file must refuse")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "Sorc", "recipes.json")); string(b) != "{nope" {
		t.Error("the damaged file was overwritten")
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "Sorc", ".recipes-*")); len(m) != 0 {
		t.Errorf("temp files left: %v", m)
	}
}

func item(id, code string, chain ...string) Item { return Item{ID: id, Code: code, Chain: chain, Quality: 2} }

func service(t *testing.T, hero string, open bool, pool []Item, st *Store, seen *[]string) *Service {
	b := book(t)
	return &Service{
		Book: func() *Book { return b }, Store: st, Hero: func() string { return hero }, On: func() bool { return true },
		Pool: func() []Item { return pool }, Unlocked: func() bool { return open },
		Seen: func(w string) { *seen = append(*seen, w) },
	}
}

func recipe(v View, name string) RecipeView {
	for _, g := range v.Groups {
		for _, r := range g.Recipes {
			if r.Name == name {
				return r
			}
		}
	}
	return RecipeView{}
}

func TestHiddenIngredientsAndTwoHeroes(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Path: func(h string) string { return filepath.Join(dir, h+".json") }}
	var seen []string
	amy := service(t, "Amy", false, nil, st, &seen)
	bob := service(t, "Bob", false, nil, st, &seen)
	b := book(t)
	var id string
	for _, r := range b.Recipes {
		if r.Name == "Flawed amethyst" {
			id = r.ID
		}
	}
	if err := amy.Discovered("Amy", id); err != nil {
		t.Fatal(err)
	}
	va, _ := amy.View()
	vb, _ := bob.View()
	ra, rb := recipe(va, "Flawed amethyst"), recipe(vb, "Flawed amethyst")
	if !ra.Discovered || ra.Ingredients != "3 chipped amethysts" {
		t.Errorf("amy %+v", ra)
	}
	if rb.Discovered || rb.Ingredients != "" || rb.Name != "Flawed amethyst" {
		t.Errorf("bob must see the name and no ingredients: %+v", rb)
	}
	if va.Count != 1 || vb.Count != 0 || va.Total != 7 {
		t.Errorf("counts %d %d %d", va.Count, vb.Count, va.Total)
	}
	// hide_name hides the name too.
	hb := book(t)
	hb.Cfg.HideName = true
	amy.Book = func() *Book { return hb }
	vh, _ := bob2(amy, "Bob")
	if r := vh.Groups[0].Recipes[0]; r.Name != "???" || r.Ingredients != "" {
		t.Errorf("hidden name: %+v", r)
	}
}

func bob2(s *Service, hero string) (View, error) {
	s.Hero = func() string { return hero }
	return s.View()
}

func TestCanMakeNowGatedAndNoLeak(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Path: func(h string) string { return filepath.Join(dir, h+".json") }}
	pool := []Item{item("1", "gcv", "gem1", "gem"), item("2", "gcv", "gem1", "gem"), item("3", "gcv", "gem1", "gem"), item("4", "r01", "rune"), item("5", "r01", "rune")}
	var seen []string
	locked := service(t, "Amy", false, pool, st, &seen)
	v, err := locked.View()
	if err != nil {
		t.Fatal(err)
	}
	if v.Unlock.Open || v.Unlock.Caption != "earned unlock" {
		t.Errorf("unlock %+v", v.Unlock)
	}
	for _, g := range v.Groups {
		for _, r := range g.Recipes {
			if r.CanMake || r.Uses != nil || r.Note != "" {
				t.Errorf("a locked filter computed %+v", r)
			}
		}
	}
	open := service(t, "Amy", true, pool, st, &seen)
	v, _ = open.View()
	r := recipe(v, "Flawed amethyst")
	if !r.CanMake || r.Note != HoldNote || r.Ingredients != "" || r.Uses != nil {
		t.Errorf("hidden and makeable must say only the hold line: %+v", r)
	}
	if recipe(v, "Rune 02").CanMake {
		t.Error("two runes cannot make rune 02")
	}
	for _, name := range []string{"Repair", "Crafted ring", "Rejuvenation"} {
		if recipe(v, name).CanMake {
			t.Errorf("%s: unsupported or missing parts must not be claimed", name)
		}
	}
	// Discovered: ingredients and the items it would use show.
	for _, rc := range open.Book().Recipes {
		if rc.Name == "Flawed amethyst" {
			open.Discovered("Amy", rc.ID)
		}
	}
	v, _ = open.View()
	r = recipe(v, "Flawed amethyst")
	if !r.CanMake || !slices.Equal(r.Uses, []string{"1", "2", "3"}) || r.Note != "" {
		t.Errorf("discovered %+v", r)
	}
}


func TestAssignSpecificBeforeAny(t *testing.T) {
	r := Recipe{Inputs: []string{"any", "gcv"}}
	ids, ok, sup := r.Assign([]Item{item("a", "gcv"), item("b", "r01")})
	if !ok || !sup || !slices.Equal(ids, []string{"a", "b"}) {
		t.Errorf("%v %v %v", ids, ok, sup)
	}
	if _, ok, sup := (Recipe{Inputs: []string{"swor,bas"}}).Assign(nil); ok || sup {
		t.Error("a tier word is not judged")
	}
	mag := Item{ID: "m", Code: "rin", Quality: 4}
	if _, ok, _ := (Recipe{Inputs: []string{"rin,mag"}}).Assign([]Item{item("n", "rin"), mag}); !ok {
		t.Error("magic ring")
	}
	if _, ok, _ := (Recipe{Inputs: []string{"rin,mag"}}).Assign([]Item{item("n", "rin")}); ok {
		t.Error("a normal ring is not magic")
	}
}

func TestDiscoverFromCombineAndUnlockSeen(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Path: func(h string) string { return filepath.Join(dir, h+".json") }}
	var seen []string
	s := service(t, "Amy", false, nil, st, &seen)
	s.Book = func() *Book { b := book(t); b.Cfg.Unlock.After = 2; return b }
	in := []Item{item("1", "gcv", "gem1"), item("2", "gcv", "gem1"), item("3", "gcv", "gem1")}
	s.OnCombine(in, []string{"gfv"})
	v, _ := s.View()
	if !recipe(v, "Flawed amethyst").Discovered || len(seen) != 0 {
		t.Fatalf("one recipe: %+v seen %v", recipe(v, "Flawed amethyst"), seen)
	}
	s.OnCombine([]Item{item("4", "gcv", "gem1")}, []string{"gfv"}) // one gem is not the recipe
	s.OnCombine([]Item{item("a", "r01", "rune"), item("b", "r01", "rune"), item("c", "r01", "rune")}, []string{"r02"})
	if !slices.Equal(seen, []string{"cube_recipes_5"}) {
		t.Errorf("seen %v", seen)
	}
	var none []string
	off := service(t, "Amy", false, nil, st, &none)
	off.On = func() bool { return false }
	if _, err := off.View(); !errors.Is(err, ErrOff) {
		t.Errorf("tabs off: %v", err)
	}
	off.On = func() bool { return true }
	off.Hero = func() string { return "" }
	if _, err := off.View(); !errors.Is(err, ErrNoHero) {
		t.Errorf("no hero: %v", err)
	}
}
