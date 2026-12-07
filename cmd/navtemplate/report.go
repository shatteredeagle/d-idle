package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

// failing is the committed ids-only list (data/navtemplate/failing.json): one string per failing template or pair,
// "<kind>:<id>:<reason>". It holds level ids, LvlPrest def ids and file slots, never game data.
type failing struct {
	Schema   string   `json:"schema"`
	Failures []string `json:"failures"`
}

const failingSchema = "navtemplate failing v1: preset:<level>/<def>/<file>, tmpl:<def>/<file>, pair:<axis>:<def>/<file>><def>/<file>, each :<reason>"

func failingIDs(s *summary) []string {
	var out []string
	for _, p := range s.Presets {
		if p.Reason != "" {
			out = append(out, fmt.Sprintf("preset:%d/%d/%d:%s", p.Level, p.Def, p.File, p.Reason))
		}
	}
	for _, t := range s.Templates {
		out = append(out, fmt.Sprintf("tmpl:%s:%s", t.ID, t.Reason))
	}
	for _, p := range s.Pairs {
		if p.Reason == reasonDoor {
			continue // door-needed pairs follow from their templates' doors; counted in the tables
		}
		out = append(out, fmt.Sprintf("pair:%s:%s", p.ID, p.Reason))
	}
	sort.Strings(out)
	return out
}

