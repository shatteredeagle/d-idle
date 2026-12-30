package scenario

import (
	"fmt"
	"strings"
	"time"

	"d2lod-bot/internal/unlock"
)

// SensesSeed is pre.senses: the senses tiers 1 to Tier are open and the Codex holds the named monsters, so tier 3 (bars
// and names, per kind in the Codex) shows a unit the hero fights. It is written as Codex firsts into the profile's
// unlocks file, the same events the bot sends, so the ladder opens its own entries. Tiers 5 to 7 (bought or level
// triggered) are not seeded here. U: not run against a live bot.
type SensesSeed struct {
	Tier  int      `json:"tier"`            // 1 to 4
	Codex []string `json:"codex,omitempty"` // monster names as the Codex firsts table spells them (internal/decide/firsts_act1.json)
}

// Validate checks the tier and, for tier 3 and above, that a monster is named (tier 3 shows only kinds the Codex holds).
func (s SensesSeed) Validate() error {
	if s.Tier < 1 || s.Tier > 4 {
		return fmt.Errorf("tier %d (want 1 to 4)", s.Tier)
	}
	if s.Tier >= 3 && len(s.Codex) == 0 {
		return fmt.Errorf("tier %d needs codex monsters (a kind not in the Codex shows a plain dot)", s.Tier)
	}
	for _, m := range s.Codex {
		if strings.TrimSpace(m) == "" {
			return fmt.Errorf("codex has an empty monster name")
		}
	}
	return nil
}

// Events are the Codex firsts that open the tiers: an area (tier 1), the monsters (tiers 2 and 3) and a champion (tier 4).
func (s SensesSeed) Events() []unlock.Event {
	var ev []unlock.Event
	if s.Tier >= 1 {
		ev = append(ev, unlock.Event{Type: unlock.EvCodexFirst, Sub: "area", Name: "Rogue Encampment"})
	}
	if s.Tier >= 2 {
		for _, m := range s.Codex {
			ev = append(ev, unlock.Event{Type: unlock.EvCodexFirst, Sub: "monster", Name: m})
		}
	}
	if s.Tier >= 4 {
		ev = append(ev, unlock.Event{Type: unlock.EvCodexFirst, Sub: "champion", Name: "champion"})
	}
	return ev
}

// Seed writes the events into dir's unlocks file of the profile and checks that every tier up to Tier is open and every
// Codex monster is met afterwards (an error names what the ladder did not open). A nil ladder is the shipped one.
func (s SensesSeed) Seed(dir, profile string, l *unlock.Ladder, now func() time.Time) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if l == nil {
		var err error
		if l, err = unlock.Shipped(); err != nil {
			return err
		}
	}
	e, err := unlock.Open(dir, profile, l, now)
	if err != nil {
		return err
	}
	for _, ev := range s.Events() {
		if _, err := e.Observe(ev); err != nil {
			return err
		}
	}
	for t := 1; t <= s.Tier; t++ {
		if !e.SenseTier(t) {
			return fmt.Errorf("senses tier %d did not open", t)
		}
	}
	if s.Tier >= 3 {
		for _, m := range s.Codex {
			if !e.Met("monster", m) {
				return fmt.Errorf("codex monster %q not met after seeding", m)
			}
		}
	}
	return nil
}
