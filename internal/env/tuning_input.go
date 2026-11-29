package env

// InputTuning holds the input-layer knobs (docs/design/fable-review-2026-11-19/07-input-layer.md; the planner in
// internal/input is always on). Owner: the inputlayer card.
type InputTuning struct {
	// HotkeyMap: 1 writes the hotkey map generated from the planner's slots into the hero's hotkey table once a game
	// starts, then reads it back (internal/hotkeymap). 0 (default): the hotkeys stay as they are.
	HotkeyMap int
}

func DefaultInputTuning() InputTuning { return InputTuning{HotkeyMap: 0} }

func inputKnobs() []Knob {
	return []Knob{
		{Key: "input.hotkeyMap", Label: "Generated hotkey map", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1: when a game starts the bot derives the hero's skill hotkey map from the planner's slots (main attack, second element, movement, buffs in upkeep order, aura, summons, town portal), writes it into the game's own hotkey table through the skill popup (F1 to F8) and reads the table back from the game state, logging any slot that does not match (docs/design/fable-review-2026-11-19/07-input-layer.md 4.3, I7). Never writes a save file. 0 (default): the hotkeys are left alone. U: not verified live."},
	}
}