func writeFailing(path string, ids []string) error {
	b, err := json.MarshalIndent(failing{Schema: failingSchema, Failures: ids}, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func readFailing(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f failing
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f.Failures, nil
}

// newFailures is the failures of cur that the baseline does not list (a fixed one may leave the baseline; it is
// reported, not an error).
func newFailures(base, cur []string) (added, gone []string) {
	b, c := map[string]bool{}, map[string]bool{}
	for _, x := range base {
		b[x] = true
	}
	for _, x := range cur {
		c[x] = true
		if !b[x] {
			added = append(added, x)
		}
	}
	for _, x := range base {
		if !c[x] {
			gone = append(gone, x)
		}
	}
	return added, gone
}

func compareBaseline(path string, cur []string) error {
	base, err := readFailing(path)
	if err != nil {
		return err
	}
	added, gone := newFailures(base, cur)
	for _, x := range gone {
		fmt.Println("no longer failing:", x)
	}
	if len(added) > 0 {
		for _, x := range added {
			fmt.Println("NEW failure:", x)
		}
		return fmt.Errorf("%d new failure(s) against %s", len(added), path)
	}
	fmt.Printf("ok: %d failure(s), none new against %s\n", len(cur), path)
	return nil
}

// checkCmd is the CI mode: it needs no game data, only a run's failing list (or summary) and the committed baseline.
func checkCmd(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	cur := fs.String("current", "", "failing list (-failing of a run) or summary JSON (-json of a run)")
	base := fs.String("baseline", "data/navtemplate/failing.json", "committed failing list")
	fs.Parse(args)
	if *cur == "" {
		// Nothing to compare: still prove the baseline parses (the CI step on a host without game data).
		ids, err := readFailing(*base)
		if err != nil {
			return err
		}
		fmt.Printf("baseline %s: %d failure(s) listed; no -current run to compare\n", *base, len(ids))
		return nil
	}
	b, err := os.ReadFile(*cur)
	if err != nil {
		return err
	}
	var ids []string
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(b, &probe); err != nil {
		return err
	}
	if _, ok := probe["failures"]; ok {
		if ids, err = readFailing(*cur); err != nil {
			return err
		}
	} else {
		var s summary
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		ids = failingIDs(&s)
	}
	return compareBaseline(*base, ids)
}

func pct(n, d int) string {
	if d == 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f %%", 100*float64(n)/float64(d))
}

func reasons(m map[string]int) string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	var out []string
	for _, k := range ks {
		out = append(out, fmt.Sprintf("%s %d", k, m[k]))
	}
	if len(out) == 0 {
		return "0"
	}
	return strings.Join(out, ", ")
}

func ints(xs []int) string {
	var s []string
	for _, x := range xs {
		s = append(s, fmt.Sprint(x))
	}
	return strings.Join(s, " ")
}

// markdown renders the committed result tables (counts, names, ids, pass/fail).
func markdown(s *summary) string {
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f, a...) }
	w("## Renderer check against drlg-dump (interior subtiles, BlockWalk)\n\n")
	w("| act | levels | rooms | subtiles | agree | dump blocked, render open | dump open, render blocked | edge-tile disagreements |\n|---|---|---|---|---|---|---|---|\n")
	for _, c := range s.Calib {
		w("| %d | %d | %d | %d | %s | %d | %d | %d |\n", c.Act, c.Levels, c.Rooms, c.Subtiles, pct(c.Agree, c.Subtiles), c.RenderOpen, c.RenderShut, c.Edge)
	}
	type actT struct{ pl, pv, pd, pf, ft, tt, td, ts, tf, pp, pa, pdoor, pfail int }
	acts := map[int]*actT{}
	get := func(a int) *actT {
		if acts[a] == nil {
			acts[a] = &actT{}
		}
		return acts[a]
	}
	seenLv := map[int]bool{}
	for _, p := range s.Presets {
		a := get(p.Act)
		if !seenLv[p.Level] {
			seenLv[p.Level] = true
			a.pl++
		}
		a.pv++
		switch p.Reason {
		case "":
		case reasonDoor:
			a.pd++
		default:
			a.pf++
		}
	}
	for _, f := range s.Families {
		a := get(f.Act)
		a.ft++
		a.tt += f.Templates
		for r, n := range f.TmplFail {
			switch r {
			case reasonDoor:
				a.td += n
			case reasonSplit:
				a.ts += n
			default:
				a.tf += n
			}
		}
		a.pp += f.Pairs
		a.pa += f.Aligned
		for r, n := range f.PairFail {
			if r == reasonDoor {
				a.pdoor += n
			} else {
				a.pfail += n
			}
		}
	}
	w("\n## Coverage per act\n\nDoor needed: the walk joins only with door tiles open (the executor opens doors). Split room: the room's openings join only through its neighbours (the generator cross-check covers the composition). Fail: sealed pocket, opening missing or misaligned, collision differs.\n\n")
	w("| act | preset levels | preset DS1 variants | door needed | fail | maze tilesets | maze templates | door needed | split room | fail | room pairs | aligned | door needed | fail |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	tot := actT{}
	for a := 1; a <= 5; a++ {
		x := get(a)
		w("| %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", a, x.pl, x.pv, x.pd, x.pf, x.ft, x.tt, x.td, x.ts, x.tf, x.pp, x.pa, x.pdoor, x.pfail)
		tot.pl += x.pl
		tot.pv += x.pv
		tot.pd += x.pd
		tot.pf += x.pf
		tot.ft += x.ft
		tot.tt += x.tt
		tot.td += x.td
		tot.ts += x.ts
		tot.tf += x.tf
		tot.pp += x.pp
		tot.pa += x.pa
		tot.pdoor += x.pdoor
		tot.pfail += x.pfail
	}
	w("| all | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", tot.pl, tot.pv, tot.pd, tot.pf, tot.ft, tot.tt, tot.td, tot.ts, tot.tf, tot.pp, tot.pa, tot.pdoor, tot.pfail)
	if len(s.Unmapped) > 0 {
		w("\nMaze levels with no tileset mapped: %s\n", ints(s.Unmapped))
	}

	w("\n## Preset levels (DrlgType 2)\n\n| level | act | name | def | file | targets | result | detail | special row |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, p := range s.Presets {
		r := p.Reason
		if r == "" {
			r = "pass"
		}
		w("| %d | %d | %s | %d | %d | %d | %s | %s | %s |\n", p.Level, p.Act, p.Name, p.Def, p.File, p.Targets, r, p.Detail, p.Row)
	}
	w("\n## Maze tilesets (DrlgType 1)\n\n| tileset | act | levels | defs | templates | template fail | pairs | aligned | pair fail | one order only | opening shapes per side | off size |\n|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, f := range s.Families {
		var sides []string
		for _, sd := range []string{"W", "E", "S", "N"} {
			if n, ok := f.SideSigs[sd]; ok {
				sides = append(sides, fmt.Sprintf("%s %d", sd, n))
			}
		}
		w("| %s | %d | %s | %d | %d | %s | %d | %d | %s | %d | %s | %d |\n", f.Base, f.Act, ints(f.Levels), f.Defs, f.Templates, reasons(f.TmplFail), f.Pairs, f.Aligned, reasons(f.PairFail), f.OneOrder, strings.Join(sides, ", "), f.SizeOdd)
	}
	if len(s.Gen) > 0 {
		w("\n## Generator cross-check (maze levels, drlg-dump, all rooms up, doors open)\n\n| level | act | seeds | seeds with all warps joined | warps seen | first failing |\n|---|---|---|---|---|---|\n")
		for _, g := range s.Gen {
			w("| %d | %d | %d | %d | %d | %s |\n", g.Level, g.Act, g.Seeds, g.Joined, g.Warps, g.Example)
		}
	}
	w("\n## Failing maze templates\n\nDoor-needed and split-room templates are counted in the tileset table; their ids are in data/navtemplate/failing.json.\n\n| template (def/file) | act | tileset | reason | detail |\n|---|---|---|---|---|\n")
	for _, t := range s.Templates {
		if t.Reason == reasonDoor || t.Reason == reasonSplit {
			continue
		}
		w("| %s | %d | %s | %s | %s |\n", t.ID, t.Act, t.Family, t.Reason, t.Detail)
	}
	w("\n## Failing pairs, by tileset and reason\n\n| tileset | reason | pairs | example |\n|---|---|---|---|\n")
	type pk struct{ fam, reason string }
	pc := map[pk][]string{}
	var pks []pk
	for _, p := range s.Pairs {
		k := pk{p.Family, p.Reason}
		if pc[k] == nil {
			pks = append(pks, k)
		}
		pc[k] = append(pc[k], p.ID)
	}
	for _, k := range pks {
		w("| %s | %s | %d | %s |\n", k.fam, k.reason, len(pc[k]), pc[k][0])
	}
	w("\n## Tile variants and collision\n\n| act | templates | tile keys used | keys with more than one pickable tile | of those, differ in a walk block | templates with such a key |\n|---|---|---|---|---|---|\n")
	for _, v := range s.Variants {
		w("| %d | %d | %d | %d | %d | %d |\n", v.Act, v.Templates, v.KeysUsed, v.KeysVariants, v.KeysDiffer, v.TemplatesDiff)
	}
	w("\n## Outdoor levels (DrlgType 3): library and sampling\n\nLibrary per act (LvlPrest defs flagged Outdoors, no LevelId):\n\n| act | outdoor defs | DS1 files |\n|---|---|---|\n")
	for _, o := range s.OutLib {
		w("| %d | %d | %d |\n", o.Act, o.Defs, o.Files)
	}
	w("\nSampled levels (drlg-dump, 8x8 rooms: plain = random fill, preset = a template piece):\n\n| level | act | name | seeds | rooms per seed | preset rooms per seed | plain-room share |\n|---|---|---|---|---|---|---|\n")
	for _, o := range s.Outdoor {
		w("| %d | %d | %s | %d | %.1f | %.1f | %.0f %% |\n", o.Level, o.Act, o.Name, o.Seeds, o.RoomsPerSeed, o.PresetRooms, 100*o.PlainShare)
	}
	w("\n## Transition rows against template evidence\n\n")
	cls := map[string]int{}
	var none []rowRes
	for _, r := range s.Rows {
		cls[r.Class]++
		if r.None {
			none = append(none, r)
		}
	}
	w("Rows by class: %s.\n\n", reasons(cls))
	w("Maze rows with no template evidence: %d\n\n", len(none))
	if len(none) > 0 {
		w("| from | to | kind | evidence |\n|---|---|---|---|\n")
		for _, r := range none {
			w("| %d | %d | %s | %s |\n", r.From, r.To, r.Kind, r.Evidence)
		}
	}
	return b.String()
}

func reportCmd(args []string) error {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	in := fs.String("json", "", "summary JSON of a run")
	out := fs.String("md", "", "write the tables here (default stdout)")
	fs.Parse(args)
	b, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	var s summary
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if *out == "" {
		fmt.Print(markdown(&s))
		return nil
	}
	return os.WriteFile(*out, []byte(markdown(&s)), 0o644)
}
