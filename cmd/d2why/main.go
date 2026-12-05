// Command d2why reads a bot log (a file, a pipe or a live tail) and says why the hero is not doing what you expect:
// the final state, what is held back with its reasons, a timeline of the held-back events, a per-run game-time profile,
// and with -why NAME the answer to "why is this boss or quest not starting". It works on the decision journal lines
// (docs/journal.md) and, degraded and saying so, on logs that predate them. Read only.
//
//	d2why run.log
//	d2why -why Andariel run.log
//	d2why -attempts run.log     # boss attempts per class and cause
//	d2why -f run.log            # follow: reprint when new lines arrived
//	tail -f run.log | d2why -   # the same through a pipe
//	d2why -fights run.log       # per-fight symptom metrics (idle with hostiles, thrash, interruptions)
//	d2why -detect run.log ...   # trace detectors: waste, idle boss, nested fights, pinned time (docs/probes/trace-detectors-2026-12-05.md)
//	d2why -fights -html fights.html run.log   # a scrubbable fight timeline page (rewritten every few seconds with -f)
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"d2lod-bot/internal/journal"
	"d2lod-bot/internal/questboard"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("d2why", flag.ContinueOnError)
	fs.SetOutput(errw)
	why := fs.String("why", "", "answer `why is NAME (a boss or quest) not starting`")
	attempts := fs.Bool("attempts", false, "print the boss attempts: counts per class and cause (kill, behaviour, power, void)")
	asJSON := fs.Bool("json", false, "print the model as JSON")
	follow := fs.Bool("f", false, "follow the file and reprint every -every when it grew")
	every := fs.Duration("every", 5*time.Second, "with -f: the least time between two prints")
	n := fs.Int("n", 30, "timeline entries to print (with -fights: fights to list)")
	fights := fs.Bool("fights", false, "the fight trace: per-fight symptom metrics from the engage journal lines")
	htmlOut := fs.String("html", "", "with -fights: write the timeline page to `FILE` (self-contained; rewritten on every -f reprint)")
	clip := fs.String("clip", "", "with -fights -html: name of a video clip of the run; the page shows the time to seek to (no video processing)")
	clipOff := fs.Float64("clip-offset", 0, "with -clip: seconds to add to the time since the first log line to get the time in the clip")
	detect := fs.Bool("detect", false, "trace detectors over one or more logs: wasted potions, boss not attacked, casts that hit nothing, loot left, phase time, nested fights and late ticks, pinned time (exit 0 always; -json for the report)")
	hero := fs.String("hero", "", "with -fights: the hero class of a log that predates the engage lines (default: guessed from the file name)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *detect {
		return runDetect(fs.Args(), *asJSON, *n, out, errw)
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(errw, "usage: d2why [-why NAME] [-attempts] [-json] [-f] [-n N] FILE|-")
		return 2
	}
	path := fs.Arg(0)
	var in io.Reader = os.Stdin
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(errw, "d2why:", err)
			return 1
		}
		defer f.Close()
		in = f
	}
	if *fights {
		if *hero == "" {
			*hero = guessHero(path)
		}
		return runFights(fights2{in: in, path: path, follow: *follow, every: *every, n: *n, json: *asJSON, html: *htmlOut, clip: *clip, clipOff: *clipOff, hero: *hero}, out, errw)
	}
	m := journal.NewModel()
	show := func() {
		switch {
		case *asJSON:
			m.Finish()
			e := json.NewEncoder(out)
			e.SetIndent("", "  ")
			_ = e.Encode(struct {
				Model *journal.Model
				Why   *journal.Answer `json:",omitempty"`
			}{m, answer(m, *why)})
		case *attempts:
			m.RenderAttempts(out)
		case *why != "":
			journal.RenderAnswer(out, *answer(m, *why))
		default:
			m.Render(out, journal.Options{Timeline: *n})
		}
	}
	if !*follow {
		if err := feed(m, in); err != nil {
			fmt.Fprintln(errw, "d2why:", err)
			return 1
		}
		show()
		return 0
	}
	// Follow: poll the reader for new lines; a partial last line waits for its newline.
	br := bufio.NewReaderSize(in, 1<<20)
	var pend string
	last := time.Time{}
	dirty := false
	for {
		s, err := br.ReadString('\n')
		pend += s
		if err == nil {
			if l, ok := journal.Parse([]byte(pend)); ok {
				m.Feed(l)
				dirty = true
			}
			pend = ""
			continue
		}
		if dirty && time.Since(last) >= *every {
			fmt.Fprintf(out, "\n---- %s ----\n", time.Now().Format("15:04:05"))
			show()
			last, dirty = time.Now(), false
		}
		if path == "-" {
			show()
			return 0
		}
		time.Sleep(time.Second)
	}
}

