package scenario

import (
	"fmt"
	"sort"
	"strings"
)

// PGPageVersion is the format of the board page data (`d2scenario ledger page-json`), read by the ops board's /pg page.
const PGPageVersion = "didle.pg-page/1"

// PGHistory is how many runs a grid cell keeps for the click-through view (design 2026-11-21 section 5.2).
const PGHistory = 30

// PGRun is one run of a cell's history. Flip marks a verdict or D1 change against the previous run of the same seed on
// the same binaries (a flake event, design 2.7); a binary change is not a flip.
type PGRun struct {
	Run     string `json:"run"`
	Seed    int64  `json:"seed"`
	Verdict string `json:"verdict"`
	Reason  string `json:"reason,omitempty"`
	Setup   string `json:"setup"`
	// SetupClass and Integrity answer two separate questions (owner decision 2027-01-01): how the starting state came
	// about, and whether the run kept the rules after the start. See SetupClassOf and IntegrityOf.
	SetupClass string `json:"setup_class"`
	Integrity  string `json:"integrity"`
	D1         string `json:"d1,omitempty"`
	BotCommit  string `json:"bot_commit"`
	BotDirty   bool   `json:"bot_dirty,omitempty"`
	Host       string `json:"host"`
	Event      string `json:"event"`
	Branch     string `json:"branch,omitempty"`
	Started    string `json:"started"`
	Flip       bool   `json:"flip,omitempty"`
}

// PGCell is one scenario and class of the grid: the latest run, the derived stability (rolled up over its seeds), the
// tier, counts, and the last PGHistory runs newest first. Age is left to the page (the data carries no clock).
type PGCell struct {
	Scenario  string `json:"scenario"`
	Class     string `json:"class"`
	Tier      string `json:"tier,omitempty"`
	Stability string `json:"stability"`
	// State is what the page shows: the stability, or PGBlocked when the latest run is BLOCKED (nothing was judged), or
	// PGBroken when that BLOCKED run follows a GREEN one of the same seed (it worked and now cannot even start: an alarm).
	State   string `json:"state"`
	Latest  PGRun  `json:"latest"`
	Runs    int    `json:"runs"`
	Blocked int    `json:"blocked"` // BLOCKED runs among Runs: reported, never stability evidence
	Flips   int    `json:"flips"`
	// MechanicsOnly: the cell has judged runs and every one is mechanics-only (setup class impossible or an integrity
	// failure), so none of them counts toward stable. A generated or unclassified setup never makes a run mechanics-only.
	// BLOCKED runs are not judged and do not decide it.
	MechanicsOnly bool    `json:"mechanics_only,omitempty"`
	History       []PGRun `json:"history"`
}

// Setup classes (owner decision 2027-01-01: CHEATED is split into setup realism and run integrity; a realistic generated
// setup is evidence within the scenario's scope).
const (
	ClassFresh        = "fresh"
	ClassPlayed       = "played"
	ClassGenerated    = "generated"
	ClassImpossible   = "impossible"
	ClassUnclassified = "unclassified"
)

// Run integrity words.
const (
	IntegrityClean   = "clean"   // writes_after_start is 0
	IntegrityFailed  = "failed"  // a gameplay write after the run start
	IntegrityUnknown = "unknown" // the ledger line has no writes count
)

// SetupClassTagPrefix starts the setup tag the scenario side will write once the tag split lands (lab card):
// setup_class=fresh|played|generated|impossible. It wins over the mapping of the old tags.
const SetupClassTagPrefix = "setup_class="

// SetupClassOf maps a ledger line to a setup class, conservatively. Mapping of today's tags (ledger.go SetupTag):
//   - setup_class=<fresh|played|generated|impossible> tag: taken as written (the future tag);
//   - IMPOSSIBLE: impossible;
//   - EARNED (zero setup writes, reached by play): played (a fresh character is the degenerate case, the old tag cannot
//     tell them apart, so the future tag is the only source of "fresh");
//   - SETUP, SETUP-ONLY, SETUP-EQUIPPED (fixed gear tier, ADR 0033), SETUP-GATE (gate profile): generated, a declared
//     setup written before the start;
//   - CHEATED: unclassified (it used to mix realistic generated setups with warped or hand-set states; the tag cannot
//     tell which), as are UNBUILT and anything else.
func SetupClassOf(setup string, tags []string) string {
	for _, t := range tags {
		if v, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(t)), SetupClassTagPrefix); ok {
			switch v {
			case ClassFresh, ClassPlayed, ClassGenerated, ClassImpossible:
				return v
			}
		}
	}
	switch setup {
	case SetupImpossible:
		return ClassImpossible
	case SetupEarned:
		return ClassPlayed
	case SetupSetup, SetupEquipped, SetupGate:
		return ClassGenerated
	}
	return ClassUnclassified
}

