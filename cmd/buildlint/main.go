// Command buildlint prints every build-rule violation of the plan tables (internal/buildlint) and marks those on the
// allowlist.
//
//	go run ./cmd/buildlint [--class sorceress] [--all]   --all also lists allowlisted entries (default: all, see below)
//	go run ./cmd/buildlint --json                        the allowlist skeleton for the current findings
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"d2lod-bot/internal/buildlint"
)

func main() {
	class := flag.String("class", "", "only this class")
	asJSON := flag.Bool("json", false, "print allowlist entries (reason and card to be filled) for all violations")
	newOnly := flag.Bool("new", false, "hide allowlisted violations")
	flag.Parse()
	vs, err := buildlint.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	allow, err := buildlint.LoadAllow()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fresh, stale := buildlint.Filter(vs, allow)
	isNew := map[string]bool{}
	for _, v := range fresh {
		isNew[v.Build+"|"+v.Rule+"|"+v.Key] = true
	}
	if *asJSON {
		var es []buildlint.Allow
		for _, v := range vs {
			es = append(es, buildlint.Allow{Build: v.Build, Rule: v.Rule, Key: v.Key})
		}
		b, _ := json.MarshalIndent(map[string]any{"entries": es}, "", " ")
		fmt.Println(string(b))
		return
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "STATE\tCLASS\tBUILD\tLEVEL\tRULE\tDETAIL")
	n := 0
	perClass := map[string]int{}
	for _, v := range vs {
		if *class != "" && !strings.EqualFold(v.Class, *class) {
			continue
		}
		st := "allowed"
		if isNew[v.Build+"|"+v.Rule+"|"+v.Key] {
			st = "NEW"
		} else if *newOnly {
			continue
		}
		n++
		perClass[v.Class]++
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%s\n", st, v.Class, v.Build, v.Level, v.Rule, v.Detail)
	}
	w.Flush()
	fmt.Printf("%d violations (%d new, %d allowlisted), per class: %v\n", n, len(fresh), len(vs)-len(fresh), perClass)
	for _, a := range stale {
		fmt.Printf("STALE allowlist entry (fixed, remove it): %s %s %s\n", a.Build, a.Rule, a.Key)
	}
	if len(fresh) > 0 || len(stale) > 0 {
		os.Exit(1)
	}
}
