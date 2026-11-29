package loot

import (
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/merc"
)

// BaseCatalog is the base item list of the vault filter (docs/lootrules.md "Scope vault"), built from the item tables the
// bot already loaded: names and codes of the spawnable weapon and armor rows, never a list kept in Go. The slot, family
// and type grouping is lootrules.BuildCatalog; the tier is the row's normal, exceptional or elite column. A class
// restricted type is named by its class (the class table's name, else the class code the item type table carries).
func BaseCatalog(db *data.DB) lootrules.Catalog {
	if db == nil {
		return lootrules.Catalog{}
	}
	classes := map[string]string{}
	for _, c := range db.Classes {
		classes[c.Code] = c.Name
	}
	var in []lootrules.BaseIn
	for _, b := range db.Items {
		if b == nil || (b.Kind != data.KindWeapon && b.Kind != data.KindArmor) || !b.Spawnable || b.Quest || b.Code == "" {
			continue
		}
		chain := merc.TypeChain(db, b.Type)
		bi := lootrules.BaseIn{Code: b.Code, Name: b.Display, Type: b.Type, Chain: chain, Tier: baseTier(b), TwoHanded: b.TwoHanded}
		if bi.Name == "" {
			bi.Name = b.Name
		}
		if t := db.ItemType(b.Type); t != nil {
			bi.TypeName = t.Name
		}
		for _, c := range chain {
			if t := db.ItemType(c); t != nil && t.Class != "" {
				bi.Class = classes[t.Class]
				if bi.Class == "" {
					bi.Class = t.Class
				}
				break
			}
		}
		in = append(in, bi)
	}
	return lootrules.BuildCatalog(in)
}
