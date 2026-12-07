package main

import "fmt"

// genResult is the generator cross-check of one maze level: on K seeds, the level drlg-dump builds (all rooms up,
// tile collision only, so doors count as open) is walked between all its warps (stairs and exits taken from the
// rooms' templates). It tests the composition the template and pair checks assume.
type genResult struct {
	Level   int    `json:"level"`
	Act     int    `json:"act"`
	Seeds   int    `json:"seeds"`
	Joined  int    `json:"seeds_all_warps_joined"`
	Warps   int    `json:"warps_seen"`
	Example string `json:"first_failing_seed,omitempty"`
}

func genCheck(l *lib, lv levelRow, dls []*dumpLevel) genResult {
	res := genResult{Level: lv.ID, Act: lv.Act}
	for _, dl := range dls {
		var x1, y1 int
		for _, r := range dl.Rooms {
			if r.Coll == nil {
				continue
			}
			x1, y1 = max(x1, r.X*5+r.CollW), max(y1, r.Y*5+r.CollH)
		}
		if x1 == 0 {
			continue
		}
		g := &bgrid{W: x1, H: y1, open: make([]bool, x1*y1)}
		warps := map[[2]int]bool{}
		for _, r := range dl.Rooms {
			if r.Coll == nil {
				continue
			}
			for y := 0; y < r.CollH; y++ {
				for x := 0; x < r.CollW; x++ {
					g.open[(r.Y*5+y)*g.W+r.X*5+x] = r.Coll[y*r.CollW+x]&blockWalk == 0
				}
			}
			if !r.HasDef {
				continue
			}
			c, _, err := l.template(r.Def, r.File)
			if err != nil {
				continue
			}
			for _, w := range c.Warps {
				wx, wy := r.AtX+w.X, r.AtY+w.Y
				if wx >= r.X && wx < r.X+r.W && wy >= r.Y && wy < r.Y+r.H {
					warps[[2]int{wx, wy}] = true
				}
			}
		}
		var ts []target
		for w := range warps {
			var cells []int
			for y := w[1]*5 - 5; y < w[1]*5+10; y++ {
				for x := w[0]*5 - 5; x < w[0]*5+10; x++ {
					if x >= 0 && y >= 0 && x < g.W && y < g.H {
						cells = append(cells, y*g.W+x)
					}
				}
			}
			ts = append(ts, target{Name: fmt.Sprint(w), Key: fmt.Sprint(w), Cells: cells})
		}
		res.Seeds++
		res.Warps += len(ts)
		if ok, _, _ := connectedAll(g, ts); ok {
			res.Joined++
		} else if res.Example == "" {
			res.Example = fmt.Sprintf("seed %d", dl.Seed)
		}
	}
	return res
}
