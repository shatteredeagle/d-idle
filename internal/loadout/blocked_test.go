package loadout

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/delivery"
)

// Card blockedtier, two classes: an own list naming a blocked skill is refused with the plain "not supported yet"
// (no reason, no game hint); the Sorceress's Lightning and the Paladin's Charge.
func TestValidateRefusesBlocked(t *testing.T) {
	c := caps(t)
	for _, tc := range []struct{ class, skill, ok string }{{"sorceress", "Lightning", "Ice Bolt"}, {"paladin", "Charge", "Zeal"}} {
		if !c.Blocked(tc.skill) || c.Blocked(tc.ok) {
			t.Fatalf("%s: seeds", tc.class)
		}
		err := Validate(own(tc.class, tc.ok, tc.skill, "Attack"), tc.class, c, lib(tc.class))
		var e *Error
		if !errors.As(err, &e) || len(e.Problems) != 1 {
			t.Fatalf("%s: %v", tc.class, err)
		}
		if p := e.Problems[0]; p.Code != CodeSkillBlocked || p.Slot != 1 || p.Text != tc.skill+": not supported yet" {
			t.Errorf("%s: %+v", tc.class, p)
		}
		if u, why := c.Use(tc.skill); u.Role != "" || u.Lane == LaneMove || why != WhyBlocked {
			t.Errorf("%s: Use %+v %q", tc.skill, u, why)
		}
	}
}

// A followed list (example, preset, Auto) drops a blocked skill silently, as the profile's avoid list does; an own
// list that slipped one through (an older file) leaves it out with the plain note.
func TestCompileSkipsBlocked(t *testing.T) {
	c := caps(t)
	all := func(string) bool { return true }
	for _, tc := range []struct{ class, skill, ok string }{{"sorceress", "Chain Lightning", "Ice Bolt"}, {"paladin", "Charge", "Zeal"}} {
		ex := &Preset{ID: tc.class, Class: tc.class, Stages: []Stage{{Slots: []delivery.Slot{
			{Skill: tc.skill, Role: delivery.RoleAttack}, {Skill: tc.ok, Role: delivery.RoleAttack}, {Skill: "Attack", Role: delivery.RoleAttack}}}}}
		l := &Library{Class: tc.class, Example: ex, Presets: map[string]*Preset{}, Auto: func() (*Preset, error) { return ex, nil }}
		for _, follow := range []string{FollowExample, FollowAuto} {
			got, err := Compile(&File{Schema: Schema, Class: tc.class, Follow: follow}, tc.class, c, l, 30, all)
			if err != nil || got.Rotation.Names(delivery.RoleAttack)[0] != tc.ok || len(got.Notes) != 0 {
				t.Errorf("%s %s: %+v %v", tc.class, follow, got, err)
			}
		}
		if ex.Stages[0].Slots[0].Skill != tc.skill {
			t.Error("compiling must not edit the preset")
		}
		got, err := Compile(own(tc.class, tc.skill, tc.ok, "Attack"), tc.class, c, l, 30, all)
		if err != nil || slices.Contains(got.Rotation.Names(delivery.RoleAttack), tc.skill) {
			t.Fatalf("%s own: %+v %v", tc.class, got, err)
		}
		if len(got.Notes) != 1 || got.Notes[0].Code != NoteUnsupported || got.Notes[0].Text != "not supported yet" || strings.Contains(got.Notes[0].Text, "blocked") {
			t.Errorf("%s own notes: %+v", tc.class, got.Notes)
		}
	}
}
