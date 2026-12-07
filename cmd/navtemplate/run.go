package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"d2lod-bot/internal/nav"
)

// summary is what a run keeps: counts, names, ids and pass/fail, never game data.
type summary struct {
	Schema    string         `json:"schema"`
	Seeds     map[string]int `json:"seeds"`
	Calib     []calibRow     `json:"calib,omitempty"`
	Gen       []genResult    `json:"generator_check,omitempty"`
	Presets   []presetRes    `json:"presets"`
	Families  []famRes       `json:"families"`
	Templates []failRes      `json:"template_failures"`
	Pairs     []failRes      `json:"pair_failures"`
	Variants  []variantRow   `json:"tile_variants"`
	Outdoor   []outdoorRow   `json:"outdoor"`
	Rows      []rowRes       `json:"transition_rows"`
	Unmapped  []int          `json:"maze_levels_unmapped,omitempty"`
	OutLib    []outLib       `json:"outdoor_library"`
}

type calibRow struct {
	Act                     int
	Levels, Rooms, Subtiles int
	Agree                   int
	RenderOpen, RenderShut  int // dump blocked but the worst render open; dump open but the best render blocked (interior)
	Edge                    int // disagreements on the rooms' shared edge tiles (seam tiles depend on bring-up order)
}

type presetRes struct {
	Level   int    `json:"level"`
	Act     int    `json:"act"`
	Name    string `json:"name"`
	Def     int    `json:"def"`
	File    int    `json:"file"`
	Targets int    `json:"targets"`
	Reason  string `json:"reason,omitempty"`
	Detail  string `json:"detail,omitempty"`
	Row     string `json:"row,omitempty"` // a transition row with a special obstacle on this level
}

type famRes struct {
	Base      string         `json:"base"`
	Act       int            `json:"act"`
	Levels    []int          `json:"levels"`
	Defs      int            `json:"defs"`
	Templates int            `json:"templates"`
	TmplFail  map[string]int `json:"template_fail,omitempty"`
	Pairs     int            `json:"pairs"`
	PairFail  map[string]int `json:"pair_fail,omitempty"`
	OneOrder  int            `json:"pairs_failing_one_order_only,omitempty"`
	Aligned   int            `json:"pairs_aligned"`
	SideSigs  map[string]int `json:"opening_shapes_per_side"` // side -> distinct (offset,width) sets across the family
	SizeOdd   int            `json:"templates_off_size,omitempty"`
}

type failRes struct {
	ID     string `json:"id"`
	Act    int    `json:"act"`
	Family string `json:"family,omitempty"`
	Reason string `json:"reason"`
	Detail string `json:"detail,omitempty"`
}

type variantRow struct {
	Act           int `json:"act"`
	KeysUsed      int `json:"keys_used"`
	KeysVariants  int `json:"keys_with_variants"`
	KeysDiffer    int `json:"keys_variants_differ_in_walk"`
	Templates     int `json:"templates"`
	TemplatesDiff int `json:"templates_with_a_differing_key"`
}

type outdoorRow struct {
	Level        int     `json:"level"`
	Act          int     `json:"act"`
	Name         string  `json:"name"`
	Seeds        int     `json:"seeds"`
	PresetRooms  float64 `json:"preset_rooms_per_seed"`
	RoomsPerSeed float64 `json:"rooms_per_seed"`
	PlainShare   float64 `json:"plain_room_share"`
}

// outLib is the outdoor template library of an act: LvlPrest defs flagged Outdoors with no LevelId, and their DS1s.
type outLib struct {
	Act, Defs, Files int
}

type rowRes struct {
	From, To int
	Kind     string
	Class    string // maze, preset, outdoor, not a walk
	Evidence string
	None     bool `json:"no_evidence,omitempty"`
}

