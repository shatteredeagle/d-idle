package scenario

import "fmt"

// BodyDeath is pre.body: the hero is killed in pre.area at the cell pre.warp with the gear it wears (the fork's `debug die`,
// V docs/d2d-probes.md section 3: the corpse holds only the worn items, the belt and the pack stay with the hero, the purse
// drops as a gold pile), respawns in town, and the bot's death log is written from the body `debug corpses` reports. The
// purse is set after the respawn (gold does not survive the death). CHEATED setup, declared before the run starts.
type BodyDeath struct {
	Value int `json:"value,omitempty"` // estimated gold value of the worn gear, at least 1000 (the bot ignores cheaper bodies); default 1000
}

// BodyPlan is the builder's form of pre.body for one run.
type BodyPlan struct {
	Area  int    `json:"area"`
	X     int    `json:"x"` // the declared death cell (tile cells)
	Y     int    `json:"y"`
	Value int    `json:"value"`
	After []Verb `json:"after,omitempty"` // setup writes that must come after the respawn (the purse)
}

// Seed is the death-log record for a body found at subtile (x, y) in Area.
func (b BodyPlan) Seed(x, y, level int) CorpseSeed {
	return CorpseSeed{Area: b.Area, AreaName: fmt.Sprintf("area %d", b.Area), X: x, Y: y, Value: b.Value, Level: level}
}

func (p Pre) validateBody() error {
	switch {
	case p.Start != StartField || p.Area == 0:
		return fmt.Errorf("needs start field and pre.area (the death area)")
	case p.Warp == nil:
		return fmt.Errorf("needs pre.warp (the death cell)")
	case len(p.Worn) == 0 && p.GearTier == "":
		return fmt.Errorf("needs pre.worn or pre.gear_tier (the body must hold gear)")
	case p.Corpse != nil || len(p.Spawn) > 0 || p.LifePct != 0 || p.ClearGold:
		return fmt.Errorf("excludes pre.corpse, pre.spawn, pre.life_pct and pre.clear_gold (the death is the setup)")
	case p.Body.Value != 0 && p.Body.Value < 1000:
		return fmt.Errorf("value %d is below the bot's corpse threshold 1000", p.Body.Value)
	}
	return nil
}
