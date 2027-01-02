package town

import (
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/town/belt"
)

// Logging only (card gearlog): what the hero wears and carries, so a G1 readout can judge damage. No decision reads any of
// this. Item fields: quality and the display name with its affixes come from the reader's name field when it has one (the
// d2d dump does), durability and sockets from the item's stat list, damage and defence from the base row.

// QualityName is the log word of an item quality (d2.Quality*), "q<n>" for an unknown one.
func QualityName(q int) string {
	switch q {
	case d2.QualityLow:
		return "low"
	case d2.QualityNormal:
		return "normal"
	case d2.QualitySuperior:
		return "superior"
	case d2.QualityMagic:
		return "magic"
	case d2.QualitySet:
		return "set"
	case d2.QualityRare:
		return "rare"
	case d2.QualityUnique:
		return "unique"
	case d2.QualityCrafted:
		return "crafted"
	}
	return fmt.Sprintf("q%d", q)
}

// GearItem is one item as the log line shows it. A zero MaxDur means the item has no durability (or it was not read).
type GearItem struct {
	Name        string // base name
	Full        string // display name with affixes, "" when the reader does not give it
	Quality     int
	ILvl        int
	Ident, Eth  bool
	Dur, MaxDur int
	Sockets     int    // -1 unknown
	Dmg, Def    string // "min-max" from the base row, "" when not a weapon or armor
	StatDefence int    // defence from the item's stat list, 0 when not read
}

// String is the compact form used in the log: `Scepter q=magic "Sturdy Scepter of Fury" il=12 dur=20/24 sock=2 dmg=6-15`.
func (g GearItem) String() string {
	var b strings.Builder
	b.WriteString(g.Name)
	b.WriteString(" q=" + QualityName(g.Quality))
	if g.Full != "" && g.Full != g.Name {
		fmt.Fprintf(&b, " %q", g.Full)
	}
	if g.ILvl > 0 {
		fmt.Fprintf(&b, " il=%d", g.ILvl)
	}
	if !g.Ident {
		b.WriteString(" unid")
	}
	if g.Eth {
		b.WriteString(" eth")
	}
	if g.MaxDur > 0 {
		fmt.Fprintf(&b, " dur=%d/%d", g.Dur, g.MaxDur)
	}
	if g.Sockets >= 0 {
		fmt.Fprintf(&b, " sock=%d", g.Sockets)
	}
	if g.Dmg != "" {
		b.WriteString(" dmg=" + g.Dmg)
	}
	if g.Def != "" {
		b.WriteString(" ac=" + g.Def)
	}
	if g.StatDefence > 0 {
		fmt.Fprintf(&b, " def=%d", g.StatDefence)
	}
	return b.String()
}

// SkillLevel is one skill of the game's own skill list: base points and the item bonus (stat 107), by name.
type SkillLevel struct {
	Name        string
	Base, Bonus int
}

// BossStartIn is everything the boss-start line prints.
type BossStartIn struct {
	Worn      map[string]GearItem // by slot name (bodySlotNames)
	Skills    []SkillLevel        // the skills with points or a bonus, read from the game's skill list
	PackHP    int
	PackMP    int
	Antidotes int // belt and pack
	Rejuv     int // belt and pack
	TP        int // scrolls plus tome charges
	Tome      bool
	TomeQty   int
}

// bodySlotNames maps d2 body locations to the slot words the older log lines use (leveler, worn at zone entry).
var bodySlotNames = map[int]string{1: "head", 2: "neck", 3: "torso", 4: "rArm", 5: "lArm", 6: "rRing", 7: "lRing", 8: "belt", 9: "boots", 10: "gloves"}

