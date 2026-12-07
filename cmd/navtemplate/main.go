// navtemplate is the per-template navigation proof (docs/nav-template-coverage.md): it reads the level templates from
// the player's own MPQs at runtime (never committed), walks every preset DS1 and every maze room template between its
// openings, checks every link-compatible maze room pair, compares collision across tile variants, and reports the
// outdoor template library. The d2d fork's drlg-dump (optional) maps maze levels to templates, checks the renderer
// against the generator and samples outdoor levels.
//
//	navtemplate run   -mpq DIR [-drlg BIN -seeds K -work DIR] [-json OUT] [-md OUT] [-failing OUT] [-baseline FILE]
//	navtemplate check [-current FAILING_OR_SUMMARY.json] [-baseline data/navtemplate/failing.json]
//	navtemplate report -json SUMMARY.json [-md OUT.md]   (re-renders the tables from a saved run, no game data)
//	navtemplate calib -mpq DIR -drlg BIN -levels 25,8 [-seeds K] [-v]
//	navtemplate show  -mpq DIR -def D -file F [-type T]   (ASCII of one template, to the terminal only)
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: navtemplate run|check|calib ...")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "run":
		err = runCmd(os.Args[2:])
	case "check":
		err = checkCmd(os.Args[2:])
	case "calib":
		err = calibCmd(os.Args[2:])
	case "show":
		err = showCmd(os.Args[2:])
	case "report":
		err = reportCmd(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "navtemplate:", err)
		os.Exit(1)
	}
}

func defaultMPQ() string  { return os.Getenv("D2_MPQ_DIR") }
func defaultDRLG() string { return os.Getenv("D2_DRLG_DUMP") }

func parseInts(s string) []int {
	var out []int
	for _, f := range strings.Split(s, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(f)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func calibCmd(args []string) error {
	fs := flag.NewFlagSet("calib", flag.ExitOnError)
	mpqDir := fs.String("mpq", defaultMPQ(), "folder with the game's MPQs ($D2_MPQ_DIR)")
	bin := fs.String("drlg", defaultDRLG(), "drlg-dump binary of the d2d fork ($D2_DRLG_DUMP)")
	levels := fs.String("levels", "25", "level ids")
	seeds := fs.Int("seeds", 3, "map seeds 1..K")
	work := fs.String("work", os.TempDir()+"/navtemplate", "scratch folder for the dumps")
	flip := fs.Bool("flipy", true, "DT1 subtile rows stored bottom-up")
	verbose := fs.Bool("v", false, "per-room mismatches")
	fs.Parse(args)
	subFlipY = *flip
	g, err := openGame(*mpqDir)
	if err != nil {
		return err
	}
	tb, err := loadTables(g)
	if err != nil {
		return err
	}
	l := newLib(g, tb)
	var tot calibTally
	for _, lv := range parseInts(*levels) {
		dls, err := runDump(*bin, *mpqDir, lv, 1, *seeds, *work, true)
		if err != nil {
			return err
		}
		noteLevels(l, dls)
		t := calibLevel(l, dls, *verbose)
		fmt.Printf("level %d: %+v\n", lv, t)
		tot.add(t)
	}
	fmt.Printf("total: %+v\n", tot)
	return nil
}

// noteLevels records which level used which def in the dumps.
func noteLevels(l *lib, dls []*dumpLevel) {
	for _, dl := range dls {
		for _, r := range dl.Rooms {
			if !r.HasDef {
				continue
			}
			if l.defLevels[r.Def] == nil {
				l.defLevels[r.Def] = map[int]bool{}
			}
			l.defLevels[r.Def][dl.Level] = true
		}
	}
}