// IntegrityOf is the run integrity from the writes-after-start count of the ledger line. A CHEATED, SETUP-EQUIPPED or
// SETUP-GATE line that was demoted because of a write after the start (NewLedgerRecord) carries that count, so it shows
// failed; an old line without the count is unknown, never assumed clean.
func IntegrityOf(writes *int) string {
	switch {
	case writes == nil:
		return IntegrityUnknown
	case *writes > 0:
		return IntegrityFailed
	}
	return IntegrityClean
}

// MechanicsOnlyRun: only an impossible setup or an integrity failure keeps a run from counting toward stable.
func MechanicsOnlyRun(class, integrity string) bool {
	return class == ClassImpossible || integrity == IntegrityFailed
}

// Page states beside the stability words.
const (
	PGBlocked = "blocked"
	PGBroken  = "broken"
)

// BranchShown is the branch filter of the page: "" shows every run, "main" shows runs stamped main and the hand runs
// of agent worktrees (tools/provingground/pgenv.sh stamps them agent/<worktree>; the bot column says what ran), any
// other filter is exact. Before fix6 the main view dropped every hand run and the page stayed empty.
func BranchShown(filter, branch string) bool {
	return filter == "" || branch == filter || filter == "main" && strings.HasPrefix(branch, "agent/")
}

// PGPage is the whole page data for one branch filter ("" all branches).
type PGPage struct {
	Version string `json:"version"`
	Branch  string `json:"branch"`
	// Newest is the start time of the newest run shown (from the ledger, never a clock), so a page that stopped being
	// regenerated shows it.
	Newest string   `json:"newest,omitempty"`
	Cells  []PGCell `json:"cells"`
}

type pgKey struct{ s, c string }

// BuildPGPage derives the page from the ledger, the releases and the tiers. Stability comes from Stability over the
// whole ledger (it is a property of the scenario, not of a branch view); everything else honours the branch filter.
// Deterministic: sorted, no clock.
func BuildPGPage(recs []LedgerRecord, rels []Release, tiers TierFile, branch string) (PGPage, error) {
	keys, err := Stability(recs, rels)
	if err != nil {
		return PGPage{}, err
	}
	stab := map[pgKey]string{}
	for _, k := range keys {
		pk := pgKey{k.Key.Scenario, k.Key.Class}
		stab[pk] = rollUp(stab[pk], k.State)
	}
	ord := make([]LedgerRecord, 0, len(recs))
	for _, r := range recs {
		if BranchShown(branch, r.Branch) {
			ord = append(ord, r)
		}
	}
	sort.SliceStable(ord, func(i, j int) bool { return ord[i].Started < ord[j].Started })
	cells := map[pgKey]*PGCell{}
	prev := map[StabilityKey]LedgerRecord{}
	broken := map[pgKey]bool{}
	judged := map[pgKey]int{}
	mechOnly := map[pgKey]int{}
	newest := ""
	for _, r := range ord {
		if r.Started > newest {
			newest = r.Started
		}
		pk := pgKey{r.Scenario, r.Class}
		c := cells[pk]
		if c == nil {
			c = &PGCell{Scenario: r.Scenario, Class: r.Class, Tier: tiers.Tiers[r.Scenario].Tier}
			cells[pk] = c
		}
		run := PGRun{Run: r.Run, Seed: r.Seed, Verdict: r.Verdict, Reason: r.Reason, Setup: r.Setup, SetupClass: SetupClassOf(r.Setup, r.SetupTags), Integrity: IntegrityOf(r.WritesN), D1: r.D1, BotCommit: r.BotCommit,
			BotDirty: r.BotDirty, Host: r.Host, Event: r.Event, Branch: r.Branch, Started: r.Started}
		sk := StabilityKey{r.Scenario, r.Class, r.Seed}
		if p, ok := prev[sk]; ok && counted(p) && counted(r) && sameBot(p, r) && p.D2DSHA256 == r.D2DSHA256 &&
			(p.Verdict != r.Verdict || p.D1 != r.D1) {
			run.Flip = true
			c.Flips++
		}
		if counted(r) {
			prev[sk] = r
		}
		if r.Verdict != Blocked {
			judged[pk]++
			if MechanicsOnlyRun(run.SetupClass, run.Integrity) {
				mechOnly[pk]++
			}
		}
		if r.Verdict == Blocked {
			c.Blocked++
			broken[pk] = prev[sk].Verdict == Green
		}
		c.Runs++
		c.Latest = run
		c.History = append(c.History, run)
	}
	page := PGPage{Version: PGPageVersion, Branch: branch, Newest: newest, Cells: make([]PGCell, 0, len(cells))}
	for pk, c := range cells {
		c.Stability = stab[pk]
		c.MechanicsOnly = judged[pk] > 0 && judged[pk] == mechOnly[pk]
		if c.Stability == "" {
			c.Stability = StabilityCandidate
		}
		switch {
		case c.Latest.Verdict != Blocked:
			c.State = c.Stability
		case broken[pk]:
			c.State = PGBroken
		default:
			c.State = PGBlocked
		}
		h := c.History
		if len(h) > PGHistory {
			h = h[len(h)-PGHistory:]
		}
		c.History = make([]PGRun, len(h))
		for i := range h {
			c.History[i] = h[len(h)-1-i]
		}
		page.Cells = append(page.Cells, *c)
	}
	sort.Slice(page.Cells, func(i, j int) bool {
		a, b := page.Cells[i], page.Cells[j]
		if a.Scenario != b.Scenario {
			return a.Scenario < b.Scenario
		}
		return a.Class < b.Class
	})
	return page, nil
}

