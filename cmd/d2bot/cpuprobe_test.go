package main

import (
	"fmt"
	"reflect"
	"testing"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2/fake"
	"d2lod-bot/internal/telemetry"
)

// probeCat is a small bot.Catalog: a few monster classes (one NPC, one summon AI) and potion items, no game tables needed.
type probeCat struct{}

func (probeCat) Item(class int) (bot.ItemMeta, bool) {
	switch class {
	case 1:
		return bot.ItemMeta{Name: "Healing Potion", Potion: bot.PotionHealing}, true
	case 2:
		return bot.ItemMeta{Name: "Mana Potion", Potion: bot.PotionMana}, true
	case 3:
		return bot.ItemMeta{Name: "Rejuvenation Potion", Potion: bot.PotionRejuv}, true
	}
	return bot.ItemMeta{Name: fmt.Sprintf("item%d", class)}, class < 100
}

func (probeCat) Monster(class int) (bot.MonsterMeta, bool) {
	switch {
	case class == 150:
		return bot.MonsterMeta{Name: "Kashya", NPC: true}, true
	case class == 289:
		return bot.MonsterMeta{Name: "Clay Golem", AI: "NecroPet"}, true
	case class < 40:
		return bot.MonsterMeta{Name: probeNames[class], Killable: true}, true
	}
	return bot.MonsterMeta{}, false
}

func (probeCat) AreaName(id int) string        { return fmt.Sprintf("area %d", id) }
func (probeCat) AreaByName(string) (int, bool) { return 0, false }
func (probeCat) ExpToReach(level int) int64    { return int64(level) * 1000 }

var probeNames = func() (n [40]string) {
	for i := range n {
		n[i] = fmt.Sprintf("mon%d", i)
	}
	return
}()

// busySnap is a fight-sized snapshot: 150 monsters (a third dead, a few friendlies), 40 ground items, 8 belt potions.
func busySnap(class d2.Class) *d2.Snapshot {
	s := &d2.Snapshot{State: d2.StateInGame, Player: &d2.Player{ID: 1, Class: class, Area: 40, Level: 60, Life: 300}, Inventory: &d2.Inventory{}}
	for i := 0; i < 150; i++ {
		c := i % 30
		if i%50 == 0 {
			c = 150
		}
		if i%47 == 0 {
			c = 289
		}
		mode := d2.MonModeStand
		if i%3 == 0 {
			mode = d2.MonModeDeath
		}
		s.Monsters = append(s.Monsters, d2.Unit{ID: uint32(100 + i), Type: d2.TypeMonster, Class: c, Mode: mode, X: 10 + i, Y: 10 + i%7})
	}
	for i := 0; i < 40; i++ {
		s.Ground = append(s.Ground, d2.Unit{ID: uint32(1000 + i), Type: d2.TypeItem, Class: i % 120, X: 5 + i, Y: 5, Item: &d2.Item{Quality: 1 + i%8}})
	}
	for i := 0; i < 8; i++ {
		s.Inventory.Items = append(s.Inventory.Items, d2.Unit{ID: uint32(2000 + i), Type: d2.TypeItem, Class: 1 + i%3, Item: &d2.Item{Where: d2.ContBelt}})
	}
	return s
}

func BenchmarkDisplayFrame(b *testing.B) {
	d := newDisplay(probeCat{})
	s := busySnap(d2.Sorceress)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = d.frame(s)
	}
}

func BenchmarkDisplayOnSnapshot(b *testing.B) {
	d := newDisplay(probeCat{})
	s := busySnap(d2.Sorceress)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.OnSnapshot(s)
	}
}