// BossStartKV is the key/value list of the one boss-start line: every worn item, the true skill levels and the supplies.
// The skill field is `Name:base` or `Name:base+bonus`, so Double Swing and Sword Mastery read as the game has them.
func BossStartKV(in BossStartIn) []any {
	var kv []any
	slots := make([]string, 0, len(in.Worn))
	for s := range in.Worn {
		slots = append(slots, s)
	}
	sort.Strings(slots)
	for _, s := range slots {
		kv = append(kv, s, in.Worn[s].String())
	}
	var sk []string
	for _, s := range in.Skills {
		w := fmt.Sprintf("%s:%d", s.Name, s.Base)
		if s.Bonus != 0 {
			w += fmt.Sprintf("%+d", s.Bonus)
		}
		sk = append(sk, w)
	}
	kv = append(kv, "skills", strings.Join(sk, ","))
	kv = append(kv, "packHP", in.PackHP, "packMP", in.PackMP, "antidotes", in.Antidotes, "rejuv", in.Rejuv,
		"tp", in.TP, "tome", in.Tome, "tomeQty", in.TomeQty)
	return kv
}

// gearItem reads one unit into its log form.
func (t *Town) gearItem(u d2.Unit) GearItem {
	g := GearItem{Name: t.nameOf(u), Sockets: -1}
	if u.Item != nil {
		g.Quality, g.ILvl, g.Ident, g.Eth = u.Item.Quality, u.Item.ILvl, u.Item.Identified(), u.Item.Ethereal()
	}
	if n, ok := t.e.Read.(affixNamer); ok && t.e.Read != nil {
		g.Full = n.ItemName(u.ID)
	}
	if b := t.base(u); b != nil {
		switch {
		case b.Kind == data.KindWeapon && b.TwoHanded:
			g.Dmg = fmt.Sprintf("%d-%d", b.TwoMinDam, b.TwoMaxDam)
		case b.Kind == data.KindWeapon:
			g.Dmg = fmt.Sprintf("%d-%d", b.MinDam, b.MaxDam)
		case b.MaxAC > 0:
			g.Def = fmt.Sprintf("%d-%d", b.MinAC, b.MaxAC)
		}
	}
	if st, err := t.unitStats(u.Addr); err == nil {
		if st.Get(statMaxDurability) > 0 {
			g.Dur, g.MaxDur = int(st.Get(statDurability)), int(st.Get(statMaxDurability))
		}
		if st.Has(statSockets) {
			g.Sockets = int(st.Get(statSockets))
		}
		g.StatDefence = int(st.Get(d2.StatArmorClass))
	}
	return g
}

// WornItemKV is the extra fields of the `equip: found gear worn` line: the item's quality, affixes and durability.
func (t *Town) WornItemKV(u d2.Unit) []any {
	return []any{"detail", t.gearItem(u).String()}
}

// BossStartFields reads the boss-start line from a snapshot (nil when there is no player or inventory). The skills are the
// game's own skill list (d2.Player.Skills), not an allocation count of the bot.
func (t *Town) BossStartFields(s *d2.Snapshot) []any {
	if s == nil || s.Player == nil || s.Inventory == nil {
		return nil
	}
	in := BossStartIn{Worn: map[string]GearItem{}}
	for body, name := range bodySlotNames {
		if u := s.Inventory.Equipped(body); u != nil {
			in.Worn[name] = t.gearItem(*u)
		}
	}
	for _, sk := range s.Player.Skills {
		if sk.Level == 0 && sk.Bonus == 0 {
			continue
		}
		name := fmt.Sprintf("skill%d", sk.ID)
		if d := t.e.Data.SkillByID(sk.ID); d != nil && d.Name != "" {
			name = d.Name
		}
		in.Skills = append(in.Skills, SkillLevel{Name: name, Base: sk.Level, Bonus: sk.Bonus})
	}
	for _, c := range []d2.Container{d2.ContBelt, d2.ContInventory} {
		for _, u := range s.Inventory.Container(c) {
			b := t.base(u)
			if b == nil {
				continue
			}
			switch {
			case b.Code == antidoteCode:
				in.Antidotes++
			case belt.PotionKind(b) == belt.RV:
				in.Rejuv++
			case c == d2.ContInventory && belt.PotionKind(b) == belt.HP:
				in.PackHP++
			case c == d2.ContInventory && belt.PotionKind(b) == belt.MP:
				in.PackMP++
			}
		}
	}
	in.TP, in.Tome = t.scrollCount(s, "tsc", "tbk")
	if in.Tome {
		in.TomeQty = t.tomeQty(s)
	}
	return BossStartKV(in)
}
