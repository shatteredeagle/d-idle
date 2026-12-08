package main

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

func gearDB() *data.DB {
	return &data.DB{
		Hirelings: []*data.Hireling{{ID: 7, Name: "Rogue Scout"}},
		Items: []*data.ItemBase{
			{Code: "hax", Display: "Hand Axe", UberCode: "9ha", UltraCode: "7ha"},
			{Code: "qui", Display: "Quilted Armor", UberCode: "xui", UltraCode: "uui"},
			{Code: "9ha", Display: "Hand Axe+", UberCode: "9ha", UltraCode: "7ha"},
		},
	}
}

func worn(class, body int) d2.Unit {
	return d2.Unit{Class: class, Item: &d2.Item{Where: d2.ContEquipment, Body: body}}
}

func TestLoadoutMercAndGear(t *testing.T) {
	db := gearDB()
	if loadoutMerc(nil, db) != nil || loadoutGear(nil, db) != nil || loadoutGear(&d2.Snapshot{}, db) != nil {
		t.Fatal("an empty snapshot must read as not read")
	}
	if m := loadoutMerc(&d2.Snapshot{}, db); m != nil {
		t.Fatalf("no merc in view and no sheet is not read, got %+v", m)
	}
	if m := loadoutMerc(&d2.Snapshot{Merc: &d2.MercSheet{}}, db); m == nil || !m.None {
		t.Fatalf("a sheet with nobody hired says none: %+v", m)
	}
	m := loadoutMerc(&d2.Snapshot{Merc: &d2.MercSheet{Hired: true, Alive: true, Level: 9, Type: 7}}, db)
	if m == nil || m.Type != "Rogue Scout" || m.Level != 9 || m.Alive == nil || !*m.Alive {
		t.Fatalf("merc from the sheet: %+v", m)
	}
	if m := loadoutMerc(&d2.Snapshot{Merc: &d2.MercSheet{Hired: true, Type: 99}}, db); m == nil || m.Type != "" {
		t.Fatalf("an unknown hireling type stays unnamed: %+v", m)
	}
	inv := &d2.Inventory{Items: []d2.Unit{worn(0, d2.BodyRHand), worn(1, d2.BodyTorso)}}
	g := loadoutGear(&d2.Snapshot{Inventory: inv}, db)
	if g == nil || g.Weapon != "Hand Axe" || g.Armor != "Quilted Armor" || g.Tier != "normal" {
		t.Fatalf("gear: %+v", g)
	}
	inv = &d2.Inventory{Items: []d2.Unit{worn(2, d2.BodyRHand)}}
	if g := loadoutGear(&d2.Snapshot{Inventory: inv}, db); g == nil || g.Weapon != "Hand Axe+" || g.Armor != "" || g.Tier != "" {
		t.Fatalf("one worn piece gives no tier: %+v", g)
	}
	if loadoutGear(&d2.Snapshot{Inventory: inv}, nil) != nil {
		t.Fatal("no tables: not read")
	}
}

func TestLoadoutViewCarriesMercAndGear(t *testing.T) {
	w, snap := testLoadoutWire(t, d2.Sorceress, 10, "Fire Bolt")
	w.db = gearDB()
	snap.Merc = &d2.MercSheet{Hired: true, Alive: false, Level: 5, Type: 7}
	snap.Inventory = &d2.Inventory{Items: []d2.Unit{worn(0, d2.BodyRHand)}}
	v, err := w.View()
	if err != nil {
		t.Fatal(err)
	}
	if v.Merc == nil || v.Merc.Type != "Rogue Scout" || v.Gear == nil || v.Gear.Weapon != "Hand Axe" {
		t.Fatalf("view merc/gear: %+v %+v", v.Merc, v.Gear)
	}
}