func runCmd(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	mpqDir := fs.String("mpq", defaultMPQ(), "folder with the game's MPQs ($D2_MPQ_DIR)")
	bin := fs.String("drlg", defaultDRLG(), "drlg-dump of the d2d fork ($D2_DRLG_DUMP); empty: no level mapping, calibration or outdoor sampling")
	mazeSeeds := fs.Int("seeds", 20, "map seeds per maze level for the level-to-template map")
	calSeeds := fs.Int("calseeds", 2, "map seeds per level for the renderer check (0: skip)")
	genSeeds := fs.Int("genseeds", 10, "map seeds per maze level for the generator cross-check (whole level, all warps joined)")
	outSeeds := fs.Int("outseeds", 10, "map seeds per outdoor level for the library report")
	work := fs.String("work", os.TempDir()+"/navtemplate", "scratch folder for the dumps (not committed)")
	jsonOut := fs.String("json", "", "write the summary JSON here")
	mdOut := fs.String("md", "", "write the markdown tables here")
	failOut := fs.String("failing", "", "write the ids-only failing list here")
	baseline := fs.String("baseline", "", "fail when a failure is not in this committed list")
	fs.Parse(args)
	g, err := openGame(*mpqDir)
	if err != nil {
		return err
	}
	tb, err := loadTables(g)
	if err != nil {
		return err
	}
	l := newLib(g, tb)
	sum := &summary{Schema: "navtemplate summary v1: counts, ids and pass/fail only (docs/nav-template-coverage.md)", Seeds: map[string]int{}}
	var levels []int
	for id := range tb.levels {
		levels = append(levels, id)
	}
	sort.Ints(levels)

	levelDefs := map[int]map[int]bool{}
	calib := map[int]*calibTally{}
	calibLv := map[int]int{}
	if *bin != "" {
		sum.Seeds["maze_map"] = *mazeSeeds
		sum.Seeds["calib"] = *calSeeds
		sum.Seeds["generator_check"] = *genSeeds
		sum.Seeds["outdoor"] = *outSeeds
		for _, id := range levels {
			lv := tb.levels[id]
			var k int
			switch lv.Drlg {
			case 1:
				k = *mazeSeeds
			case 3:
				k = *outSeeds
			default:
				continue
			}
			dls, err := runDump(*bin, *mpqDir, id, 1, k, *work, false)
			if err != nil {
				fmt.Fprintln(os.Stderr, "warn:", err)
				continue
			}
			noteLevels(l, dls)
			if lv.Drlg == 1 {
				levelDefs[id] = map[int]bool{}
				for _, dl := range dls {
					for _, r := range dl.Rooms {
						if r.HasDef {
							levelDefs[id][r.Def] = true
						}
					}
				}
			} else {
				sum.Outdoor = append(sum.Outdoor, outdoorStats(lv, dls))
			}
		}
		if *calSeeds > 0 || *genSeeds > 0 {
			for _, id := range levels {
				lv := tb.levels[id]
				if lv.Drlg != 1 && lv.Drlg != 2 || lv.Type == 1 || lv.Type == 12 || lv.Type == 20 || lv.Type == 26 || lv.Type == 29 {
					continue // towns: drlg-dump's collision mode leaves most town rooms 0x01 (U), not comparable
				}
				k := *calSeeds
				if lv.Drlg == 1 {
					k = max(k, *genSeeds)
				}
				if k == 0 {
					continue
				}
				dls, err := runDump(*bin, *mpqDir, id, 1, k, *work, true)
				if err != nil {
					fmt.Fprintln(os.Stderr, "warn:", err)
					continue
				}
				if lv.Drlg == 1 && *genSeeds > 0 {
					sum.Gen = append(sum.Gen, genCheck(l, lv, dls))
				}
				t := calibLevel(l, dls, false)
				if calib[lv.Act] == nil {
					calib[lv.Act] = &calibTally{}
				}
				calib[lv.Act].add(t)
				calibLv[lv.Act]++
			}
		}
	}
	for a := 1; a <= 5; a++ {
		if t := calib[a]; t != nil {
			sum.Calib = append(sum.Calib, calibRow{Act: a, Levels: calibLv[a], Rooms: t.Rooms, Subtiles: t.Cells, Agree: t.Inside,
				RenderOpen: t.MissBlock, RenderShut: t.ExtraBl, Edge: t.EdgeMiss + t.EdgeXtra})
		}
	}

	rows := nav.TransitionRows()
	special := map[int]string{}
	for _, r := range rows {
		switch r.Kind {
		case nav.KindBarrels, nav.KindBridge, nav.KindGate, nav.KindDoor:
			for _, lv := range []int{r.From, r.To} {
				special[lv] = fmt.Sprintf("%d>%d %s", r.From, r.To, r.Kind)
			}
		}
	}

	// (a) preset levels
	presetOK := map[int]string{}
	for _, id := range levels {
		lv := tb.levels[id]
		if lv.Drlg != 2 {
			continue
		}
		var p *prestRow
		for i := range tb.prest {
			if tb.prest[i].LevelID == id {
				p = &tb.prest[i]
				break
			}
		}
		if p == nil {
			continue
		}
		presetOK[id] = walkPreset(l, sum, lv, p, special[id], "")
	}

	// (b) maze families
	fams := mazeFamilies(l, levelDefs)
	famOf := map[int]*famRes{}
	mapped := map[int]bool{}
	for _, f := range fams {
		fr := maze(l, f, sum)
		sum.Families = append(sum.Families, fr)
		for _, lv := range f.Levels {
			famOf[lv] = &sum.Families[len(sum.Families)-1]
			mapped[lv] = true
		}
	}
	for _, id := range levels {
		if tb.levels[id].Drlg != 1 || mapped[id] {
			continue
		}
		// A maze level built from one unmasked def (the Tainted Sun tomb, the Ice River caves): walked like a preset.
		var defs []int
		for d := range levelDefs[id] {
			defs = append(defs, d)
		}
		sort.Ints(defs)
		if len(defs) == 0 {
			sum.Unmapped = append(sum.Unmapped, id)
		}
		worst := ""
		for _, d := range defs {
			if w := walkPreset(l, sum, tb.levels[id], tb.prestDef[d], special[id], " (maze of one def)"); w != "" {
				worst = w
			}
		}
		if len(defs) > 0 {
			presetOK[id] = worst
		}
	}

	for act := 1; act <= 5; act++ {
		o := outLib{Act: act}
		for _, p := range tb.prest {
			if p.Outdoors && p.LevelID == 0 && nameAct(p.Name) == act {
				o.Defs++
				for _, f := range p.Files {
					if f != "" {
						o.Files++
					}
				}
			}
		}
		sum.OutLib = append(sum.OutLib, o)
	}

	// (c) tile variants
	sum.Variants = variantStats(l)

	// (3) transition rows
	for _, r := range rows {
		rr := rowRes{From: r.From, To: r.To, Kind: r.Kind}
		if r.Kind == nav.KindPortal || r.Kind == nav.KindWaypoint {
			rr.Class = "not a walk"
			sum.Rows = append(sum.Rows, rr)
			continue
		}
		var ev []string
		var maze, outdoor bool
		for _, lv := range []int{r.From, r.To} {
			switch tb.levels[lv].Drlg {
			case 1:
				maze = true
				if fr := famOf[lv]; fr != nil && fr.Pairs > 0 {
					ev = append(ev, fmt.Sprintf("L%d %s: %d templates, %d pairs", lv, fr.Base, fr.Templates, fr.Pairs))
				} else if w, ok := presetOK[lv]; ok {
					ev = append(ev, fmt.Sprintf("L%d one-def maze walk: %s", lv, orPass(w)))
				} else {
					rr.None = true
					ev = append(ev, fmt.Sprintf("L%d: no maze template evidence", lv))
				}
			case 2:
				if w, ok := presetOK[lv]; ok {
					ev = append(ev, fmt.Sprintf("L%d preset walk: %s", lv, orPass(w)))
				}
			case 3:
				outdoor = true
				ev = append(ev, fmt.Sprintf("L%d outdoor: sampled only", lv))
			}
		}
		switch {
		case maze:
			rr.Class = "maze"
		case outdoor:
			rr.Class = "outdoor"
		default:
			rr.Class = "preset"
		}
		rr.Evidence = strings.Join(ev, "; ")
		sum.Rows = append(sum.Rows, rr)
	}

	if *jsonOut != "" {
		b, _ := json.MarshalIndent(sum, "", " ")
		if err := os.WriteFile(*jsonOut, append(b, '\n'), 0o644); err != nil {
			return err
		}
	}
	fails := failingIDs(sum)
	if *failOut != "" {
		if err := writeFailing(*failOut, fails); err != nil {
			return err
		}
	}
	if *mdOut != "" {
		if err := os.WriteFile(*mdOut, []byte(markdown(sum)), 0o644); err != nil {
			return err
		}
	}
	fmt.Print(markdown(sum))
	if *baseline != "" {
		return compareBaseline(*baseline, fails)
	}
	return nil
}