// frameRef is display.frame as it was before the per-class memo (the reference for TestDisplayFrameUnchanged).
func frameRef(d *display, s *d2.Snapshot) telemetry.Frame {
	p := s.Player
	f := telemetry.Frame{InGame: true, InTown: p.InTown(), Area: p.Area, Level: p.Level, Exp: p.Exp, Gold: p.Gold, Dead: p.Life <= 0 || p.Mode == 0 || p.Mode == 17}
	friends := combat.Friendlies(s, bot.FriendCatalog(d.cat))
	for i := range s.Monsters {
		u := &s.Monsters[i]
		m := telemetry.Monster{ID: u.ID, TxtNo: u.Class, Mode: u.Mode, X: u.X, Y: u.Y}
		if d.cat != nil {
			if mm, ok := d.cat.Monster(u.Class); ok {
				m.Name = mm.Name
				m.Friendly = !mm.Killable
			}
		}
		m.Friendly = m.Friendly || friends[u.ID] != combat.NotFriendly
		f.Monsters = append(f.Monsters, m)
	}
	for _, u := range s.Ground {
		g := telemetry.GroundItem{ID: u.ID, Name: d.itemName(u), X: u.X, Y: u.Y}
		if u.Item != nil {
			g.Quality = qualityName(u.Item.Quality)
		}
		f.Ground = append(f.Ground, g)
	}
	if s.Inventory != nil && d.cat != nil {
		for _, u := range s.Inventory.Container(d2.ContBelt) {
			if m, ok := d.cat.Item(u.Class); ok {
				switch m.Potion {
				case bot.PotionHealing:
					f.Belt.Health++
				case bot.PotionMana:
					f.Belt.Mana++
				case bot.PotionRejuv:
					f.Belt.Rejuv++
				}
			}
		}
	}
	return f
}

// TestDisplayFrameUnchanged: the memoised frame equals the reference for two classes, with and without a catalog,
// a scripted run of three snapshots (the second one adds a summon owned by the hero), repeated so the memo is hit.
func TestDisplayFrameUnchanged(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, cat := range []bot.Catalog{probeCat{}, nil} {
			d := newDisplay(cat)
			snaps := []*d2.Snapshot{busySnap(class), busySnap(class), busySnap(class)}
			snaps[1].Monsters = append(snaps[1].Monsters, d2.Unit{ID: 9999, Type: d2.TypeMonster, Class: 5, Mode: d2.MonModeStand, OwnerID: 1})
			snaps[2].Monsters = nil
			for round := 0; round < 2; round++ {
				for i, s := range snaps {
					got, want := d.frame(s), frameRef(d, s)
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("class %v cat %v round %d snap %d: frame differs\n got %+v\nwant %+v", class, cat != nil, round, i, got, want)
					}
				}
			}
		}
	}
}

// BenchmarkUnitSourceUnits is the minimap unit list (2 Hz, senses.tier on) over the same fight-sized snapshot.
func BenchmarkUnitSourceUnits(b *testing.B) {
	s := busySnap(d2.Sorceress)
	us := unitSource{Read: &fake.Reader{Snap: s}, Cat: unitCat()}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = us.Units()
	}
}

// TestFriendsOncePerSnapshotMatchesPerUnit: the one Friendlies map that unitSource.Units now builds answers every unit
// as combat.FriendlyWhyOf did one by one, including owner chains and minion state, for two classes.
func TestFriendsOncePerSnapshotMatchesPerUnit(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		s := busySnap(class)
		s.Monsters = append(s.Monsters,
			d2.Unit{ID: 7001, Type: d2.TypeMonster, Class: 5, Mode: d2.MonModeStand, OwnerID: s.Player.ID},
			d2.Unit{ID: 7002, Type: d2.TypeMonster, Class: 6, Mode: d2.MonModeStand, OwnerID: 7001, OwnerType: 1},
			d2.Unit{ID: 7003, Type: d2.TypeMonster, Class: 271, Mode: d2.MonModeStand})
		cat := unitCat()
		friends := combat.Friendlies(s, cat)
		for _, m := range s.Monsters {
			w, ok := combat.FriendlyWhyOf(s, m, cat)
			if gw, gok := friends[m.ID]; gw != w || gok != ok {
				t.Fatalf("class %v unit %d: map says %v,%v, FriendlyWhyOf %v,%v", class, m.ID, gw, gok, w, ok)
			}
		}
	}
}
