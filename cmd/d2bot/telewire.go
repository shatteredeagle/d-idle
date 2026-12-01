package main

import (
	"fmt"
	"math"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/nav"
)

// wireTeleport gives the navigator Teleport as a capability of the character: the key is whatever the Fighter has
// verified for the skill named Teleport (empty for a class or build that has not learned it, so nothing hops), and a
// level the game refuses Teleport on (towns, rule 0) or allows only along a clear line (rule 2) is never cast on. Without tables every level is allowed.
func wireTeleport(nv *nav.Navigator, cb *combat.Fighter, db *data.DB) {
	nv.TeleportKeyFn = cb.TeleportKey
	if db == nil {
		return
	}
	// The hop cost follows the skill data at the learned level (24 at level 1, one less per level, V read SKTELE).
	nv.TeleportCost = func(p *d2.Player) int { return teleCost(db, p) }
	nv.TeleportOK = func(level int) bool {
		a := db.AreaByID(level)
		// Clear-line levels (Duriel's Lair, rule 2) are left to walking: a hop picks its cell without checking the line to it.
		return a == nil || data.CanTeleportIn(a) && a.TeleportRule() == data.TeleportAllowed
	}
}

// teleCost is the mana of one Teleport cast at the player's effective skill level, rounded up; 0 when unknown.
func teleCost(db *data.DB, p *d2.Player) int {
	sk := db.SkillByName("Teleport")
	if sk == nil {
		return 0
	}
	for _, s := range p.Skills {
		if s.ID == sk.ID && s.Effective() > 0 {
			return int(math.Ceil(sk.ManaCost(s.Effective())))
		}
	}
	return 0
}

// wireTeleportByID makes the hop a cast by skill id ("cmd skill 54 x y") on a d2d backend. The hotkey map names
// the skill's F key, but the d2d input only knows keys listed in its Skills map (rig.BindSkills fills it with "sk<id>",
// the leveler's rebind); without an entry the cast fell back to the key plus a right click on a pixel, which neither
// selected nor cast Teleport: 33 "nav teleport did not move" lines, mana unchanged (TASK-1459/teleportnav, V run
// log). The key and the id come from the Fighter and the tables, nothing is named in code. It runs once at wiring time,
// before any goroutine reads the map.
func wireTeleportByID(nv *nav.Navigator, skills map[string]int, db *data.DB) {
	if db == nil || skills == nil {
		return
	}
	if sk := db.SkillByName("Teleport"); sk != nil {
		teleportByID(nv, skills, sk)
	}
}

func teleportByID(nv *nav.Navigator, skills map[string]int, sk *data.Skill) {
	key := fmt.Sprintf("sk%d", sk.ID)
	skills[key] = sk.ID
	known := nv.TeleportKeyFn
	nv.TeleportKeyFn = func() string {
		if known == nil || known() == "" {
			return ""
		}
		return key
	}
}
