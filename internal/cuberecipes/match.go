package cuberecipes

import (
	"slices"
	"strconv"
	"strings"
)

// Item is what the matcher needs to know of a vault record.
type Item struct {
	ID      string
	Code    string
	Name    string
	Chain   []string // the base's type chain, most specific first (vault.Item.Chain)
	Quality int      // the game's quality number: 1 low, 2 normal, 3 superior, 4 magic, 5 set, 6 rare, 7 unique, 8 crafted (U: read from the game's item quality enum, not re-checked against a live record)
	Sockets int
	Eth     bool
}

// spec is one input column of a recipe.
type spec struct {
	base string // an item code, a type code or "any"
	qty  int
	pred []func(Item) bool
}

// qualityWord maps the cube language's quality qualifiers to the quality number.
var qualityWord = map[string]int{"low": 1, "nor": 2, "hiq": 3, "mag": 4, "set": 5, "rar": 6, "uni": 7, "crf": 8}

// parseSpec reads "gcv,qty=3" or "rin,mag". ok is false when a qualifier is not one the matcher can judge from a vault
// record (tier words such as bas, exc, eli, the upgrade flag, mod and affix pins): such a recipe is never claimed as
// makeable, it only shows in the book.
func parseSpec(s string) (sp spec, ok bool) {
	parts := strings.Split(s, ",")
	sp = spec{base: parts[0], qty: 1}
	if sp.base == "" {
		return sp, false
	}
	for _, q := range parts[1:] {
		switch {
		case strings.HasPrefix(q, "qty="):
			n, err := strconv.Atoi(q[4:])
			if err != nil || n < 1 {
				return sp, false
			}
			sp.qty = n
		case qualityWord[q] != 0:
			want := qualityWord[q]
			sp.pred = append(sp.pred, func(it Item) bool { return it.Quality == want })
		case q == "sock":
			sp.pred = append(sp.pred, func(it Item) bool { return it.Sockets > 0 })
		case q == "nos":
			sp.pred = append(sp.pred, func(it Item) bool { return it.Sockets == 0 })
		case q == "eth":
			sp.pred = append(sp.pred, func(it Item) bool { return it.Eth })
		case q == "noe":
			sp.pred = append(sp.pred, func(it Item) bool { return !it.Eth })
		default:
			return sp, false
		}
	}
	return sp, true
}

func (sp spec) accepts(it Item) bool {
	if sp.base != "any" && it.Code != sp.base && !slices.Contains(it.Chain, sp.base) {
		return false
	}
	for _, p := range sp.pred {
		if !p(it) {
			return false
		}
	}
	return true
}

// Assign picks distinct items of the pool for every input column of the recipe, the specific columns first so an "any"
// column never takes what a named one needs, and returns their ids in the pool's order. ok is false when the pool
// cannot fill the recipe or the recipe uses a qualifier the matcher cannot judge (then supported is false too).
func (r Recipe) Assign(pool []Item) (ids []string, ok, supported bool) {
	specs := make([]spec, 0, len(r.Inputs))
	for _, s := range r.Inputs {
		sp, good := parseSpec(s)
		if !good {
			return nil, false, false
		}
		specs = append(specs, sp)
	}
	if len(specs) == 0 {
		return nil, false, false
	}
	order := make([]int, len(specs))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return b2i(specs[a].base == "any") - b2i(specs[b].base == "any")
	})
	used := make([]bool, len(pool))
	for _, si := range order {
		sp := specs[si]
		for n := 0; n < sp.qty; n++ {
			found := false
			for i, it := range pool {
				if !used[i] && sp.accepts(it) {
					used[i], found = true, true
					break
				}
			}
			if !found {
				return nil, false, true
			}
		}
	}
	for i, u := range used {
		if u {
			ids = append(ids, pool[i].ID)
		}
	}
	return ids, true, true
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Takes reports whether the recipe uses exactly these items and nothing else.
func (r Recipe) Takes(items []Item) bool {
	ids, ok, _ := r.Assign(items)
	return ok && len(ids) == len(items)
}
