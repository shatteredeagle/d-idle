package sweep

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"d2lod-bot/internal/scenario"
)

// DeathLoopMin is how many deaths make a run a death loop. A kill of the boss is the goal, deaths do not matter (memory
// d2-solid-build-definition), so a few deaths on the way never fail a run; only a run that kept dying and did not get there does.
const DeathLoopMin = 5

// Patterns of the bot's own log lines (V from the bot logs of the nav sweeps 2026-12-03 and 2026-12-04; each is a regexp on
// the `err` of an `action failed` line, the reason of a `quest board: ...parked` line, or a message).
var (
	// navRe: a navigation error. `cause=cut_off`, `no_path`, `no exit to that level`, `gate ... not reachable`, `walking out did not change`.
	navRe = regexp.MustCompile(`no exit to that level|not reachable|cause=cut_off|no_path|nav: no usable|walking out did not change|could not reach the gate|nav: timeout|no path`)
	// gateRe: a park by a gate (readiness, danger, kit) rather than by a bug.
	gateRe = regexp.MustCompile(`not ready|danger|readiness|antidote|life gate|potion gate|kit|needs_attention: quest\.[a-z_]+/[a-z_-]+: not ready`)
	// questRe: a quest-layer failure (a hand-in, a hold, a step that never finished).
	questRe = regexp.MustCompile(`hand-?in|did not change after the pick|does not read as finished|hold refused|reward|step stalled|stalled step|gave up after`)
	// bugRe: the strong quest-bug words; a park that carries one is a bug even if it also names a gate.
	bugRe = regexp.MustCompile(`hand-?in|did not change after the pick|does not read as finished|hold refused|step stalled`)
)

// Input is everything the classifier needs about one finished run.
type Input struct {
	Segment     string
	Class       string
	Seed        int64
	GoalPattern string  // the log line that says the goal was met ("" when only the final state proves it)
	StartBy     string  // tap or auto
	BudgetMin   float64 // the segment's virtual-minute budget
	Result      *scenario.Result
	Log         io.Reader // the bot log (JSON lines), nil when there is none
	GoalStop    bool      // the sweep runner stopped the run itself because the goal line appeared
	Harness     string    // the sweep runner's own reason when it could not run or read the run (no result written, wall cap)
	DumpFiles   []string  // nav dumps the run wrote (D2BOT_NAV_DUMP)
}

