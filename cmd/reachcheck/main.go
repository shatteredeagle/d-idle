// Command reachcheck prints, for every build table, where each declared life floor is first met against where the plan
// wants it (internal/reach). Exit 1 when a floor is not reached; UNKNOWN lines are printed and do not fail the exit.
package main

import (
	"flag"
	"fmt"
	"os"

	"d2lod-bot/internal/reach"
)

func main() {
	keys := flag.Bool("keys", false, "print only the table|source key of each FAIL (the format of internal/reach/known_flags.txt)")
	gen := flag.String("gen-charstats", "", "print internal/reach/charstats.json regenerated from this extracted charstats.txt (tsv) and exit")
	flag.Parse()
	if *gen != "" {
		out, err := reach.GenerateCharstats(*gen)
		if err != nil {
			fmt.Fprintln(os.Stderr, "reachcheck:", err)
			os.Exit(2)
		}
		os.Stdout.Write(out)
		return
	}
	rs, err := reach.CheckAll()
	if err != nil {
		fmt.Fprintln(os.Stderr, "reachcheck:", err)
		os.Exit(2)
	}
	bad := 0
	for _, r := range rs {
		if *keys {
			if r.Status == reach.Fail {
				fmt.Println(r.Key())
			}
			continue
		}
		fmt.Println(r.Line())
		if r.Status == reach.Fail {
			bad++
		}
	}
	if bad > 0 && !*keys {
		fmt.Fprintf(os.Stderr, "reachcheck: %d floor(s) not reached\n", bad)
		os.Exit(1)
	}
}
