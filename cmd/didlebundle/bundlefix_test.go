package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// countReader is a fake terminal: it counts how often the launcher tried to read an answer.
type countReader struct{ reads int }

func (c *countReader) Read([]byte) (int, error) { c.reads++; return 0, fmt.Errorf("EOF") }

// A terminal with no hero set: --check and --dry-run must say what is missing and never read stdin.
func TestCheckDryRunNeverPrompt(t *testing.T) {
	for _, flag := range []string{"--check", "--dry-run"} {
		d, fr, out, errb, _ := setupMachine(t)
		in := &countReader{}
		d.Stdin, d.Interactive = in, true
		if rc := run(context.Background(), []string{flag}, d); rc != exitSetup {
			t.Errorf("%s: rc %d, want %d", flag, rc, exitSetup)
		}
		if in.reads != 0 || strings.Contains(out.String(), "Hero name") || strings.Contains(out.String(), "Classes") {
			t.Errorf("%s prompted: reads %d out %q", flag, in.reads, out)
		}
		e := errb.String()
		wantLines := 2 // --check validates the folder only: no hero sentence
		if flag == "--check" {
			wantLines = 1
		}
		if !strings.Contains(e, "missing: the game folder") || strings.Contains(e, "missing: the hero name") != (flag != "--check") || strings.Count(e, "\n") != wantLines {
			t.Errorf("%s: one sentence per missing item expected:\n%s", flag, e)
		}
		if fr.events() != "" {
			t.Errorf("%s started %s", flag, fr.events())
		}
		errb.Reset() // --setup does not override it
		if rc := run(context.Background(), []string{flag, "--setup"}, d); rc != exitSetup || in.reads != 0 {
			t.Errorf("%s --setup: rc %d reads %d", flag, rc, in.reads)
		}
	}
}

// The real first run is unchanged: a terminal and no hero starts the wizard.
func TestFirstRunStillPrompts(t *testing.T) {
	d, _, _, errb, _ := setupMachine(t)
	in := &countReader{}
	d.Stdin, d.Interactive = in, true
	if rc := run(context.Background(), nil, d); rc == exitOK || in.reads == 0 {
		t.Errorf("rc %d reads %d (%s): the wizard should have asked", rc, in.reads, errb)
	}
}

func TestDryRunPrintsOnlyWhatIsAdded(t *testing.T) {
	d, _, out, _, game := setupMachine(t)
	d.Environ = []string{"PATH=/bin", "HOME=/users/x", "D2_INHERITED=keep", "XDG_RUNTIME_DIR=/run/x", "SECRET_THING=abc"}
	if rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "4", "--dry-run"}, d); rc != exitOK {
		t.Fatalf("rc %d", rc)
	}
	s := out.String()
	for _, bad := range []string{"\n  HOME=", "SECRET_THING", "D2_INHERITED", "XDG_RUNTIME_DIR=/run/x", "\n  PATH="} {
		if strings.Contains(s, bad) {
			t.Errorf("inherited %q printed:\n%s", bad, s)
		}
	}
	for _, want := range []string{"D2BOT_DATA=", "D2DVIEW_TOKEN=***", "SDL_AUDIODRIVER=dummy"} {
		if !strings.Contains(s, want) {
			t.Errorf("added %q missing:\n%s", want, s)
		}
	}
	if strings.Contains(s, "t0k") {
		t.Errorf("token leaked:\n%s", s)
	}
}

func TestMaskedTable(t *testing.T) {
	p := Plan{Base: []string{"A=1", "B=2"}, Bot: Cmd{Env: []string{"A=1", "B=3", "C=4", "D2X_TOKEN=s", "D2X_TOKEN_FILE=/f"}}}
	m := p.Masked()
	for _, want := range []string{"  B=3\n", "  C=4\n", "  D2X_TOKEN=***\n", "  D2X_TOKEN_FILE=/f\n"} {
		if !strings.Contains(m, want) {
			t.Errorf("missing %q in\n%s", want, m)
		}
	}
	if strings.Contains(m, "A=1") || strings.Contains(m, "B=2") {
		t.Errorf("inherited printed:\n%s", m)
	}
}

func TestWizardClassLabelsAndChoices(t *testing.T) {
	for _, tc := range []struct{ in, name string }{
		{"Sorceress\n", "Sorceress"}, {"sorceress\n", "Sorceress"}, {"1\n", "Sorceress"}, {"\n", "DEFAULT"}, {"necromancer\n", "Necromancer"},
	} {
		r := newWiz(t, tc.in)
		got, err := r.w.chooseClass(nil)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		want := -1
		name := tc.name
		for _, c := range r.w.Classes {
			if name == "DEFAULT" && c.ID == r.w.DefaultCls {
				name = c.Name
			}
			if c.Name == name {
				want = c.D2DIndex
			}
		}
		if got != want {
			t.Errorf("%q: index %d, want %d (%s)", tc.in, got, want, name)
		}
		o := r.out.String()
		for i, c := range r.w.Classes {
			if row := fmt.Sprintf("%d) %s (d2d class index %d)", i+1, c.Name, c.D2DIndex); !strings.Contains(o, row) {
				t.Errorf("%q: no row %q in\n%s", tc.in, row, o)
			}
		}
		if !strings.Contains(o, fmt.Sprintf("Class: %s (d2d class index %d)", name, want)) {
			t.Errorf("%q: no echo in\n%s", tc.in, o)
		}
	}
	r := newWiz(t, "2\n") // a list number resolves to the d2d index of that row, not to the number
	if got, _ := r.w.chooseClass(nil); got != r.w.Classes[1].D2DIndex {
		t.Errorf("list number 2 gave %d, want %d", got, r.w.Classes[1].D2DIndex)
	}
}
