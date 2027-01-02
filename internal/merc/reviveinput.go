package merc

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
)

// Card dtlog-merc: the `revive skipped` and `revived` lines carry the inputs of the ShouldRevive call as one `input`
// attribute and the knob set as `tune`, so the verdict can be replayed from the log. Logging only: nothing here is read
// by a decision.

// reviveState is the part of MercState ShouldRevive reads.
type reviveState struct {
	Known, Owned, Alive bool
	Level               int
}

// reviveInput is one ShouldRevive call's arguments; Ctx.Knobs is not encoded (it is the run's `tune`).
type reviveInput struct {
	State reviveState
	Ctx   Ctx
	Quote int
}

// ReviveAttrs is the ` input=<json> tune=<hash>` tail of the revive lines. input omits zero values; quote is the price
// argument ShouldRevive was given (0 = the level formula).
func ReviveAttrs(s MercState, c Ctx, quote int) string {
	in := reviveInput{reviveState{s.Known, s.Owned, s.Alive, s.Level}, c, quote}
	in.Ctx.Knobs = Knobs{}
	b, err := json.Marshal(in)
	if err != nil {
		return " input=!" + err.Error()
	}
	var v any
	if json.Unmarshal(b, &v) == nil {
		b, _ = json.Marshal(stripZero(v))
	}
	return fmt.Sprintf(" input=%s tune=%s", b, KnobsHash(c.Knobs))
}

// DecodeReviveInput parses an `input` attribute back into ShouldRevive's arguments; k is the run's knob set.
func DecodeReviveInput(s string, k Knobs) (MercState, Ctx, int, error) {
	var in reviveInput
	if err := json.Unmarshal([]byte(s), &in); err != nil {
		return MercState{}, Ctx{}, 0, err
	}
	in.Ctx.Knobs = k
	st := MercState{Known: in.State.Known, Owned: in.State.Owned, Alive: in.State.Alive, Level: in.State.Level}
	return st, in.Ctx, in.Quote, nil
}

// KnobsHash is a short stable hash of the knob set, to tell which one a line was made under.
func KnobsHash(k Knobs) string {
	b, _ := json.Marshal(k)
	h := fnv.New64a()
	h.Write(b)
	return fmt.Sprintf("%012x", h.Sum64()&0xffffffffffff)
}

// stripZero drops zero values from decoded JSON (a missing key decodes back to zero), which keeps the line short.
func stripZero(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	for k, e := range m {
		e = stripZero(e)
		switch x := e.(type) {
		case bool:
			if !x {
				delete(m, k)
				continue
			}
		case float64:
			if x == 0 {
				delete(m, k)
				continue
			}
		case string:
			if x == "" {
				delete(m, k)
				continue
			}
		case map[string]any:
			if len(x) == 0 {
				delete(m, k)
				continue
			}
		}
		m[k] = e
	}
	return m
}
