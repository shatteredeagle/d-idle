package gearscore

// MarginProvider rates a candidate by the survival margin it adds: the margin of the hero with it on minus the margin
// of the hero with the worn piece, in the units of the survival model (positive: safer). The derived scorers take one
// so this package never imports internal/power (hero lane must not import bot lane, coordinator decision 2026-12-23,
// option a); internal/leveler injects the implementation. worn is nil for an empty slot. An error names what the
// provider could not read; callers must not turn it into 0.
type MarginProvider interface {
	ItemMargin(h Hero, it Item, worn *Item) (float64, error)
}
