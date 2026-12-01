package leveler

import (
	"fmt"
	"strings"
)

// ResolveActive is the one place that turns "source table + hero's activeTable" into the table to plan against. Every
// table pick (Leveler.buildFor, the allocator wire, the Points page) goes through it, so none of them reads a table
// name without asking whether a free respec moved the hero (docs/design/respec-2026-11-30.md section 3.2).
//
// active "" returns src unchanged (a build without respec, or a respec not taken, is untouched). Otherwise src must
// carry a step whose `to` is active, else it is an error that names both (never a silent fall back to src: that would
// spend toward the wrong table). load fetches the target table by name; class is the hero's class.
func ResolveActive(src *Build, active, class string, load func(name string) (*Build, error)) (*Build, error) {
	if active == "" {
		return src, nil
	}
	if src == nil {
		return nil, fmt.Errorf("leveler: active table %q without a source table: %w", active, ErrRespecBad)
	}
	for _, st := range src.RespecSteps {
		if st.To != active {
			continue
		}
		to, err := load(active)
		if err != nil {
			return nil, err
		}
		return st.After(to, strings.ToLower(class))
	}
	return nil, fmt.Errorf("leveler: build %q has no respec step to %q: %w", src.Name, active, ErrRespecBad)
}
