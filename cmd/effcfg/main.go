// Command effcfg prints the EFFECTIVE configuration of a run as one JSON with a short hash, and asserts it against
// release/features.json (docs/process/effective-config.md).
//
//	go run ./cmd/effcfg --app                      the packaged app (ladder preset, overlay on)
//	go run ./cmd/effcfg --app --state DIR          also layer DIR/tuning.json (source "dashboard") over the preset
//	go run ./cmd/effcfg --lab                      the Proving Ground default
//	go run ./cmd/effcfg --scenario ROW [--class C] one scenario row
//	go run ./cmd/effcfg --app --check              also assert release/features.json (exit 1 on a miss)
//	go run ./cmd/effcfg --app --check --caps a,b   also compare the engine's `caps` with what the features need
//	go run ./cmd/effcfg --digest [--short]         digest of the shipped closure (code and data), report-only; not part of the config hash
//	go run ./cmd/effcfg --digest-diff A B          shipped paths that differ between two commits
//
// No game, no network. Exit 0 = ok, 1 = a check failed, 2 = bad usage or unreadable input.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"d2lod-bot/internal/effcfg"
	"d2lod-bot/internal/scenario"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr *os.File) int {
	fs := flag.NewFlagSet("effcfg", flag.ContinueOnError)
	fs.SetOutput(stderr)
	app := fs.Bool("app", false, "resolve the packaged app")
	lab := fs.Bool("lab", false, "resolve the Proving Ground default")
	row := fs.String("scenario", "", "resolve this scenario row id")
	class := fs.String("class", "", "class name for a scenario row (default Sorceress)")
	repo := fs.String("repo", ".", "repository root")
	state := fs.String("state", "", "instance state dir whose tuning.json (dashboard edits) is layered last, as the bot does")
	cfgFile := fs.String("config", "", "bot config JSON whose tuning is layered last")
	check := fs.Bool("check", false, "assert release/features.json against the app config (needs --app)")
	caps := fs.String("caps", "", "with --check: the engine's capability names, comma separated (from its `caps` reply)")
	digest := fs.Bool("digest", false, "print the shipped-closure digest and manifest (docs/process/ship-digest.md)")
	short := fs.Bool("short", false, "with --digest: print only the combined digest")
	diff := fs.Bool("digest-diff", false, "list shipped paths that differ between the two commits given as arguments")
	out := fs.String("out", "", "also write the JSON to this file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *diff {
		return runDigestDiff(fs.Args(), *repo, stdout, stderr)
	}
	if *digest {
		files, err := effcfg.ShipManifest(*repo)
		if err != nil {
			fmt.Fprintln(stderr, "effcfg:", err)
			return 2
		}
		d := effcfg.DigestOf(files)
		if *short {
			fmt.Fprintln(stdout, d.Ship)
			return 0
		}
		b, _ := json.MarshalIndent(d, "", "  ")
		fmt.Fprintln(stdout, string(b))
		return 0
	}
	in := effcfg.Input{Repo: *repo, Class: *class, ConfigFile: *cfgFile, StateDir: *state}
	switch {
	case *app && !*lab && *row == "":
		in.Mode = effcfg.ModeApp
	case *lab && !*app && *row == "":
		in.Mode = effcfg.ModeLab
	case *row != "" && !*app && !*lab:
		in.Mode, in.Row = effcfg.ModeScenario, *row
		scs, err := scenario.LoadDir(filepath.Join(*repo, "tools", "provingground", "scenarios"))
		if err != nil {
			fmt.Fprintln(stderr, "effcfg:", err)
			return 2
		}
		in.Scenarios = scs
	default:
		fmt.Fprintln(stderr, "effcfg: choose exactly one of --app, --lab, --scenario ROW")
		return 2
	}
	c, err := effcfg.Resolve(in)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	fmt.Fprintln(stdout, string(b))
	if *out != "" {
		if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
			fmt.Fprintln(stderr, "effcfg:", err)
			return 2
		}
	}
	if !*check {
		return 0
	}
	f, err := effcfg.LoadFeatures(filepath.Join(*repo, "release", "features.json"))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	bad := f.Check(c)
	if *caps != "" {
		bad = append(bad, f.CheckCaps(strings.Split(*caps, ","))...)
	}
	for _, m := range bad {
		fmt.Fprintln(stderr, "FAIL", m)
	}
	if len(bad) > 0 {
		return 1
	}
	fmt.Fprintf(stderr, "effcfg: %d features and %d off items hold (config %s)\n", len(f.Features), len(f.Off), c.Hash)
	return 0
}

// runDigestDiff exports both commits with git archive into temp dirs and compares their shipped manifests.
func runDigestDiff(args []string, repo string, stdout, stderr *os.File) int {
	if len(args) != 2 {
		fmt.Fprintln(stderr, "effcfg: --digest-diff needs two commits")
		return 2
	}
	var ms [2][]effcfg.ShipFile
	for i, rev := range args {
		dir, err := os.MkdirTemp("", "shipdigest-")
		if err != nil {
			fmt.Fprintln(stderr, "effcfg:", err)
			return 2
		}
		defer os.RemoveAll(dir)
		cmd := exec.Command("sh", "-c", `git -C "$1" archive "$2" | tar -x -C "$3"`, "sh", repo, rev, dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprintf(stderr, "effcfg: export %s: %v\n%s", rev, err, out)
			return 2
		}
		if ms[i], err = effcfg.ShipManifest(dir); err != nil {
			fmt.Fprintf(stderr, "effcfg: %s: %v\n", rev, err)
			return 2
		}
	}
	for _, l := range effcfg.ShipDiff(ms[0], ms[1]) {
		fmt.Fprintln(stdout, l)
	}
	return 0
}
