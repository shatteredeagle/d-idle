package main

// Seam check: room A's side sA (E or S) joins room B's side sB (W or N). The shared edge tile row/column is in both
// DS1s; the generator keeps whichever room comes up first, so the check runs with A's copy and with B's copy. The
// rooms' interiors are summarised by their component labels (computed with the shared edge blocked), so only a
// 15-subtile strip (A's last tile, the seam tile, B's first tile past the seam) is walked per pair.

type sideLab struct {
	lab  []int32
	main map[int32]bool // components holding the room's other targets (or, for a dead end, the ones at the opening)
}

type pairCache struct {
	grids map[*tmpl]*[nVariants]*bgrid
	labs  map[[3]int]*sideLab // (template index, variant, excluded side)
	idx   map[*tmpl]int
}

func newPairCache() *pairCache {
	return &pairCache{grids: map[*tmpl]*[nVariants]*bgrid{}, labs: map[[3]int]*sideLab{}, idx: map[*tmpl]int{}}
}

func (pc *pairCache) grid(t *tmpl, v variant) *bgrid {
	gs := pc.grids[t]
	if gs == nil {
		gs = &[nVariants]*bgrid{}
		pc.grids[t] = gs
	}
	if gs[v] == nil {
		gs[v] = t.C.grid(v)
	}
	return gs[v]
}

// sideLabels labels t's grid with its side s edge tile blocked and marks the components of its other targets.
func (pc *pairCache) sideLabels(t *tmpl, v variant, s int) *sideLab {
	i, ok := pc.idx[t]
	if !ok {
		i = len(pc.idx)
		pc.idx[t] = i
	}
	k := [3]int{i, int(v), s}
	if sl := pc.labs[k]; sl != nil {
		return sl
	}
	g := pc.grid(t, v)
	h := &bgrid{W: g.W, H: g.H, open: append([]bool(nil), g.open...)}
	for y := 0; y < h.H; y++ {
		for x := 0; x < h.W; x++ {
			if s == 1 && x < 5 || s == 2 && x >= h.W-5 || s == 8 && y < 5 || s == 4 && y >= h.H-5 {
				h.open[y*h.W+x] = false
			}
		}
	}
	sl := &sideLab{lab: labels(h), main: map[int32]bool{}}
	for _, tg := range t.targets(s) {
		for k := range labelSet(sl.lab, tg.Cells) {
			sl.main[k] = true
		}
	}
	if len(sl.main) == 0 {
		// A dead end: its network is whatever reaches the cells just inside the opening.
		line := edgeLine(t.C, s)
		for _, r := range t.Runs[s] {
			for _, c := range runCells(line, r) {
				x, y := c%t.C.W, c/t.C.W
				switch s {
				case 1:
					x += 3
				case 2:
					x -= 3
				case 8:
					y += 3
				case 4:
					y -= 3
				}
				if x >= 0 && y >= 0 && x < h.W && y < h.H && sl.lab[y*h.W+x] != 0 {
					sl.main[sl.lab[y*h.W+x]] = true
				}
			}
		}
	}
	pc.labs[k] = sl
	return sl
}

// seamJoins reports whether A's network reaches B's across the seam with the seam tile taken from A (fromA) or B.
func (pc *pairCache) seamJoins(a, b *tmpl, sA, sB int, v variant, fromA bool) bool {
	ga, gb := pc.grid(a, v), pc.grid(b, v)
	la, lb := pc.sideLabels(a, v, sA), pc.sideLabels(b, v, sB)
	horiz := sA == 2
	along := ga.H
	if !horiz {
		along = ga.W
	}
	if horiz && gb.H != along || !horiz && gb.W != along {
		return false
	}
	// strip cell (i across 0..14, j along) -> owner and its cell index
	type ref struct {
		room *bgrid
		lab  *sideLab
		cell int
		side int // 0 A's tile, 1 seam, 2 B's tile
	}
	at := func(i, j int) ref {
		var r ref
		switch {
		case i < 5:
			r.room, r.lab, r.side = ga, la, 0
		case i < 10:
			r.side = 1
			if fromA {
				r.room = ga
			} else {
				r.room = gb
			}
		default:
			r.room, r.lab, r.side = gb, lb, 2
		}
		var x, y int
		if r.side == 0 || r.side == 1 && fromA { // by role, not pointer: a room can pair with itself
			x, y = ga.W-10+i, j
			if !horiz {
				x, y = j, ga.H-10+i
			}
		} else {
			x, y = i-5, j
			if !horiz {
				x, y = j, i-5
			}
		}
		r.cell = y*r.room.W + x
		return r
	}
	n := 15 * along
	open := make([]bool, n)
	refs := make([]ref, n)
	for i := 0; i < 15; i++ {
		for j := 0; j < along; j++ {
			r := at(i, j)
			refs[i*along+j] = r
			open[i*along+j] = r.cell >= 0 && r.cell < len(r.room.open) && r.room.open[r.cell]
		}
	}
	u := newUF(n)
	firstA, firstB := map[int32]int32{}, map[int32]int32{}
	for i := 0; i < 15; i++ {
		for j := 0; j < along; j++ {
			k := i*along + j
			if !open[k] {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}} {
				ni, nj := i+d[0], j+d[1]
				if ni >= 15 || nj < 0 || nj >= along || !open[ni*along+nj] {
					continue
				}
				if d[0] != 0 && d[1] != 0 && (!open[(i+d[0])*along+j] || !open[i*along+nj]) {
					continue
				}
				u.union(int32(k), int32(ni*along+nj))
			}
			r := refs[k]
			if r.side == 1 {
				continue
			}
			lab := r.lab.lab[r.cell]
			if lab == 0 {
				continue
			}
			m := firstA
			if r.side == 2 {
				m = firstB
			}
			if f, ok := m[lab]; ok {
				u.union(int32(k), f)
			} else {
				m[lab] = int32(k)
			}
		}
	}
	roots := map[int32]bool{}
	for lab, k := range firstA {
		if la.main[lab] {
			roots[u.find(k)] = true
		}
	}
	for lab, k := range firstB {
		if lb.main[lab] && roots[u.find(k)] {
			return true
		}
	}
	return false
}

// pairResult is one checked pair.
type pairResult struct {
	A, B    string // template ids def/file
	Axis    string // "EW" or "SN"
	Aligned bool
	Reason  string
	OneOrd  bool // fails under one bring-up order only
}

func checkPair(pc *pairCache, a, b *tmpl, sA, sB int) pairResult {
	axis := "EW"
	if sA == 4 {
		axis = "SN"
	}
	res := pairResult{A: a.id(), B: b.id(), Axis: axis, Aligned: sameRuns(a.Runs[sA], b.Runs[sB])}
	both := func(v variant) (bool, bool) {
		x, y := pc.seamJoins(a, b, sA, sB, v, true), pc.seamJoins(a, b, sA, sB, v, false)
		return x && y, x || y
	}
	if all, _ := both(vWorstShut); all {
		return res
	}
	_, any := both(vWorstShut)
	res.OneOrd = any
	switch all, _ := both(vWorstOpen); {
	case all:
		res.Reason = reasonDoor
	default:
		if all, _ := both(vBestOpen); all {
			res.Reason = reasonCollision
		} else if !res.Aligned {
			res.Reason = reasonMisalign
		} else {
			res.Reason = reasonPocket
		}
	}
	return res
}

func sameRuns(a, b []run) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
