package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"d2lod-bot/internal/data/mpq"
)

// gameData is the player's MPQ stack in the game's priority order (patch first). Nothing read here is written to the repo:
// the tool keeps only counts, names, ids and pass/fail results.
type gameData struct {
	arcs []*mpq.Archive
}

func openGame(dir string) (*gameData, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	g := &gameData{}
	for _, want := range []string{"patch_d2.mpq", "d2exp.mpq", "d2data.mpq"} {
		for _, e := range ents {
			if strings.EqualFold(e.Name(), want) {
				a, err := mpq.Open(filepath.Join(dir, e.Name()))
				if err != nil {
					return nil, fmt.Errorf("%s: %w", e.Name(), err)
				}
				g.arcs = append(g.arcs, a)
			}
		}
	}
	if len(g.arcs) == 0 {
		return nil, fmt.Errorf("no d2data.mpq / d2exp.mpq / Patch_D2.mpq in %s", dir)
	}
	return g, nil
}

func (g *gameData) read(name string) ([]byte, error) {
	name = strings.ReplaceAll(name, "/", `\`)
	for _, a := range g.arcs {
		if a.Has(name) {
			return a.ReadFile(name)
		}
	}
	return nil, fmt.Errorf("%w: %s", mpq.ErrNotFound, name)
}

// tilePath is the archive path of a DS1 or DT1 named relative to the tiles directory, as the tables name them.
func tilePath(rel string) string {
	return `data\global\tiles\` + strings.ReplaceAll(rel, "/", `\`)
}

// table is one tab-separated excel table: header names and rows (the "Expansion" divider rows are dropped).
type table struct {
	col  map[string]int
	rows [][]string
}

func (g *gameData) table(name string) (*table, error) {
	b, err := g.read(`data\global\excel\` + name + ".txt")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n")
	if len(lines) < 2 {
		return nil, errors.New(name + ": empty")
	}
	t := &table{col: map[string]int{}}
	for i, h := range strings.Split(lines[0], "\t") {
		t.col[strings.ToLower(h)] = i
	}
	for _, l := range lines[1:] {
		f := strings.Split(l, "\t")
		if len(f) < 2 || l == "" || strings.TrimSpace(f[0]) == "Expansion" {
			continue
		}
		t.rows = append(t.rows, f)
	}
	return t, nil
}

func (t *table) str(r []string, c string) string {
	i, ok := t.col[strings.ToLower(c)]
	if !ok || i >= len(r) {
		return ""
	}
	return r[i]
}

func (t *table) num(r []string, c string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(t.str(r, c)))
	return n
}

// levelRow is the part of Levels.txt the proof needs.
type levelRow struct {
	ID, Act, Type, Drlg int
	Name                string
	VisTo               []int // Vis slots with a level
	WalkTo              []int // of those, Warp -1: the levels joined across the border (no warp tile)
}

// warpOnly reports a level whose Levels.txt links all go through warp tiles (Arreat Summit, Nihlathak's Temple, the
// Kurast temples): its border has no exit, so an open run on a DS1 edge is not a target. A level with no Vis at all
// (the towns: their links come from the act layout at run time) keeps its edge runs.
func (r levelRow) warpOnly() bool { return len(r.VisTo) > 0 && len(r.WalkTo) == 0 }

// prestRow is one LvlPrest def.
type prestRow struct {
	Def, LevelID, SizeX, SizeY, Dt1Mask int
	FillBlanks, KillEdge, Outdoors      bool
	Animate                             bool
	Name                                string
	Files                               []string
}

type tables struct {
	levels   map[int]levelRow
	prest    []prestRow
	prestDef map[int]*prestRow
	types    map[int][]string // LvlTypes id -> File 1..32 ("" where 0)
	typeName map[int]string
	typeAct  map[int]int
	mazeSize map[int][2]int // maze level id -> room size from LvlMaze
}

func loadTables(g *gameData) (*tables, error) {
	tb := &tables{levels: map[int]levelRow{}, prestDef: map[int]*prestRow{}, types: map[int][]string{}, typeName: map[int]string{}, typeAct: map[int]int{}, mazeSize: map[int][2]int{}}
	lv, err := g.table("Levels")
	if err != nil {
		return nil, err
	}
	for _, r := range lv.rows {
		id := lv.num(r, "Id")
		if id == 0 {
			continue
		}
		row := levelRow{ID: id, Act: lv.num(r, "Act") + 1, Type: lv.num(r, "LevelType"), Drlg: lv.num(r, "DrlgType"), Name: lv.str(r, "Name")}
		for k := 0; k < 8; k++ {
			to := lv.num(r, fmt.Sprintf("Vis%d", k))
			if to <= 0 {
				continue
			}
			row.VisTo = append(row.VisTo, to)
			if strings.TrimSpace(lv.str(r, fmt.Sprintf("Warp%d", k))) == "-1" {
				row.WalkTo = append(row.WalkTo, to)
			}
		}
		tb.levels[id] = row
	}
	lp, err := g.table("LvlPrest")
	if err != nil {
		return nil, err
	}
	for _, r := range lp.rows {
		p := prestRow{Def: lp.num(r, "Def"), LevelID: lp.num(r, "LevelId"), SizeX: lp.num(r, "SizeX"), SizeY: lp.num(r, "SizeY"),
			Dt1Mask: lp.num(r, "Dt1Mask"), FillBlanks: lp.num(r, "FillBlanks") != 0, KillEdge: lp.num(r, "KillEdge") != 0,
			Outdoors: lp.num(r, "Outdoors") != 0, Animate: lp.num(r, "Animate") != 0, Name: lp.str(r, "Name")}
		if p.Def == 0 {
			continue
		}
		// Files are slots File1..6, indexed as the generator indexes them (drlg-dump "file N" is the slot); a "0" slot is a
		// hole (Lut Gholein: File1 0, File2 and File3 named). The Files count column is not reliable (Act 1 town: 0).
		for i := 1; i <= 6; i++ {
			f := lp.str(r, fmt.Sprintf("File%d", i))
			if f == "0" {
				f = ""
			}
			p.Files = append(p.Files, f)
		}
		for len(p.Files) > 0 && p.Files[len(p.Files)-1] == "" {
			p.Files = p.Files[:len(p.Files)-1]
		}
		tb.prest = append(tb.prest, p)
	}
	for i := range tb.prest {
		tb.prestDef[tb.prest[i].Def] = &tb.prest[i]
	}
	lt, err := g.table("LvlTypes")
	if err != nil {
		return nil, err
	}
	for _, r := range lt.rows {
		id := lt.num(r, "Id")
		files := make([]string, 32)
		for i := range files {
			if f := lt.str(r, fmt.Sprintf("File %d", i+1)); f != "0" {
				files[i] = f
			}
		}
		tb.types[id] = files
		tb.typeName[id] = lt.str(r, "Name")
		tb.typeAct[id] = lt.num(r, "Act")
	}
	lm, err := g.table("LvlMaze")
	if err != nil {
		return nil, err
	}
	for _, r := range lm.rows {
		if id := lm.num(r, "Level"); id > 0 {
			tb.mazeSize[id] = [2]int{lm.num(r, "SizeX"), lm.num(r, "SizeY")}
		}
	}
	return tb, nil
}

// alwaysDT1 are the files the game appends to every room's DT1 list after the masked ones (V: the d2d fork's
// room_dt1_list, FUN_0066f240). Their tiles matter where a key has no tile in the level's own files: the fallback
// pick, orientation 10 style 0 sequence 0, then comes from the first list file that has one.
var alwaysDT1 = []string{"Act1/Outdoors/Blank.dt1", "Act1/Barracks/InvisWal.dt1", "Act1/Barracks/Warp.dt1"}

// dt1Files is the DT1 list a def loads: the level type's files selected by the def's Dt1Mask (bit i = File i+1),
// then the three files every room lists.
func (tb *tables) dt1Files(levelType, mask int) []string {
	var out []string
	for i, f := range tb.types[levelType] {
		if f != "" && mask&(1<<i) != 0 {
			out = append(out, f)
		}
	}
	return append(out, alwaysDT1...)
}
