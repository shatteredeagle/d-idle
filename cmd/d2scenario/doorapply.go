package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"d2lod-bot/internal/scenario"
)

// cmdDoorApply is the one applier of the Andariel door bench variants: it reads one scenario row (JSON) on stdin, applies the
// named variants of -variants and writes the resulting row on stdout. The batch driver (tools/provingground/doorbench.py) calls
// it, so the Go tests of DoorVariants.Apply cover what the driver runs.
func cmdDoorApply(args []string, in io.Reader, out io.Writer) error {
	fs := newFlags("door-apply")
	file := fs.String("variants", "data/doorbench/variants.json", "door bench variants file")
	seeds := fs.String("seeds", "data/seeds/heldout.d/doorbench.json", "seed register that VARIANT@BLOCK names are checked against (read only when one is used)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("usage: door-apply [-variants FILE] VARIANT[@BLOCK]... < row.json")
	}
	v, err := scenario.LoadDoorVariants(*file)
	if err != nil {
		return err
	}
	for _, a := range fs.Args() {
		if strings.Contains(a, "@") {
			if v.SeedBlocks, err = scenario.LoadDoorSeedBlocks(*seeds); err != nil {
				return err
			}
			break
		}
	}
	var base scenario.Scenario
	if err := json.NewDecoder(in).Decode(&base); err != nil {
		return fmt.Errorf("door-apply: row on stdin: %w", err)
	}
	s, err := v.Apply(base, fs.Args()...)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", " ")
	return enc.Encode(s)
}
