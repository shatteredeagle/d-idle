package loot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/lootrules"
)

// Card vaultfilterbase: the main-tab door honours the base rows of the filter (two classes: the rig runs a Sorceress and an
// Amazon). An item is kept only when its base row AND its rarity box both say keep; Default counts as keep; gems and
// runes (the currency kinds) never meet a weapon base row.
func TestTabsFilterDoorBaseRows(t *testing.T) {
	for _, cls := range tabClasses {
		for _, tc := range []struct {
			name string
			f    lootrules.VaultFilter
			want int // records of the magic short sword after the pick
		}{
			{"skip beats a ticked rarity", lootrules.VaultFilter{On: true, Bases: map[string]string{"sst": lootrules.BaseSkip}}, 0},
			{"default and ticked keep", lootrules.VaultFilter{On: true}, 1},
			{"keep and ticked keep", lootrules.VaultFilter{On: true, Bases: map[string]string{"sst": lootrules.BaseKeep}}, 1},
			{"keep and an unticked rarity block", lootrules.VaultFilter{On: true, Bases: map[string]string{"sst": lootrules.BaseKeep},
				Grid: map[string][]string{"weapons": {"rare"}}}, 0},
			{"default and an unticked rarity block", lootrules.VaultFilter{On: true, Grid: map[string][]string{"weapons": {"rare"}}}, 0},
			{"another base skipped is no matter", lootrules.VaultFilter{On: true, Bases: map[string]string{"crs": lootrules.BaseSkip}}, 1},
			{"filter off ignores the rows", lootrules.VaultFilter{On: false, Bases: map[string]string{"sst": lootrules.BaseSkip}}, 1},
		} {
			r := newTabRig(t, cls)
			rs := lootrules.Starter()
			lootrules.ApplyFilter(rs, &tc.f)
			r.l.SetEngine(NewEngine(rs))
			r.drop(t, "sst", d2.QualityMagic, 110, 100, "sword")
			r.drop(t, "r01", d2.QualityNormal, 111, 100, "el")
			r.pick(t)
			var sw, runes int
			for _, rec := range r.st.Dump() {
				switch rec.Code {
				case "sst":
					sw++
				case "r01":
					runes++
				}
			}
			if sw != tc.want || runes != 1 {
				t.Errorf("%v %s: swords %d (want %d) runes %d (want 1)", cls, tc.name, sw, tc.want, runes)
			}
			if m := r.st.MissedDrops(); m.Count != 0 || len(r.seen) != 0 {
				t.Errorf("%v %s: a filtered drop is not a miss: %+v seen %v", cls, tc.name, m, r.seen)
			}
		}
	}
}

// The base list is built from the loaded item tables: class items sit in their class family, tiers come from the table
// columns, and nothing outside the weapon and armor slots is listed.
func TestBaseCatalogFromTables(t *testing.T) {
	db := synthDB(t)
	for _, b := range db.Items {
		b.Spawnable = true // the synthetic table has no spawnable column
	}
	c := BaseCatalog(db)
	var got []string
	for _, s := range c.Slots {
		for _, f := range s.Families {
			for _, ty := range f.Types {
				for _, ti := range ty.Tiers {
					for _, b := range ti.Bases {
						got = append(got, strings.Join([]string{s.ID, f.ID, ty.ID, ti.ID, b.Code}, "/"))
					}
				}
			}
		}
	}
	all := strings.Join(got, " ")
	for _, want := range []string{
		"weapons/1h/swor/normal/sst", "weapons/1h/swor/exceptional/crs", "weapons/2h/swor/normal/clm",
		"weapons/class-Amazon/ajav/normal/ams", "body/all/tors/normal/qui", "helms/class-dru/pelt/normal/dr1", // no class row for the code: the code names the family, "helms/all/helm/normal/cap",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	for _, bad := range []string{"rin", "r01", "tbk", "hp1", "gld"} {
		if strings.Contains(all, "/"+bad) {
			t.Errorf("%s must not be listed", bad)
		}
	}
	if len(BaseCatalog(nil).Slots) != 0 {
		t.Error("no tables, no list")
	}
	// a quest row is left out
	q := &data.ItemBase{Kind: data.KindWeapon, Code: "qst", Type: "swor", Spawnable: true, Quest: true}
	db.Items = append(db.Items, q)
	if _, ok := BaseCatalog(db).Codes()["qst"]; ok {
		t.Error("quest row listed")
	}
}