// rollUp folds one seed's state into a cell's: quarantined wins, stable only when every seed is stable.
func rollUp(cur, next string) string {
	switch {
	case cur == StabilityQuarantined || next == StabilityQuarantined:
		return StabilityQuarantined
	case cur == "":
		return next
	case cur == StabilityStable && next == StabilityStable:
		return StabilityStable
	}
	return StabilityCandidate
}

// ReleaseView is the release view of the page: only EARNED and SETUP runs on one bot commit (a prefix match, so a short
// hash works), the latest per scenario, class and seed, sorted. CHEATED and IMPOSSIBLE runs never speak for a release.
func ReleaseView(recs []LedgerRecord, commit string) []LedgerRecord {
	if commit == "" {
		return nil
	}
	last := map[StabilityKey]LedgerRecord{}
	for _, r := range recs {
		if r.BotDirty || r.BotCommit == "" || !strings.HasPrefix(r.BotCommit, commit) && !strings.HasPrefix(commit, r.BotCommit) {
			continue
		}
		if r.Setup != SetupEarned && r.Setup != SetupSetup {
			continue
		}
		k := StabilityKey{r.Scenario, r.Class, r.Seed}
		if p, ok := last[k]; !ok || r.Started >= p.Started {
			last[k] = r
		}
	}
	out := make([]LedgerRecord, 0, len(last))
	for _, r := range last {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return StabilityKey{out[i].Scenario, out[i].Class, out[i].Seed}.String() < StabilityKey{out[j].Scenario, out[j].Class, out[j].Seed}.String()
	})
	return out
}

