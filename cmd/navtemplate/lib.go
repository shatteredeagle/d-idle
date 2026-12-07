package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// lib is the template library read from the player's MPQs: defs, their DS1 files and DT1 sets, rendered on demand.
type lib struct {
	g         *gameData
	tb        *tables
	dt1       map[string][]dt1Tile
	ds1s      map[string]*ds1
	ds1Err    map[string]error
	tsets     map[string]*tileSet
	defType   map[int]int          // def -> level type
	typeHow   map[int]string       // def -> "levels.txt", "drlg-dump", "best fit"
	defLevels map[int]map[int]bool // def -> maze or outdoor levels seen using it (drlg-dump)
	opts      renderOpts
	colls     map[[2]int]*coll
}

func newLib(g *gameData, tb *tables) *lib {
	return &lib{g: g, tb: tb, dt1: map[string][]dt1Tile{}, ds1s: map[string]*ds1{}, ds1Err: map[string]error{}, tsets: map[string]*tileSet{},
		defType: map[int]int{}, typeHow: map[int]string{}, defLevels: map[int]map[int]bool{}, colls: map[[2]int]*coll{}}
}

func (l *lib) loadDS1(name string) (*ds1, error) {
	if d, ok := l.ds1s[name]; ok {
		return d, l.ds1Err[name]
	}
	b, err := l.g.read(tilePath(name))
	var d *ds1
	if err == nil {
		d, err = parseDS1(b)
	}
	l.ds1s[name], l.ds1Err[name] = d, err
	return d, err
}

func (l *lib) tileSet(levelType, mask int) (*tileSet, error) {
	k := fmt.Sprintf("%d/%d", levelType, mask)
	if ts, ok := l.tsets[k]; ok {
		return ts, nil
	}
	ts, err := newTileSet(l.g, l.dt1, l.tb.dt1Files(levelType, mask))
	if err != nil {
		return nil, err
	}
	l.tsets[k] = ts
	return ts, nil
}

var actRe = regexp.MustCompile(`^Act (\d)`)

func nameAct(s string) int {
	if m := actRe.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

// typeOf is the level type whose DT1s a def's tiles come from: Levels.txt for a def with a LevelId, else the type of
// the levels drlg-dump saw use it, else the type of its act whose masked DT1s resolve the most of its tile keys.
func (l *lib) typeOf(def int) int {
	if t, ok := l.defType[def]; ok {
		return t
	}
	p := l.tb.prestDef[def]
	if p == nil {
		return 0
	}
	if lv, ok := l.tb.levels[p.LevelID]; ok && p.LevelID != 0 {
		l.defType[def], l.typeHow[def] = lv.Type, "levels.txt"
		return lv.Type
	}
	for lvl := range l.defLevels[def] {
		if lv, ok := l.tb.levels[lvl]; ok {
			l.defType[def], l.typeHow[def] = lv.Type, "drlg-dump"
			return lv.Type
		}
	}
	best, bestMiss := 0, 1<<30
	act := nameAct(p.Name)
	for t := range l.tb.types {
		if act != 0 && nameAct(l.tb.typeName[t]) != act || t == 0 {
			continue
		}
		ts, err := l.tileSet(t, p.Dt1Mask)
		if err != nil || len(ts.byKey) == 0 {
			continue
		}
		miss := 0
		for _, f := range p.Files {
			if f == "" {
				continue
			}
			d, err := l.loadDS1(f)
			if err != nil {
				continue
			}
			miss += len(render(d, ts, l.opts).Missing)
		}
		if miss < bestMiss || miss == bestMiss && t < best {
			best, bestMiss = t, miss
		}
	}
	l.defType[def], l.typeHow[def] = best, "best fit"
	return best
}

// template renders def's file variant fi (index into its Files).
func (l *lib) template(def, fi int) (*coll, *ds1, error) {
	p := l.tb.prestDef[def]
	if p == nil || fi < 0 || fi >= len(p.Files) || p.Files[fi] == "" {
		return nil, nil, fmt.Errorf("def %d file %d: no such template", def, fi)
	}
	d, err := l.loadDS1(p.Files[fi])
	if err != nil {
		return nil, nil, fmt.Errorf("def %d %s: %w", def, p.Files[fi], err)
	}
	if c, ok := l.colls[[2]int{def, fi}]; ok {
		return c, d, nil
	}
	ts, err := l.tileSet(l.typeOf(def), p.Dt1Mask)
	if err != nil {
		return nil, nil, err
	}
	o := l.opts
	o.animate = p.Animate
	c := render(d, ts, o)
	l.colls[[2]int{def, fi}] = c
	return c, d, nil
}

// maskOf reads the link mask from a maze def name's last word (letters of NSEW; 1 W, 2 E, 4 S, 8 N); ok false when the
// name ends otherwise.
func maskOf(name string) (int, bool) {
	f := strings.Fields(name)
	if len(f) == 0 {
		return 0, false
	}
	w := f[len(f)-1]
	m := 0
	for _, c := range w {
		switch c {
		case 'W':
			m |= 1
		case 'E':
			m |= 2
		case 'S':
			m |= 4
		case 'N':
			m |= 8
		default:
			return 0, false
		}
	}
	return m, m != 0
}
