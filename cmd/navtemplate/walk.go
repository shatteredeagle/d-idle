package main

// Walk rule: a subtile is open when its BlockWalk bit is clear (internal/d2map Grid.Walkable); open cells join
// 8-connected without cutting a corner (both orthogonal neighbours of a diagonal step open), the rule of
// cmd/navledger walk and cmd/navinfer reach.

type bgrid struct {
	W, H int
	open []bool
}

func (g *bgrid) at(x, y int) bool {
	return x >= 0 && y >= 0 && x < g.W && y < g.H && g.open[y*g.W+x]
}

// variant names the collision a walk uses: worst over tile variants or best, door tiles open or shut.
type variant int

const (
	vWorstShut variant = iota // every variant's block, door tiles blocked: the pass case
	vWorstOpen                // every variant's block, doors open
	vBestOpen                 // only blocks all variants share, doors open
	nVariants
)

func (c *coll) grid(v variant) *bgrid {
	g := &bgrid{W: c.W, H: c.H, open: make([]bool, c.W*c.H)}
	src := c.Worst
	if v == vBestOpen {
		src = c.Best
	}
	for i, b := range src {
		g.open[i] = !b
	}
	if v == vWorstShut {
		for _, d := range c.Doors {
			for y := d.Y * 5; y < d.Y*5+5; y++ {
				for x := d.X * 5; x < d.X*5+5; x++ {
					if x < g.W && y < g.H {
						g.open[y*g.W+x] = false
					}
				}
			}
		}
	}
	return g
}

// labels gives each open cell its component id (1..n), 0 for blocked cells.
func labels(g *bgrid) []int32 {
	lab := make([]int32, g.W*g.H)
	var next int32
	var q []int
	for i := range lab {
		if lab[i] != 0 || !g.open[i] {
			continue
		}
		next++
		lab[i] = next
		q = append(q[:0], i)
		for len(q) > 0 {
			c := q[len(q)-1]
			q = q[:len(q)-1]
			cx, cy := c%g.W, c/g.W
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := cx+dx, cy+dy
					if dx == 0 && dy == 0 || !g.at(nx, ny) || lab[ny*g.W+nx] != 0 {
						continue
					}
					if dx != 0 && dy != 0 && (!g.at(cx+dx, cy) || !g.at(cx, cy+dy)) {
						continue
					}
					lab[ny*g.W+nx] = next
					q = append(q, ny*g.W+nx)
				}
			}
		}
	}
	return lab
}

// target is a place a hero enters or leaves a template through: an opening run on an edge line or a warp tile.
type target struct {
	Name  string
	Key   string // what must be reached: the side ("W", "E", "S", "N") for an opening run, the name for a warp
	Cells []int  // cell indices on the template grid
}

func labelSet(lab []int32, cells []int) map[int32]bool {
	s := map[int32]bool{}
	for _, c := range cells {
		if c >= 0 && c < len(lab) && lab[c] != 0 {
			s[lab[c]] = true
		}
	}
	return s
}

func meets(a, b map[int32]bool) bool {
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}

// unionFind for the seam strips.
type unionFind []int32

func newUF(n int) unionFind {
	u := make(unionFind, n)
	for i := range u {
		u[i] = int32(i)
	}
	return u
}

func (u unionFind) find(i int32) int32 {
	for u[i] != i {
		u[i] = u[u[i]]
		i = u[i]
	}
	return i
}

func (u unionFind) union(a, b int32) { u[u.find(a)] = u.find(b) }
