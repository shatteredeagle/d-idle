package town

import "testing"

// Runs without game tables (the rig tests of barracksexit_test.go skip in CI): the Barracks hops on to Jail Level 1, whose waypoint
// takes it home, because the way back to the Outer Cloister is a far-side door.
func TestHopToNeighbourBarracksGoesToJailLevel1(t *testing.T) {
	if got, ok := hopToNeighbour[28]; !ok || got != 29 {
		t.Fatalf("hopToNeighbour[28] = %d, %v; want 29", got, ok)
	}
}