// PGStatusDoc renders docs/process/proving-ground-status.md from the page data: one row per scenario and class with
// tier, stability, latest verdict and run id. Deterministic, so regenerating from an unchanged ledger changes nothing.
func PGStatusDoc(p PGPage) string {
	var b strings.Builder
	b.WriteString("# Proving Ground status (generated)\n\n")
	b.WriteString("> status: GENERATED by `tools/provingground/status_doc.sh` from the results ledger (board host) and the stability rules; never edit by hand. Probe docs keep findings and cite run ids; the verdicts live here (the board serves no /pg page yet; its data is `d2scenario ledger page-json`).\n\n")
	switch p.Branch {
	case "":
		b.WriteString("Branch filter: all branches.\n\n")
	case "main":
		b.WriteString("Branch filter: `main`, with the hand runs stamped `agent/*` (the `bot` and `branch` columns say what ran).\n\n")
	default:
		fmt.Fprintf(&b, "Branch filter: `%s`.\n\n", p.Branch)
	}
	nBlocked, nBroken, nMech := 0, 0, 0
	classes := map[string]int{}
	for _, c := range p.Cells {
		if c.MechanicsOnly {
			nMech++
		}
		classes[c.Latest.SetupClass]++
		switch c.State {
		case PGBroken:
			nBroken++
			nBlocked++
		case PGBlocked:
			nBlocked++
		}
	}
	fmt.Fprintf(&b, "BLOCKED now: %d of %d rows (%d `broken`: GREEN before, now not even started).\n\n", nBlocked, len(p.Cells), nBroken)
	if p.Newest != "" {
		fmt.Fprintf(&b, "Newest run in this view: %s (from the ledger; if this date is old, the ledger or the regeneration stopped, see docs/process/pg-ledger-ops.md).\n\n", strings.SplitN(p.Newest, "T", 2)[0])
	}
	fmt.Fprintf(&b, "Setup class of the latest run per row: fresh %d, played %d, generated %d, impossible %d, unclassified %d. Mechanics-only rows: %d of %d (every judged run is `impossible` or has an integrity failure).\n\n",
		classes[ClassFresh], classes[ClassPlayed], classes[ClassGenerated], classes[ClassImpossible], classes[ClassUnclassified], nMech, len(p.Cells))
	b.WriteString("Only a `stable` scenario with a tier other than `none` may gate. `state` is the stability, or `blocked` when the latest run is BLOCKED (not judged), or `broken` when that run follows a GREEN one of the same seed. BLOCKED runs are counted in `blocked` and are never stability evidence. The streak of the stability rule keys on the bot binary hash and the d2d hash, not on the commit. `setup class` (how the start came about: fresh, played, generated, impossible, or unclassified when the ledger tag cannot tell; mapping in docs/process/pg-ledger-ops.md) and `integrity` (clean, failed = a gameplay write after the run start, unknown = the line has no count) are separate. A generated setup is evidence within the scenario scope and counts toward stable; only `impossible` or a failed integrity makes a run mechanics-only. The raw ledger tag stays in `setup`. SETUP-EQUIPPED rows (the fixed gear tier of ADR 0033, `gear_tier=` in the setup tags) are reported as \"kills X wearing the fixed <class>/T<n> kit (setup-equipped)\", never as uncheated, and never speak for a release. `flips` counts same-binary verdict or assertion-digest changes of one seed (flake events).\n\n")
	b.WriteString("| scenario | class | tier | state | stability | verdict | setup | setup class | integrity | runs | blocked | flips | D1 | bot | branch | host | latest run |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, c := range p.Cells {
		r := c.Latest
		bot := r.BotCommit
		if r.BotDirty {
			bot += "+dirty"
		}
		tier := c.Tier
		if tier == "" {
			tier = "?"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s | %s | %d | %d | %d | %s | %s | %s | %s | %s |\n", c.Scenario, c.Class, tier, c.State, c.Stability,
			r.Verdict, r.Setup, r.SetupClass, r.Integrity, c.Runs, c.Blocked, c.Flips, r.D1, bot, r.Branch, r.Host, r.Run)
	}
	if len(p.Cells) == 0 {
		b.WriteString("| (no runs recorded) | | | | | | | | | | | | | | | | |\n")
	}
	return b.String()
}

// ReleaseEarned is the release rule of ADR 0027 item 8: at least one EARNED act run (a T4 run, GREEN, zero writes after
// the start) on the release commit. It returns those runs; the error says what is missing. CHEATED and IMPOSSIBLE runs
// never count and never appear in ReleaseView, so they stay out of the release notes by construction.
func ReleaseEarned(recs []LedgerRecord, commit string) ([]LedgerRecord, error) {
	var out []LedgerRecord
	for _, r := range ReleaseView(recs, commit) {
		if r.Setup == SetupEarned && r.Tier == TierT4 && r.Verdict == Green && r.WritesN != nil && *r.WritesN == 0 {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("release %s: no EARNED act run (tier T4, GREEN, writes after start 0) in the ledger", commit)
	}
	return out, nil
}
