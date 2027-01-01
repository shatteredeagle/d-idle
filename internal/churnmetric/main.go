// Command churnmetric judges G1 town churn offline over stored arm logs (docs/g1-churn-metric.md).
//
//	go run ./internal/churnmetric <arm dir or *.bot.log[.zst]>...
//
// One text line per log: town entries per GAME minute and the count of wasted guard entries.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	// WasteBelt is the belt healing count at the decision from which a guard portal counts as "belt full enough".
	WasteBelt = 8
	// TripWindow bounds where a shop visit still belongs to a guard decision (the visit follows the arrival within about 1 to 2 s, V sample).
	TripWindow = 60 * time.Second
)

// Stats is the result for one log.
type Stats struct {
	GameMin      int // "minute" lines, one per game minute (S: analyst reader uses the same count)
	Entries      int // "town entry" lines
	Guard        int // safety decision, action town-portal, emitter guard
	GuardBelt    int // of those, belt healing >= WasteBelt at the decision
	WastedVisit  int // reading B: GuardBelt and a shop visit in the window with total spent 0
	WastedAny    int // reading A: GuardBelt and total spent 0 in the window, a missing shop line counts as 0
	firstT, last time.Time
}

// PerGameMin is town entries per game minute.
func (s Stats) PerGameMin() float64 {
	if s.GameMin == 0 {
		return 0
	}
	return float64(s.Entries) / float64(s.GameMin)
}

type line struct {
	Time    string `json:"time"`
	Msg     string `json:"msg"`
	Action  string `json:"action"`
	Emitter string `json:"emitter"`
	Heal    int    `json:"heal"`
	Spent   int    `json:"spent"`
}

type pending struct {
	at     time.Time
	belt   bool
	visits int
	spent  int
}

// Scan reads log lines (JSON per line; other lines are skipped).
func Scan(r io.Reader) (Stats, error) {
	var s Stats
	var cur *pending
	flush := func() {
		if cur != nil && cur.belt && cur.spent == 0 {
			s.WastedAny++
			if cur.visits > 0 {
				s.WastedVisit++
			}
		}
		cur = nil
	}
	br := bufio.NewReaderSize(r, 1<<20)
	for {
		b, err := br.ReadBytes('\n')
		if len(b) > 0 && b[0] == '{' {
			var l line
			if json.Unmarshal(b, &l) == nil {
				t, _ := time.Parse(time.RFC3339Nano, l.Time)
				if cur != nil && !t.IsZero() && t.Sub(cur.at) > TripWindow {
					flush()
				}
				if s.firstT.IsZero() {
					s.firstT = t
				}
				s.last = t
				switch l.Msg {
				case "minute":
					s.GameMin++
				case "town entry":
					s.Entries++
				case "safety decision":
					if l.Action == "town-portal" && l.Emitter == "guard" {
						flush()
						s.Guard++
						p := &pending{at: t, belt: l.Heal >= WasteBelt}
						if p.belt {
							s.GuardBelt++
						}
						cur = p
					}
				case "shop: visit":
					if cur != nil {
						cur.visits++
						cur.spent += l.Spent
					}
				}
			}
		}
		if err != nil {
			break
		}
	}
	flush()
	return s, nil
}

func open(path string) (io.ReadCloser, func(), error) {
	if strings.HasSuffix(path, ".zst") {
		c := exec.Command("zstdcat", path)
		out, err := c.StdoutPipe()
		if err != nil {
			return nil, nil, err
		}
		if err := c.Start(); err != nil {
			return nil, nil, err
		}
		return io.NopCloser(out), func() { _ = c.Wait() }, nil
	}
	f, err := os.Open(path)
	return f, func() {}, err
}

// Logs expands a directory into its *.bot.log[.zst] files, one per arm (a plain file is used as is).
func Logs(arg string) ([]string, error) {
	st, err := os.Stat(arg)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return []string{arg}, nil
	}
	var out []string
	err = filepath.WalkDir(arg, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && (strings.HasSuffix(p, ".bot.log") || strings.HasSuffix(p, ".bot.log.zst")) {
			out = append(out, p)
		}
		return err
	})
	sort.Strings(out)
	return out, err
}

// Format is the grep-able output line.
func Format(name string, s Stats) string {
	return fmt.Sprintf("churn arm=%s gmin=%d entries=%d entries_per_gmin=%.2f guard=%d guard_belt%d=%d wasted_visit=%d wasted_any=%d",
		name, s.GameMin, s.Entries, s.PerGameMin(), s.Guard, WasteBelt, s.GuardBelt, s.WastedVisit, s.WastedAny)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: churnmetric <arm dir or bot log>...")
		os.Exit(2)
	}
	rc := 0
	for _, a := range os.Args[1:] {
		logs, err := Logs(a)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			rc = 1
			continue
		}
		for _, p := range logs {
			r, done, err := open(p)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				rc = 1
				continue
			}
			s, _ := Scan(r)
			r.Close()
			done()
			name := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(p), ".zst"), ".bot.log")
			fmt.Println(Format(name, s))
		}
	}
	os.Exit(rc)
}
