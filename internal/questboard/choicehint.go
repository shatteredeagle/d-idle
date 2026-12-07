package questboard

import (
	"fmt"

	"d2lod-bot/internal/gearscore"
)

// GearHint is the informational score hint of a candidate (internal/gearscore): the gain of the piece over what the hero
// wears in its slot, "rare average assumed" being the caller's stand-in for the imbued stats. worn is nil for an empty slot
// or for a candidate that is the worn piece. It never sorts a button to "Recommended" and never sets a default: the card
// shows it as text, and the player decides. Sockets are not scored by gearscore, so a socket candidate gets no hint (the
// runeword note is the caller's); personalize changes a name only, so it gets none either.
func GearHint(w *gearscore.Weights, service string, it gearscore.Item, h gearscore.Hero, worn *gearscore.Item) (*Hint, error) {
	if service != ServiceImbue {
		return nil, nil
	}
	if w == nil {
		return nil, fmt.Errorf("questboard: no gear score weights")
	}
	basis := "score gain over what you wear in this slot (a rare average is assumed; the real roll is unknown)"
	if worn == nil {
		r, err := w.Score(it, h, nil)
		if err != nil {
			return nil, err
		}
		return &Hint{GearScoreDelta: r.Score, Basis: "score of the piece in an empty slot (a rare average is assumed; the real roll is unknown)"}, nil
	}
	g, err := w.Gain(it, h, *worn)
	if err != nil {
		return nil, err
	}
	return &Hint{GearScoreDelta: g, Basis: basis}, nil
}
