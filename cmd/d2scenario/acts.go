package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"d2lod-bot/internal/scenario"
)

// cmdActs prints the per-act segment rows of a finished run: results.json gives the budget (the time cap), the bot log
// (next to it as <id>_<class>_<seed>.bot.log unless given) the minutes. One block per result whose log is found.
func cmdActs(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("acts", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the segments as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 || fs.NArg() > 2 {
		return fmt.Errorf("usage: acts [-json] results.json [bot.log]")
	}
	rs, err := readResults(fs.Arg(0))
	if err != nil {
		return err
	}
	type out struct {
		ID        string                `json:"id"`
		Class     string                `json:"class"`
		Seed      int64                 `json:"seed"`
		Status    string                `json:"status"`
		BudgetMin float64               `json:"budget_min"`
		Segments  []scenario.ActSegment `json:"segments"`
	}
	var all []out
	for _, r := range rs {
		path := fs.Arg(1)
		if path == "" {
			path = filepath.Join(filepath.Dir(fs.Arg(0)), fmt.Sprintf("%s_%s_%d.bot.log", r.ID, r.Class, r.Seed))
		}
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "acts: %s: %v (skipped)\n", r.ID, err)
			continue
		}
		segs, err := scenario.ActSegments(f, r.BudgetMin)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		all = append(all, out{r.ID, r.Class, int64(r.Seed), r.Status, r.BudgetMin, segs})
	}
	if len(all) == 0 {
		return fmt.Errorf("no bot log found for any result")
	}
	if *asJSON {
		return json.NewEncoder(w).Encode(all)
	}
	for _, o := range all {
		fmt.Fprintf(w, "%s %s seed %d (%s)\n", o.ID, o.Class, o.Seed, o.Status)
		scenario.ActRows(w, fmt.Sprintf("%s %s seed %d", o.ID, o.Class, o.Seed), o.Segments, o.BudgetMin)
	}
	return nil
}
