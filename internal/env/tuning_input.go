package env

// InputTuning holds the input-layer knobs (docs/design/fable-review-2026-11-19/07-input-layer.md; the planner in
// internal/input is always on). Owner: the inputlayer card.
type InputTuning struct {
}

func DefaultInputTuning() InputTuning { return InputTuning{} }

func inputKnobs() []Knob {
	return nil
}