// Outcome is the classified result of one run: the unit the trend and the report count.
type Outcome struct {
	Segment    string   `json:"segment"`
	Class      string   `json:"class"`
	Seed       int64    `json:"seed"`
	Result     string   `json:"result"` // done, nav, quest, park, death_loop, timeout, harness (the Cls* constants)
	Detail     string   `json:"detail,omitempty"`
	VirtualMin float64  `json:"virtual_min"`
	WallSec    int      `json:"wall_sec"`
	Status     string   `json:"status,omitempty"` // the scenario runner's own status
	Deaths     int      `json:"deaths"`
	NavMaps    int      `json:"nav_maps"`
	Areas      []string `json:"areas,omitempty"` // distinct `Entered` areas in order of first entry
	Dumps      []string `json:"dumps,omitempty"`
	Log        string   `json:"log,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

type logRec struct {
	msg, level, text string
	kv               map[string]any
}

// LineText turns one bot log line (slog JSON) into the `<msg> k=v ...` text the log_line assertions match (attributes sorted).
func LineText(l []byte) (text string, ok bool) {
	rec, ok := parseLine(l)
	return rec.text, ok
}

func parseLine(l []byte) (logRec, bool) {
	if len(l) == 0 || l[0] != '{' {
		return logRec{}, false
	}
	var m map[string]any
	if json.Unmarshal(l, &m) != nil {
		return logRec{}, false
	}
	msg, _ := m["msg"].(string)
	if msg == "" {
		return logRec{}, false
	}
	lv, _ := m["level"].(string)
	keys := make([]string, 0, len(m))
	for k := range m {
		if k != "msg" && k != "time" && k != "level" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	text := msg
	for _, k := range keys {
		text += fmt.Sprintf(" %s=%v", k, m[k])
	}
	return logRec{msg: msg, level: lv, text: text, kv: m}, true
}

func readLog(r io.Reader) []logRec {
	var out []logRec
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for sc.Scan() {
		if rec, ok := parseLine(sc.Bytes()); ok {
			out = append(out, rec)
		}
	}
	return out
}

func str(m map[string]any, k string) string {
	v, _ := m[k].(string)
	return v
}

// Classify reads one finished run and says why it did or did not reach its goal. The goal line wins over everything: a run
// that logged it is done even when the runner's own verdict is BLOCKED because the sweep stopped it there. A harness problem
// (the lab, the slot, no result) is VOID, never a failure of the bot.
func Classify(in Input) Outcome {
	o := Outcome{Segment: in.Segment, Class: in.Class, Seed: in.Seed, Dumps: in.DumpFiles}
	if r := in.Result; r != nil {
		o.Status, o.VirtualMin, o.WallSec, o.Tags = r.Status, r.VirtualMin, r.WallSec, r.Tags
		o.Log = r.Trace
	}
	var recs []logRec
	if in.Log != nil {
		recs = readLog(in.Log)
	}
	var goal *regexp.Regexp
	if in.GoalPattern != "" {
		goal = regexp.MustCompile(in.GoalPattern)
	}
	var (
		goalSeen                      bool
		firstFail, parkWhy, questFail string
		navFail                       string
		started, heldBack, deathEscs  int
		seenArea                      = map[string]bool{}
		anyParkLine                   bool
	)
	for _, r := range recs {
		if goal != nil && goal.MatchString(r.text) {
			goalSeen = true
		}
		switch {
		case strings.HasPrefix(r.msg, "Entered "):
			a := strings.TrimPrefix(r.msg, "Entered ")
			if !seenArea[a] {
				seenArea[a] = true
				o.Areas = append(o.Areas, a)
			}
		case r.msg == "nav: failure map written":
			o.NavMaps++
		case r.msg == "action failed":
			e := str(r.kv, "err")
			if firstFail == "" {
				firstFail = str(r.kv, "what") + ": " + e
			}
			if navFail == "" && navRe.MatchString(e) {
				navFail = e
			}
			if questFail == "" && questRe.MatchString(e) && !navRe.MatchString(e) {
				questFail = e
			}
		case strings.HasPrefix(r.msg, "quest board: parked") || strings.Contains(r.msg, " parked: "):
			anyParkLine = true
			why := r.msg
			if i := strings.Index(why, "parked: "); i >= 0 {
				why = why[i+len("parked: "):]
			}
			if parkWhy == "" || navRe.MatchString(why) {
				parkWhy = why
			}
			if navFail == "" && navRe.MatchString(why) {
				navFail = why
			}
		case r.msg == "quest auto-start held back":
			heldBack++
		case strings.HasPrefix(r.msg, "quest board: starting chunk") || strings.HasSuffix(r.msg, "started by itself"):
			started++
		case strings.HasPrefix(r.msg, "death overlay: pressed Esc"):
			deathEscs++
		}
	}
	o.Deaths = deathEscs
	switch {
	case goalSeen || in.GoalStop:
		o.Result = ClsDone
		o.Detail = "goal line seen"
		if in.GoalStop && !goalSeen {
			o.Detail = "stopped on the goal by the sweep runner"
		}
		return o
	case in.Harness != "":
		o.Result, o.Detail = ClsHarness, in.Harness
		return o
	case in.Result == nil:
		o.Result, o.Detail = ClsHarness, "no result file"
		return o
	case in.Result.Status == scenario.Green:
		o.Result, o.Detail = ClsDone, "assertions green"
		return o
	case in.Result.Status == scenario.Blocked:
		o.Result, o.Detail = ClsHarness, "runner BLOCKED: "+in.Result.Reason
		return o
	}
	// RED (or a status the runner added): find the cause in the bot log
	switch {
	case deathEscs >= DeathLoopMin:
		o.Result, o.Detail = ClsDeathLoop, fmt.Sprintf("%d deaths and the goal was not reached", deathEscs)
	case navFail != "":
		o.Result, o.Detail = ClsNav, cut(navFail)
	case parkWhy != "" && gateRe.MatchString(parkWhy) && !bugRe.MatchString(parkWhy):
		o.Result, o.Detail = ClsPark, cut(parkWhy)
	case parkWhy != "":
		o.Result, o.Detail = ClsQuest, cut(parkWhy)
	case questFail != "":
		o.Result, o.Detail = ClsQuest, cut(questFail)
	case in.StartBy == "auto" && started == 0 && !anyParkLine:
		o.Result = ClsQuest
		o.Detail = "the board never started the chunk by itself"
		if heldBack > 0 {
			o.Detail += fmt.Sprintf(" (auto-start held back %d times)", heldBack)
		}
	case in.StartBy == "tap" && len(in.Result.Taps) == 0:
		o.Result, o.Detail = ClsQuest, "no tap was made (the board never offered the chunk)"
	case in.BudgetMin > 0 && o.VirtualMin >= 0.9*in.BudgetMin:
		o.Result = ClsTimeout
		o.Detail = "budget used up with no failure line"
		if firstFail != "" {
			o.Detail += "; first failure: " + cut(firstFail)
		}
	default:
		o.Result = ClsTimeout
		o.Detail = fmt.Sprintf("ended at %.0f of %.0f virtual minutes with no cause in the log (U)", o.VirtualMin, in.BudgetMin)
	}
	return o
}

func cut(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}