// presetTargets: warps and, when the level has border links (edges), open runs on the four edge lines of a preset
// DS1 (exits to neighbouring levels).
func presetTargets(c *coll, edges bool) []target {
	var ts []target
	g := c.grid(vWorstOpen)
	for _, s := range []int{1, 2, 4, 8} {
		if !edges {
			break
		}
		line := edgeLine(c, s)
		for k, r := range runsOn(g, line) {
			ts = append(ts, target{Name: fmt.Sprintf("%s%d", sideNames[s], k), Key: sideNames[s], Cells: runCells(line, r)})
		}
	}
	for k, w := range c.Warps {
		ts = append(ts, target{Name: fmt.Sprintf("warp%d", k), Key: fmt.Sprintf("warp%d", k), Cells: warpCells(c, w)})
	}
	return ts
}

// maze renders a family's templates, walks each between its openings and checks every link-compatible pair.
func maze(l *lib, f *family, sum *summary) famRes {
	fr := famRes{Base: f.Base, Act: f.Act, Levels: f.Levels, Defs: len(f.Defs), TmplFail: map[string]int{}, PairFail: map[string]int{}, SideSigs: map[string]int{}}
	var ts []*tmpl
	for _, d := range f.Defs {
		p := l.tb.prestDef[d]
		mask, _ := maskOf(p.Name)
		for fi, file := range p.Files {
			if file == "" {
				continue
			}
			c, _, err := l.template(d, fi)
			if err != nil {
				sum.Templates = append(sum.Templates, failRes{ID: fmt.Sprintf("%d/%d", d, fi), Act: f.Act, Family: f.Base, Reason: "unreadable", Detail: err.Error()})
				fr.TmplFail["unreadable"]++
				continue
			}
			t := &tmpl{Def: d, File: fi, Name: p.Name, Mask: mask, C: c, Runs: map[int][]run{}}
			g := c.grid(vWorstOpen)
			for _, s := range []int{1, 2, 4, 8} {
				t.Runs[s] = runsOn(g, edgeLine(c, s))
			}
			if f.Size[0] > 0 && (c.W != (f.Size[0]+1)*5 || c.H != (f.Size[1]+1)*5) {
				fr.SizeOdd++
			}
			ts = append(ts, t)
			fr.Templates++
			reason, detail := "", ""
			for _, s := range []int{1, 2, 4, 8} {
				if mask&s != 0 && len(t.Runs[s]) == 0 {
					reason, detail = reasonMissing, "side "+sideNames[s]
				}
			}
			if reason == "" {
				reason, detail = classify(c, t.targets(0), false)
			}
			if reason != "" {
				fr.TmplFail[reason]++
				sum.Templates = append(sum.Templates, failRes{ID: t.id(), Act: f.Act, Family: f.Base, Reason: reason, Detail: detail})
			}
		}
	}
	sigs := map[int]map[string]bool{}
	for _, t := range ts {
		for _, s := range []int{1, 2, 4, 8} {
			if t.Mask&s == 0 {
				continue
			}
			if sigs[s] == nil {
				sigs[s] = map[string]bool{}
			}
			sigs[s][fmt.Sprint(t.Runs[s])] = true
		}
	}
	for s, m := range sigs {
		fr.SideSigs[sideNames[s]] = len(m)
	}
	pc := newPairCache()
	for _, ax := range [][2]int{{2, 1}, {4, 8}} {
		for _, a := range ts {
			if a.Mask&ax[0] == 0 {
				continue
			}
			for _, b := range ts {
				if b.Mask&ax[1] == 0 || a.C.W != b.C.W || a.C.H != b.C.H {
					continue
				}
				r := checkPair(pc, a, b, ax[0], ax[1])
				fr.Pairs++
				if r.Aligned {
					fr.Aligned++
				}
				if r.Reason != "" {
					fr.PairFail[r.Reason]++
					if r.OneOrd {
						fr.OneOrder++
					}
					sum.Pairs = append(sum.Pairs, failRes{ID: fmt.Sprintf("%s:%s>%s", r.Axis, r.A, r.B), Act: f.Act, Family: f.Base, Reason: r.Reason})
				}
			}
		}
	}
	return fr
}

