package town

import "testing"

func TestPotionActFor(t *testing.T) {
	all := func(int) bool { return true }
	for _, c := range []struct {
		name     string
		unlocked int
		reach    func(int) bool
		want     int
	}{
		{"only act 1 open", 1, all, 1},
		{"act 3 open picks 3", 3, all, 3},
		{"act 4 unreachable falls back to 3", 4, func(a int) bool { return a != 4 }, 3},
		{"nil reachable means all", 2, nil, 2},
		{"nothing reachable keeps the current town", 3, func(int) bool { return false }, 0},
		{"unlocked above 5 is clamped", 9, all, 5},
		{"nothing unlocked", 0, all, 0},
	} {
		if got := PotionActFor(c.unlocked, c.reach); got != c.want {
			t.Errorf("%s: act %d, want %d", c.name, got, c.want)
		}
	}
}
