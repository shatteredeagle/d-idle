package main

import (
	"fmt"
	"net/http"

	"d2lod-bot/internal/data"
	"d2lod-bot/internal/skilltree"
	"d2lod-bot/internal/watch"
)

// fakeSkills serves the Skills page (/watch/skills) a hero of the viewer's class with three small trees, so the size of the board and the
// plan marks can be seen at every window size. The three plan skills of the build fixture (fixtures_builds.go) sit in the SECOND tree,
// so the page has to put that tree first; the points in them are below their goal, so some read "Next" and some "Later". Fake tables, no
// game data.
type fakeSkills struct {
	name, code string
	plan       []string // the build fixture's three plan skills
}

func (f fakeSkills) View() skilltree.View {
	var sk []*data.Skill
	own := map[int]int{} // column of row 1 of tree 2 -> skill id
	pts := map[int]skilltree.Points{}
	id := 1
	for page := 1; page <= 3; page++ {
		for row := 1; row <= 6; row++ {
			for col := 1; col <= 3; col++ {
				if (row+col)%2 == 0 && row != 1 {
					continue
				}
				name := fmt.Sprintf("Skill %d", id)
				if page == 2 && row == 1 {
					name = f.plan[col-1]
					own[col] = id
				}
				s := &data.Skill{ID: id, Key: name, Name: name, Class: f.code, Page: page, Row: row, Column: col, ReqLevel: row * 6, MaxLevel: 20}
				s.Passive, s.Aura = id%4 == 0, id%7 == 0 // a mix of the three kinds so the badges show
				sk = append(sk, s)
				id++
			}
		}
	}
	for col, base := range map[int]int{1: 2, 2: 1} {
		pts[own[col]] = skilltree.Points{Base: base}
	}
	pts[1] = skilltree.Points{Base: 4}
	pts[3] = skilltree.Points{Base: 3, Bonus: 1}
	return skilltree.Build(skilltree.Tables{Skills: sk, Text: func(string) string { return "" }},
		skilltree.Hero{ClassCode: f.code, ClassName: f.name, Level: 18, Unspent: 2, Points: pts}, nil)
}

func mountSkills(m *http.ServeMux, class string) {
	kind := builtClasses[class]
	if kind.name == "" {
		kind = builtClasses["paladin"]
	}
	api := watch.NewSkillsAPI()
	api.Bind(fakeSkills{name: kind.name, code: kind.code, plan: kind.skills})
	h := api.Handler()
	for _, p := range watch.SkillsRoutes {
		m.Handle(p, h)
	}
}
