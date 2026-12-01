package main

import (
	"fmt"
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/nav"
)

func TestWireTeleportKeyFollowsFighterBind(t *testing.T) {
	e := &env.Env{}
	nv := nav.New(e)
	cb := combat.New(e, nv)
	cb.SetCatalog(combat.MapCatalog{Skills: map[int]*data.Skill{54: {ID: 54, Key: "Teleport", Name: "Teleport"}}})
	wireTeleport(nv, cb, nil)
	if nv.HasTeleport() {
		t.Fatal("capability before Teleport is bound")
	}
	if nv.TeleportOK != nil {
		t.Fatal("no tables: every level stays allowed")
	}
	cb.SetHotkeys(map[int]string{54: "f2"})
	if !nv.HasTeleport() {
		t.Fatal("capability missing after the bind")
	}
	if !(moverAdapter{nv}).CanTeleport() {
		t.Fatal("task.World.CanTeleport not fed from the navigator")
	}
	cb.SetHotkeys(nil)
	if (moverAdapter{nv}).CanTeleport() {
		t.Fatal("capability stays after the skill is gone")
	}
}

func TestWireTeleportUnknownAreaAllowed(t *testing.T) {
	e := &env.Env{}
	nv := nav.New(e)
	wireTeleport(nv, combat.New(e, nv), &data.DB{})
	if nv.TeleportOK == nil || !nv.TeleportOK(9999) {
		t.Fatal("an area the tables do not know must not block hops")
	}
}

// The hop casts by id on d2d: the key the navigator uses is in the input's Skills map and maps to the table's Teleport
// id, while the capability still follows the Fighter (no skill, no key). Second build: a table without the skill.
func TestWireTeleportByID(t *testing.T) {
	tele := &data.Skill{ID: 54, Key: "Teleport", Name: "Teleport"}
	for _, tc := range []struct {
		name  string
		sk    *data.Skill
		known bool
		key   string
		skill int
	}{
		{"learned", tele, true, "sk54", 54},
		{"not learned", tele, false, "", 54},
		{"table without Teleport", nil, true, "f2", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := &env.Env{}
			nv := nav.New(e)
			cb := combat.New(e, nv)
			cb.SetCatalog(combat.MapCatalog{Skills: map[int]*data.Skill{54: {ID: 54, Key: "Teleport", Name: "Teleport"}}})
			if tc.known {
				cb.SetHotkeys(map[int]string{54: "f2"})
			}
			wireTeleport(nv, cb, nil)
			skills := map[string]int{}
			wireTeleportByID(nv, skills, &data.DB{}) // no table: nothing changes
			if tc.sk != nil {
				teleportByID(nv, skills, tc.sk)
			}
			if got := nv.TeleportKeyFn(); got != tc.key {
				t.Fatalf("key %q, want %q", got, tc.key)
			}
			if tc.skill != 0 && skills[fmt.Sprintf("sk%d", tc.skill)] != tc.skill {
				t.Fatalf("Skills %v lacks sk%d", skills, tc.skill)
			}
			if tc.skill == 0 && len(skills) != 0 {
				t.Fatalf("Skills %v, want none", skills)
			}
		})
	}
}
