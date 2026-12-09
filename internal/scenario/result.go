package scenario

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// ResultVersion is the result file format.
const ResultVersion = "didle.scenario-result/1"

// Statuses. RED is a failed assertion on observed state; GREEN all passed; PENDING a skeleton; BLOCKED the run could not
// observe or construct what the scenario needs (a missing verb or build, an unobserved fact): never a pass.
const (
	Green   = "GREEN"
	Red     = "RED"
	Pending = "PENDING"
	Blocked = "BLOCKED"
)

// Void (official.go) is a fourth non-pass word: a run of a row with a measured event that never reached it.

// Result is the outcome of one run.
type Result struct {
	Version string `json:"version"`
	Run
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"` // why PENDING or BLOCKED, or the first failed assertion
	// Cause says why a run ended without judging (wall_cap, signal, harness_stop, preflight; official.go); empty otherwise.
	Cause string `json:"cause,omitempty"`
	// Official is set for a certification row (official.go): label, runner verdict, hashes, seed register, host and clock.
	Official *OfficialRecord `json:"official,omitempty"`
	// Leveling is set for a row with budget.stop_on level_at_least (card levelfresh).
	Leveling *LevelingRecord `json:"leveling,omitempty"`
	Asserts  []AssertResult  `json:"asserts,omitempty"`
	// VirtualMin is how many virtual minutes the bot played; BudgetMin the scenario's budget.
	VirtualMin float64 `json:"virtual_min"`
	BudgetMin  float64 `json:"budget_min"`
	WallSec    int     `json:"wall_sec"`
	// Tags are the provenance tags of the setup (CHEATED ...); a CHEATED run is mechanics evidence only.
	Tags []string `json:"tags,omitempty"`
	// Trace is the path of the bot's decision trace (what it chose and why): output for the human, never asserted on.
	Trace string `json:"trace,omitempty"`
	// Taps are the board taps the driver made ("start scroll", "handin read"), in order (trigger.driver board-taps).
	Taps []string `json:"taps,omitempty"`
	// TapsAt is the bot's virtual second of each tap (same order); two runs of one seed should tap at equal values.
	TapsAt []float64 `json:"taps_at,omitempty"`
	State  *State    `json:"state,omitempty"`
	// Digest is the hash of the whole observed state. It is a DRIFT report: the determinism check shows a difference but
	// does not fail on it (gold 700 against 712 with the same verdict is the same run). AssertDigest gates.
	Digest string `json:"digest,omitempty"`
	// AssertDigest is D1 (assertion digest.go): verdict-level facts only; equal verdict and equal D1 are the gate.
	AssertDigest string `json:"assert_digest,omitempty"`
	// Journal is the path of the d2dctl command journal of the bot run (run -journal), for d2ddet compare.
	Journal string `json:"journal,omitempty"`
	// ConfigHash is the short hash of the resolved effective configuration the run started with and ConfigDump the path of
	// that dump (`effcfg --scenario ROW`, docs/process/effective-config.md). Empty when it could not be resolved (a mirror
	// host without release/fork-pins.json); then ConfigDump says why and the run is not comparable by config.
	ConfigHash string `json:"config_hash,omitempty"`
	ConfigDump string `json:"config_dump,omitempty"`
	// Prov records the binaries, host role, load and pace of the run (nil in results written before it existed).
	Prov *Provenance `json:"prov,omitempty"`
	// FromSave, SaveRun and SavePort record the earned save the hero started from (pre.from_save), see LedgerRecord.
	FromSave string `json:"from_save,omitempty"`
	SaveRun  string `json:"save_run,omitempty"`
	// ResumedFrom is `<run>/<split>` of the snapshot the hero resumed from (a corpus entry made by d2splits snapshot or the
	// runner's split capture); empty for a hand-made corpus entry or a fresh hero.
	ResumedFrom string `json:"resumed_from,omitempty"`
	SavePort    string `json:"save_portability,omitempty"`
	// SaveSHA256 and SaveProv are the hash of the staged corpus set and its provenance class (herosave.go).
	SaveSHA256 string `json:"save_sha256,omitempty"`
	SaveProv   string `json:"save_provenance,omitempty"`
	// Gear tier runs: the worn set the runner read at the run start and at the end (slot, code, quality), what each differs from
	// the table by, and whether it matched (nil: not read). Kept in the result so the sentence "wearing the fixed kit" can be checked.
	WornStart   []WornRead `json:"worn_start,omitempty"`
	WornEnd     []WornRead `json:"worn_end,omitempty"`
	WornDiff    []string   `json:"worn_diff,omitempty"`
	WornStartOK *bool      `json:"worn_start_ok,omitempty"`
	WornEndOK   *bool      `json:"worn_end_ok,omitempty"`
	// Basis is what the runner knew for the display label (run labels, runlabel.go); nil on older results.
	Basis *RunBasis `json:"label_basis,omitempty"`
	// Faults says which fault set ran and what it injected (nil: no fault proxy).
	Faults *FaultReport `json:"faults,omitempty"`
}

