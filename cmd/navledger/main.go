// Command navledger measures where level transitions fail (card navledger, docs/probes/nav-ledger-2026-12-07.md).
//
//	navledger ledger [-since YYYY-MM-DD] [-top N] DIR_OR_LOG...   per-transition failure ledger from bot logs
//	navledger walk -in RAW_DIR [-top N]                           offline walk rate over the navinfer raw dumps
//
// ledger reads *.bot.log files (a directory is searched recursively), groups the nav failures of "action failed"
// lines by transition (from area, to area, kind), error class, counts INCIDENTS (consecutive failures of one
// transition in one run collapse to one) and the game minutes each incident cost. It only parses logs; the bot's
// error wrapping (%v at internal/bot/goal.go) is undone here, not in the bot. walk floods the recorded engine grids
// and counts, per transition class, which (entry point, exit) pairs are connected. Stdlib only.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: navledger ledger|walk ...")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "ledger":
		err = ledgerCmd(os.Args[2:])
	case "walk":
		err = walkCmd(os.Args[2:])
	default:
		err = fmt.Errorf("unknown mode %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "navledger:", err)
		os.Exit(1)
	}
}
