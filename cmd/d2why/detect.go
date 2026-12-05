package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"d2lod-bot/internal/tracedetect"
)

// runDetect prints the trace-detector report of the given logs (summed when there are several). It exits 0 whatever it
// finds; only an unreadable file is an error.
func runDetect(paths []string, asJSON bool, n int, out, errw io.Writer) int {
	if len(paths) == 0 {
		fmt.Fprintln(errw, "usage: d2why -detect [-json] FILE...")
		return 2
	}
	var reps []tracedetect.Report
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			fmt.Fprintln(errw, "d2why:", err)
			return 1
		}
		r, err := tracedetect.Analyze(f, tracedetect.Default())
		f.Close()
		if err != nil {
			fmt.Fprintln(errw, "d2why:", err)
			return 1
		}
		reps = append(reps, r)
	}
	m := tracedetect.Merge(reps)
	if asJSON {
		e := json.NewEncoder(out)
		e.SetIndent("", "  ")
		_ = e.Encode(m)
		return 0
	}
	tracedetect.Render(out, m, n)
	return 0
}
