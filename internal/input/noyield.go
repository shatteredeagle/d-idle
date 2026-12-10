package input

import "context"

type noYieldKey struct{}

// WithNoYield marks a walk as bounded: the navigator must not hand a stall over to a combat clear (the Yield hook) and
// ends the walk with a stuck error at the first stuck check instead. A crowd-retreat step uses it (card nestfight): a
// fight started from inside the walk chose the retreat again and nested six deep.
func WithNoYield(ctx context.Context) context.Context {
	return context.WithValue(ctx, noYieldKey{}, true)
}

// NoYield reports whether ctx came from WithNoYield.
func NoYield(ctx context.Context) bool { v, _ := ctx.Value(noYieldKey{}).(bool); return v }
