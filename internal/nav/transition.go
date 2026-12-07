package nav

import "context"

// ExitTo leaves the current level for the neighbouring level levelNo.
func (n *Navigator) ExitTo(ctx context.Context, levelNo int) error {
	return n.exitToLegacy(ctx, levelNo)
}
