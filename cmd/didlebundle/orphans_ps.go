package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The ps-based orphan scan, for systems with no /proc (macOS). It lives in an untagged file so the parsing is tested
// on every OS; only orphans_darwin.go runs ps. Same identity rule as orphans_linux.go: program name, a file inside
// the bundle folder, DIDLE_DATA equal to this data folder, and a start time that is compared again before each signal.

// psListArgs lists pid, start time and executable path of every process of the user: `ps -axww -o pid=,lstart=,comm=`.
// macOS prints the full path in comm (V ps(1) of macOS from its manual; U not run on a Mac).
var psListArgs = []string{"-axww", "-o", "pid=,lstart=,comm="}

// psEnvArgs lists pid and the command line followed by the environment (BSD ps -E, readable for own processes only,
// which is the set we may signal).
var psEnvArgs = []string{"-axwwE", "-o", "pid=,command="}

type psRow struct {
	PID   int
	Start uint64
	Exe   string
}

// splitFields cuts n whitespace separated words off the front of s and returns them with the rest untouched (a path
// with spaces keeps them).
func splitFields(s string, n int) ([]string, string) {
	var out []string
	s = strings.TrimLeft(s, " \t")
	for len(out) < n {
		i := strings.IndexAny(s, " \t")
		if i < 0 {
			return nil, ""
		}
		out = append(out, s[:i])
		s = strings.TrimLeft(s[i:], " \t")
	}
	return out, s
}

// parsePsList reads the output of psListArgs. Lines it cannot read are skipped. lstart is "Thu Dec  3 10:00:00 2026".
func parsePsList(out string, loc *time.Location) []psRow {
	var rows []psRow
	for _, ln := range strings.Split(out, "\n") {
		f, rest := splitFields(ln, 6)
		if f == nil || rest == "" {
			continue
		}
		pid, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		t, err := time.ParseInLocation("Mon Jan 2 15:04:05 2006", strings.Join(f[1:], " "), loc)
		if err != nil {
			continue
		}
		rows = append(rows, psRow{PID: pid, Start: uint64(t.Unix()), Exe: strings.TrimSpace(rest)})
	}
	return rows
}

// parsePsEnv maps pid to the command-plus-environment text of psEnvArgs.
func parsePsEnv(out string) map[int]string {
	m := map[int]string{}
	for _, ln := range strings.Split(out, "\n") {
		f, rest := splitFields(ln, 1)
		if f == nil {
			continue
		}
		if pid, err := strconv.Atoi(f[0]); err == nil {
			m[pid] = rest
		}
	}
	return m
}

// hasDataEnv reports whether the text of a ps -E line holds DIDLE_DATA=<dataDir> as a whole variable at its start
// (a following word may belong to a path with spaces, so only the start and the end of the value are checked).
func hasDataEnv(line, dataDir string) bool {
	want := "DIDLE_DATA=" + filepath.Clean(dataDir)
	for i := 0; ; {
		j := strings.Index(line[i:], want)
		if j < 0 {
			return false
		}
		j += i
		end := j + len(want)
		if (j == 0 || line[j-1] == ' ') && (end == len(line) || line[end] == ' ') {
			return true
		}
		i = j + 1
	}
}

// bundleProcsFromPS joins the two listings into the launcher's own processes.
func bundleProcsFromPS(rows []psRow, envs map[int]string, dataDir, root string, self int) []procInfo {
	var out []procInfo
	for _, r := range rows {
		name := filepath.Base(r.Exe)
		if r.PID == self || !insideRoot(r.Exe, root) || (name != "d2bot" && name != "d2dview" && name != "d2d") {
			continue
		}
		if !hasDataEnv(envs[r.PID], dataDir) {
			continue
		}
		out = append(out, procInfo{PID: r.PID, Name: name, Start: r.Start})
	}
	return out
}

// insideRoot reports whether exe lies below the bundle folder. root is resolved through symlinks (the launcher may
// have been started through one); /proc/<pid>/exe already is.
func insideRoot(exe, root string) bool {
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(exe))
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
