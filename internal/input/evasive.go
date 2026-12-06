package input

import "context"

type evasiveKey struct{}

// WithEvasive marks a walk as an evasive move (a kite, dodge or retreat step; card evademask). The navigator then runs
// no side trip inside it: no town portal escape and no mana refill. The caller decides about those after the step,
// from the fight loop, where the safety decision order is unchanged.
func WithEvasive(ctx context.Context) context.Context {
	return context.WithValue(ctx, evasiveKey{}, true)
}

// Evasive reports whether ctx came from WithEvasive.
func Evasive(ctx context.Context) bool { v, _ := ctx.Value(evasiveKey{}).(bool); return v }
