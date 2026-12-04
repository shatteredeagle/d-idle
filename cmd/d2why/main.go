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
	n := fs.Int("n", 30, "timeline entries to print")
	if err := fs.Parse(args); err != nil {
		return 2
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