func outdoorStats(lv levelRow, dls []*dumpLevel) outdoorRow {
	o := outdoorRow{Level: lv.ID, Act: lv.Act, Name: lv.Name, Seeds: len(dls)}
	var rooms, plain int
	for _, dl := range dls {
		for _, r := range dl.Rooms {
			rooms++
			if r.Kind == 1 {
				plain++
			}
		}
	}
	if len(dls) > 0 {
		o.RoomsPerSeed = float64(rooms) / float64(len(dls))
		o.PresetRooms = float64(rooms-plain) / float64(len(dls))
	}
	if rooms > 0 {
		o.PlainShare = float64(plain) / float64(rooms)
	}
	return o
}

// variantStats answers "do tile variants differ in collision": per act, the tile keys the rendered templates use, how
// many can roll more than one tile, and how many of those differ in a walk-blocking subtile.
func variantStats(l *lib) []variantRow {
	type acc struct {
		used, vars, diff map[string]bool
		tmpl, tdiff      int
	}
	by := map[int]*acc{}
	for k, c := range l.colls {
		p := l.tb.prestDef[k[0]]
		act := nameAct(p.Name)
		if act == 0 {
			act = l.tb.levels[p.LevelID].Act
		}
		a := by[act]
		if a == nil {
			a = &acc{used: map[string]bool{}, vars: map[string]bool{}, diff: map[string]bool{}}
			by[act] = a
		}
		ty := l.defType[k[0]]
		a.tmpl++
		if len(c.DiffKeys) > 0 {
			a.tdiff++
		}
		for vk := range c.VarKeys {
			a.vars[fmt.Sprint(ty, vk)] = true
		}
		for vk := range c.DiffKeys {
			a.diff[fmt.Sprint(ty, vk)] = true
		}
		for _, f := range c.usedKeys {
			a.used[fmt.Sprint(ty, f)] = true
		}
	}
	var out []variantRow
	for act := 1; act <= 5; act++ {
		if a := by[act]; a != nil {
			out = append(out, variantRow{Act: act, KeysUsed: len(a.used), KeysVariants: len(a.vars), KeysDiffer: len(a.diff), Templates: a.tmpl, TemplatesDiff: a.tdiff})
		}
	}
	return out
}

func orPass(r string) string {
	if r == "" {
		return "pass"
	}
	return r
}

// walkPreset walks every file variant of a preset def (warps and border runs, one group needed) and returns the last
// non-pass reason.
func walkPreset(l *lib, sum *summary, lv levelRow, p *prestRow, row, suffix string) string {
	worst := ""
	for fi, f := range p.Files {
		if f == "" {
			continue
		}
		c, _, err := l.template(p.Def, fi)
		res := presetRes{Level: lv.ID, Act: lv.Act, Name: lv.Name + suffix, Def: p.Def, File: fi}
		if err != nil {
			res.Reason, res.Detail = "unreadable", err.Error()
		} else {
			ts := presetTargets(c, !lv.warpOnly())
			res.Targets = len(ts)
			res.Reason, res.Detail = classify(c, ts, true)
			if res.Reason == reasonPocket {
				res.Reason = reasonBridge
				res.Row = row
			}
		}
		if res.Reason != "" {
			worst = res.Reason
		}
		sum.Presets = append(sum.Presets, res)
	}
	return worst
}
