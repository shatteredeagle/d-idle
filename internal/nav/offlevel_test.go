package nav

import (
	"testing"

	"d2lod-bot/internal/input"
)

// OffLevel (card smithfix): a point beyond a whole grid belongs to the neighbouring level; inside the grid, or on a
// partial grid, nothing is off the level (two starts: the Paladin and the Sorceress walks of cellar5Starts).
func TestOffLevelNeedsAWholeGridAndAPointBeyondIt(t *testing.T) {
	cases := []struct {
		name string
		p    input.Point
		want bool
	}{
		{"inside", input.Point{X: 100, Y: 70}, false},
		{"edge cell", input.Point{X: 20, Y: 20}, false},
		{"south of the level (the neighbour across the exit)", input.Point{X: 100, Y: 145}, true},
		{"west of the level", input.Point{X: 5, Y: 70}, true},
	}
	for _, c := range cellar5Starts {
		whole, partial := wholeNav(t, c.start), partialNav(t, c.start)
		for _, tc := range cases {
			if got := whole.OffLevel(tc.p); got != tc.want {
				t.Errorf("%s/%s: whole grid OffLevel = %v, want %v", c.class, tc.name, got, tc.want)
			}
			if partial.OffLevel(tc.p) {
				t.Errorf("%s/%s: a partial grid reports a point off the level", c.class, tc.name)
			}
		}
	}
}
