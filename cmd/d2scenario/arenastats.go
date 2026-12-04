package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
)

// Statistics of the boss arena report (card arenagates, owner rule 2026-12-04): a readiness level needs n >= 8 independent
// seeds per cell and the runner's verdict; the interval says how little 8 seeds say.

// ArenaMinN is the number of independent, non-void seeds a cell needs before its kills may set a level.
const ArenaMinN = 8

// ArenaPassKills is the pass rule of the pre-registered sweep (data/seeds/heldout.json arena_gates): kills of ArenaMinN.
const ArenaPassKills = 7

// binomTail is P(X >= k) for X ~ Binomial(n, p).
func binomTail(n, k int, p float64) float64 {
	if k <= 0 {
		return 1
	}
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	sum := 0.0
	for i := k; i <= n; i++ {
		lg := lgammaInt(n+1) - lgammaInt(i+1) - lgammaInt(n-i+1)
		sum += math.Exp(lg + float64(i)*math.Log(p) + float64(n-i)*math.Log(1-p))
	}
	return math.Min(1, sum)
}

func lgammaInt(n int) float64 { v, _ := math.Lgamma(float64(n)); return v }

// ClopperPearson is the exact two-sided interval of a binomial proportion, k successes of n, at confidence 1-alpha.
// n = 0 gives 0 to 1.
func ClopperPearson(k, n int, alpha float64) (lo, hi float64) {
	if n <= 0 {
		return 0, 1
	}
	// lower: the p where P(X >= k | p) = alpha/2 (0 when k = 0); upper: the p where P(X <= k | p) = alpha/2 (1 when k = n).
	bisect := func(f func(p float64) float64, target float64, increasing bool) float64 {
		a, b := 0.0, 1.0
		for i := 0; i < 80; i++ {
			m := (a + b) / 2
			if (f(m) < target) == increasing {
				a = m
			} else {
				b = m
			}
		}
		return (a + b) / 2
	}
	if k > 0 {
		lo = bisect(func(p float64) float64 { return binomTail(n, k, p) }, alpha/2, true)
	}
	hi = 1
	if k < n {
		hi = bisect(func(p float64) float64 { return 1 - binomTail(n, k+1, p) }, alpha/2, false)
	}
	return lo, hi
}

// ArenaGate is the derived readiness of a level sweep: the lowest tested level L whose cell and every higher tested cell
// reached ArenaPassKills of ArenaMinN, with the interval of the kill rate at L.
type ArenaGate struct {
	Rule   string  `json:"rule"`
	Level  int     `json:"level"`   // 0: no level of the tested range passes
	Kills  int     `json:"kills"`   // at Level
	N      int     `json:"n"`       // at Level
	Lo     float64 `json:"ci95_lo"` // Clopper-Pearson at Level
	Hi     float64 `json:"ci95_hi"` // idem
	Valid  bool    `json:"valid"`   // every cell has ArenaMinN independent non-void seeds
	Reason string  `json:"reason,omitempty"`
}

// DeriveGate applies the pass rule to the cells of a level sweep (cell Value is the level).
func DeriveGate(cells []ArenaCell) ArenaGate {
	g := ArenaGate{Rule: fmt.Sprintf("lowest level with at least %d of %d kills at it and at every higher tested level", ArenaPassKills, ArenaMinN), Valid: true}
	type lv struct {
		level int
		c     ArenaCell
	}
	var ls []lv
	for _, c := range cells {
		n, err := strconv.Atoi(c.Value)
		if err != nil {
			g.Valid, g.Reason = false, "the sweep axis is not the level"
			return g
		}
		ls = append(ls, lv{n, c})
		if c.N < ArenaMinN {
			g.Valid = false
			g.Reason = fmt.Sprintf("level %d has %d of %d seeds", n, c.N, ArenaMinN)
		}
	}
	sort.Slice(ls, func(i, j int) bool { return ls[i].level < ls[j].level })
	for i := len(ls) - 1; i >= 0; i-- {
		if ls[i].c.Kills < ArenaPassKills {
			break
		}
		g.Level, g.Kills, g.N = ls[i].level, ls[i].c.Kills, ls[i].c.N
	}
	if g.Level > 0 {
		g.Lo, g.Hi = ClopperPearson(g.Kills, g.N, 0.05)
	}
	return g
}
