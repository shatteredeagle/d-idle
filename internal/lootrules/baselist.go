package lootrules

import "sort"

// The base item list of the vault filter (card vaultfilterbase): slot -> family -> bottom-level type -> tier -> base items.
// The data is built from the item tables the bot already loaded (internal/loot BaseCatalog); nothing here names a base.
// Slots are the filterRows that hold bases with a tier (weapons and the six armor slots); class items sit in their own
// family under the slot they belong to ("Sorceress items" under weapons holds the orbs).

// BaseIn is one base item as the builder takes it: names and codes come from the tables, the chain is the item type and
// its ancestors (merc.TypeChain), the tier is "normal", "exceptional", "elite" or "".
type BaseIn struct {
	Code      string
	Name      string
	Type      string // the bottom-level type code
	TypeName  string
	Chain     []string
	Tier      string
	TwoHanded bool
	Class     string // class name when the type is class restricted, else ""
}

// CatBase is a leaf of the list.
type CatBase struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// CatTier groups the bases of one type by Normal, Exceptional or Elite.
type CatTier struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Bases []CatBase `json:"bases"`
}

// CatType is a bottom-level item type.
type CatType struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Tiers []CatTier `json:"tiers"`
}

// CatFamily is a weapon family (1-hand, 2-hand), a class's items, or the one unnamed family of a plain armor slot
// (Label "": the page draws no header for it).
type CatFamily struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Types []CatType `json:"types"`
}

// CatSlot is a body slot: the filter grid's row id and label.
type CatSlot struct {
	ID       string      `json:"id"`
	Label    string      `json:"label"`
	Families []CatFamily `json:"families"`
}

// Catalog is the whole base item list.
type Catalog struct {
	Slots []CatSlot `json:"slots"`
}

var tierOrder = []struct{ id, label string }{{"normal", "Normal"}, {"exceptional", "Exceptional"}, {"elite", "Elite"}, {"other", "Other"}}

// BuildCatalog groups bases into the list. The order of bases inside a tier is the order of in (the table order), the
// order of types is their first appearance, families run 1-hand, 2-hand, then the class families by class name. A base
// whose chain meets no slot row is left out (rings, charms, gems, potions: they have no base list).
func BuildCatalog(in []BaseIn) Catalog {
	type famKey struct{ slot, fam string }
	slotOf := func(chain []string) (FilterRow, bool) {
		for _, r := range filterRows {
			for _, t := range r.Types {
				if has(chain, t) && r.ID != "rings" && r.ID != "amulets" && r.ID != "charms" && r.ID != "jewels" && r.ID != "runes" {
					return r, true
				}
			}
		}
		return FilterRow{}, false
	}
	type fam struct {
		id, label string
		types     []*CatType
	}
	fams := map[famKey]*fam{}
	for _, b := range in {
		row, ok := slotOf(b.Chain)
		if !ok || b.Code == "" {
			continue
		}
		fid, flabel := "all", ""
		switch {
		case b.Class != "":
			fid, flabel = "class-"+b.Class, b.Class+" items"
		case row.ID == "weapons" && b.TwoHanded:
			fid, flabel = "2h", "2-hand weapons"
		case row.ID == "weapons":
			fid, flabel = "1h", "1-hand weapons"
		}
		k := famKey{row.ID, fid}
		f := fams[k]
		if f == nil {
			f = &fam{id: fid, label: flabel}
			fams[k] = f
		}
		var ty *CatType
		for _, t := range f.types {
			if t.ID == b.Type {
				ty = t
			}
		}
		if ty == nil {
			ty = &CatType{ID: b.Type, Label: b.TypeName}
			f.types = append(f.types, ty)
		}
		ty.Tiers = addBase(ty.Tiers, b)
	}
	var out Catalog
	for _, r := range filterRows {
		var fids []string
		for k := range fams {
			if k.slot == r.ID {
				fids = append(fids, k.fam)
			}
		}
		if len(fids) == 0 {
			continue
		}
		sort.Slice(fids, func(i, j int) bool { return famRank(fids[i]) < famRank(fids[j]) })
		s := CatSlot{ID: r.ID, Label: r.Label}
		for _, fid := range fids {
			f := fams[famKey{r.ID, fid}]
			cf := CatFamily{ID: f.id, Label: f.label}
			for _, t := range f.types {
				sort.SliceStable(t.Tiers, func(a, b int) bool { return tierRank(t.Tiers[a].ID) < tierRank(t.Tiers[b].ID) })
				cf.Types = append(cf.Types, *t)
			}
			s.Families = append(s.Families, cf)
		}
		out.Slots = append(out.Slots, s)
	}
	return out
}

func addBase(ts []CatTier, b BaseIn) []CatTier {
	id := b.Tier
	if id == "" {
		id = "other"
	}
	for i := range ts {
		if ts[i].ID == id {
			ts[i].Bases = append(ts[i].Bases, CatBase{Code: b.Code, Name: b.Name})
			return ts
		}
	}
	label := id
	for _, t := range tierOrder {
		if t.id == id {
			label = t.label
		}
	}
	return append(ts, CatTier{ID: id, Label: label, Bases: []CatBase{{Code: b.Code, Name: b.Name}}})
}

func tierRank(id string) int {
	for i, t := range tierOrder {
		if t.id == id {
			return i
		}
	}
	return len(tierOrder)
}

// famRank orders families: 1-hand, 2-hand, the unnamed one, then the class families (the id sorts them by class name).
func famRank(id string) string {
	switch id {
	case "1h":
		return "0"
	case "2h":
		return "1"
	case "all":
		return "2"
	}
	return "3" + id
}

// Codes is the set of every base code of the list.
func (c Catalog) Codes() map[string]bool {
	m := map[string]bool{}
	for _, s := range c.Slots {
		for _, f := range s.Families {
			for _, t := range f.Types {
				for _, ti := range t.Tiers {
					for _, b := range ti.Bases {
						m[b.Code] = true
					}
				}
			}
		}
	}
	return m
}

// CheckBases refuses a base code the list does not have (one error per code, sorted). A nil catalog checks nothing: a bot
// without its item tables cannot say which codes exist, and Check already fixed the shape.
func (f *VaultFilter) CheckBases(c *Catalog) Errors {
	if c == nil {
		return nil
	}
	known := c.Codes()
	var es Errors
	for _, code := range sortedMapKeys(f.Bases) {
		if baseCodeOK(code) && !known[code] { // a malformed code is Check's finding
			es = append(es, Error{Path: "filter.bases." + code, Msg: "unknown base item"})
		}
	}
	return es
}