// FaultReport is the injections of one run: Counts by kind, Log the path of the time-stamped events (JSON lines).
type FaultReport struct {
	Set    string         `json:"set"`
	Counts map[string]int `json:"counts,omitempty"`
	Log    string         `json:"log,omitempty"`
}

// Verdict derives Status and Reason from the assertion results. A failed assertion makes the run RED even when others
// were unobserved; with no failure, any unobserved assertion makes it BLOCKED.
func Verdict(rs []AssertResult) (status, reason string) {
	var unobserved string
	for _, r := range rs {
		if r.Unobserved {
			if unobserved == "" {
				unobserved = r.Got + " (wanted " + r.Want + ")"
			}
			continue
		}
		if !r.OK {
			return Red, fmt.Sprintf("%s: wanted %s, got %s", r.Kind, r.Want, r.Got)
		}
	}
	if unobserved != "" {
		return Blocked, "unobserved: " + unobserved
	}
	return Green, ""
}

// PendingResult is the result row of a skeleton.
func PendingResult(s Scenario) Result {
	return Result{Version: ResultVersion, Run: Run{ID: s.ID}, Status: Pending, Reason: s.PendingReason, BudgetMin: s.Budget.VirtualMin}
}

// Report writes the one-screen text report: one line per run, then the totals.
func Report(w io.Writer, rs []Result) {
	sorted := append([]Result(nil), rs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Key() < sorted[j].Key() })
	counts := map[string]int{}
	fmt.Fprintf(w, "%-8s %-34s %-10s %5s  %-16s %s\n", "STATUS", "SCENARIO", "CLASS/SEED", "VMIN", "LABEL", "DETAIL")
	for _, r := range sorted {
		counts[r.Status]++
		cs := "-"
		if r.Class != "" {
			cs = fmt.Sprintf("%s/%d", short(r.Class), r.Seed)
		}
		detail := r.Reason
		if len(r.Tags) > 0 && r.Tags[0] == "CHEATED" {
			detail += " [CHEATED setup]"
		}
		fmt.Fprintf(w, "%-8s %-34s %-10s %5.1f  %-16s %s\n", r.Status, r.ID, cs, r.VirtualMin, DisplayLabel(r), strings.TrimSpace(detail))
	}
	fmt.Fprintf(w, "\nGREEN %d  RED %d  BLOCKED %d  PENDING %d\n", counts[Green], counts[Red], counts[Blocked], counts[Pending])
	if counts[Void] > 0 {
		fmt.Fprintf(w, "VOID %d (no measured event: rerun the same seed, same code)\n", counts[Void])
	}
}

func short(c string) string {
	if len(c) > 4 {
		return c[:4]
	}
	return c
}

// Gate says whether a result set passes the merge gate: no RED, no BLOCKED and no VOID, and at least one result. PENDING does not
// fail a gate (a skeleton is not yet a promise) but is reported.
func Gate(rs []Result) bool {
	for _, r := range rs {
		if r.Status == Red || r.Status == Blocked || r.Status == Void {
			return false
		}
	}
	return len(rs) > 0
}

// WriteJSON writes the result set.
func WriteJSON(w io.Writer, rs []Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", " ")
	return enc.Encode(struct {
		Version string   `json:"version"`
		Results []Result `json:"results"`
	}{ResultVersion, rs})
}

// LevelingRecord is the measurement of a fresh-to-clvl run (budget.stop_on level_at_least), read from the bot's own log:
// the first minute line at or above Target, the virtual minutes and lockstep ticks of the last pace line before it, and the
// deaths counted on that line. Reached false: the run hit the virtual budget first (censored; MinToTarget then holds the
// last pace line, ClvlEnd the last clvl seen).
type LevelingRecord struct {
	Target      int     `json:"target"`
	Reached     bool    `json:"reached"`
	MinToTarget float64 `json:"min_to_target"` // game minutes: the count of the bot's minute lines up to the one that read the level
	PaceMin     float64 `json:"pace_min"`      // the last pace line before it, game minutes (cross-check; a pace line is 15 to 20 game minutes apart)
	TicksTo     int64   `json:"ticks_to_target"`
	ClvlEnd     int     `json:"clvl_end"`
	Deaths      int     `json:"deaths"`
	// ClvlAtMin is the first virtual minute at which each clvl was seen (key: clvl), for the curve.
	ClvlAtMin map[int]float64 `json:"clvl_at_min,omitempty"`
}
