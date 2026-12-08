package main

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/watch"
)

// loadoutMerc is the Fighting page's mercenary line from a snapshot the bot already holds (no new read). The d2d dump's
// MercSheet (U live) gives type, level and alive; without it the unit list gives class and alive when the merc is in view.
// Nothing here says "none hired" unless the dump itself says nobody is employed; a merc out of view stays "not read".
func loadoutMerc(s *d2.Snapshot, db *data.DB) *watch.LoadoutMerc {
	if s == nil {
		return nil
	}
	if ms := s.Merc; ms != nil {
		if !ms.Hired {
			return &watch.LoadoutMerc{None: true}
		}
		m := &watch.LoadoutMerc{Level: ms.Level}
		if db != nil {
			if h := db.HirelingByID(ms.Type); h != nil {
				m.Type = h.Name
			}
		}
		m.Alive = &ms.Alive
		if u := d2.FindMerc(s); u.Present {
			m.Name = u.Name
		}
		return m
	}
	u := d2.FindMerc(s)
	if !u.Present {
		return nil
	}
	return &watch.LoadoutMerc{Name: u.Name, Level: u.Level, Alive: &u.Alive}
}

// loadoutGear is the Fighting page's gear line: the worn weapon and body armor by their base name, and the lowest base tier
// of the two (normal, exceptional or elite, from the item tables' norm/uber/ultra codes). The fixed gear tier of a scenario
// (pre.gear_tier) is a setup tag and is not read from the game. Nothing worn or no tables: nil.
func loadoutGear(s *d2.Snapshot, db *data.DB) *watch.LoadoutGear {
	if s == nil || s.Inventory == nil || db == nil {
		return nil
	}
	g := &watch.LoadoutGear{}
	low := -1
	one := func(body int) string {
		u := s.Inventory.Equipped(body)
		if u == nil || u.Class < 0 || u.Class >= len(db.Items) || db.Items[u.Class] == nil {
			return ""
		}
		b := db.Items[u.Class]
		t := 0
		switch b.Code {
		case b.UberCode:
			t = 1
		case b.UltraCode:
			t = 2
		}
		if low < 0 || t < low {
			low = t
		}
		return b.Display
	}
	g.Weapon, g.Armor = one(d2.BodyRHand), one(d2.BodyTorso)
	if g.Weapon != "" && g.Armor != "" {
		g.Tier = [...]string{"normal", "exceptional", "elite"}[low]
	}
	if g.Weapon == "" && g.Armor == "" {
		return nil
	}
	return g
}
