// Command navinfer measures how often the bot's border inference differs from the engine's own answer (card navbot,
// docs/probes/nav-inference-measurement-2026-12-04.md).
//
//	navinfer collect -engine BIN -data DIR -out DIR -seed N [-levels 1-74]
//	navinfer analyze -in DIR [-json]
//
// collect starts a headless lab d2d (the same flags as tools/probes/gridwhole.py), visits every level with `debug goto`
// (SETUP verbs, a cheated probe on a throwaway character: its numbers are about maps, never about play), lets the bot's
// own d2dworld.World read the level, and records the raw replies of the engine next to the bot's view: the level
// rectangle, the neighbour list, the arrival grid, the grid again after `debug rooms up`, the object presets with their
// built flag, and `debug blocked` on both sides of every cell of the TRUE shared edge of each neighbour. analyze
// compares the two and prints the tables. Stdlib only.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: navinfer collect|analyze ...")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "collect":
		err = collect(os.Args[2:])
	case "analyze":
		err = analyze(os.Args[2:])
	default:
		err = fmt.Errorf("unknown mode %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "navinfer:", err)
		os.Exit(1)
	}
}