func feed(m *journal.Model, r io.Reader) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		if l, ok := journal.Parse(sc.Bytes()); ok {
			m.Feed(l)
		}
	}
	return sc.Err()
}

func answer(m *journal.Model, target string) *journal.Answer {
	if target == "" {
		return nil
	}
	a := m.WhyNot(target, aliases(target))
	return &a
}

// aliases are the quest ids and boss names the board data connects to target, so "Andariel" finds the gate lines that
// only carry the quest id.
func aliases(target string) []string {
	b, err := questboard.Load()
	if err != nil {
		return nil
	}
	t := strings.ToLower(target)
	var out []string
	for _, q := range b.Quests() {
		hit := strings.EqualFold(q.Boss, target) || strings.Contains(strings.ToLower(q.ID), t) || strings.Contains(strings.ToLower(q.Title), t)
		for _, c := range q.Chunks {
			hit = hit || strings.EqualFold(c.Boss, target)
		}
		if hit {
			out = append(out, q.ID)
			if q.Boss != "" {
				out = append(out, q.Boss)
			}
		}
	}
	return out
}

type fights2 struct {
	in         io.Reader
	path, html string
	follow     bool
	every      time.Duration
	n          int
	json       bool
	clip, hero string
	clipOff    float64
}

// guessHero names the class a lab log belongs to from its file name (the loadout runs name it); "" when none is there.
func guessHero(path string) string {
	l := strings.ToLower(path)
	for _, c := range []string{"amazon", "sorceress", "necromancer", "paladin", "barbarian", "druid", "assassin"} {
		if strings.Contains(l, c) {
			return strings.ToUpper(c[:1]) + c[1:]
		}
	}
	return ""
}

func runFights(o fights2, out, errw io.Writer) int {
	fm := journal.NewFightModel()
	fm.Hero = o.hero
	show := func() int {
		fm.Finish()
		switch {
		case o.html != "":
			ref := 0
			if o.follow {
				ref = int((o.every + time.Second - 1) / time.Second)
			}
			var b strings.Builder
			if err := fm.HTML(&b, journal.HTMLOpts{Title: "Fight trace", RefreshSec: ref, Clip: o.clip, ClipOffset: o.clipOff}); err != nil {
				fmt.Fprintln(errw, "d2why:", err)
				return 1
			}
			tmp := o.html + ".tmp"
			if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
				fmt.Fprintln(errw, "d2why:", err)
				return 1
			}
			if err := os.Rename(tmp, o.html); err != nil {
				fmt.Fprintln(errw, "d2why:", err)
				return 1
			}
			fmt.Fprintf(out, "wrote %s (%d fights)\n", o.html, len(fm.Fights))
		case o.json:
			e := json.NewEncoder(out)
			e.SetIndent("", "  ")
			_ = e.Encode(fm)
		default:
			fm.RenderFights(out, o.n)
		}
		return 0
	}
	if !o.follow {
		sc := bufio.NewScanner(o.in)
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		for sc.Scan() {
			if l, ok := journal.Parse(sc.Bytes()); ok {
				fm.Feed(l)
			}
		}
		if err := sc.Err(); err != nil {
			fmt.Fprintln(errw, "d2why:", err)
			return 1
		}
		return show()
	}
	br := bufio.NewReaderSize(o.in, 1<<20)
	var pend string
	var last time.Time
	dirty := false
	for {
		s, err := br.ReadString('\n')
		pend += s
		if err == nil {
			if l, ok := journal.Parse([]byte(pend)); ok {
				fm.Feed(l)
				dirty = true
			}
			pend = ""
			continue
		}
		if dirty && time.Since(last) >= o.every {
			if o.html == "" {
				fmt.Fprintf(out, "\n---- %s ----\n", time.Now().Format("15:04:05"))
			}
			if rc := show(); rc != 0 {
				return rc
			}
			last, dirty = time.Now(), false
		}
		if o.path == "-" {
			return show()
		}
		time.Sleep(time.Second)
	}
}
