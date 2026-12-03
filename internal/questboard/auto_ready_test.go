package questboard

import (
	"strings"
	"testing"
	"time"
)

// The act boss quest (autoStart ready): no opt-in, the readiness word and the retry rule decide (user decision 2026-12-02).

const (
	sisters = "sisters_to_the_slaughter"
	andy    = "andariel"
)

func newReadyRig(t *testing.T, class string, clvl int) *autoRig {
	t.Helper()
	a := newAutoRig(t, class, clvl, opts(0))
	st, err := Open(a.b, a.dir, a.hero)
	if err != nil {
		t.Fatal(err)
	}
	st.now = a.c.Now
	a.x = NewExec(a.b, st, a.env, a.f, Options{Enabled: true, SM: true, Now: a.c.Now, Auto: a.o})
	return a
}

func TestReadyBossStartsWithoutOptInOnlyWhenSafe(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 6)
			a.c.add(time.Hour)
			if act := a.tickAuto(calm); act.Kind != AutoNone {
				t.Fatalf("clvl 6 must not start her: %+v", act)
			}
			a.f.Level = 20
			in := AutoInput{Calm: true, Level: 20, Torso: true}
			if act := a.tickAuto(in); act.Kind != AutoStarted || act.Quest != sisters || act.Chunk != andy {
				t.Fatalf("clvl 20: %+v", act)
			}
			if p := a.plan(); len(p.Tries) != 1 || p.Tries[0].Level != 20 || !p.Tries[0].Torso {
				t.Fatalf("ledger %+v", p.Tries)
			}
		})
	}
}

func TestRetryWhy(t *testing.T) {
	q, err := mustBoard(t).Quest(sisters)
	if err != nil || q.AutoRetry == nil {
		t.Fatalf("quest %v %+v", err, q.AutoRetry)
	}
	at := func(n int, lvl int, torso bool) Plan {
		var p Plan
		for i := 0; i < n; i++ {
			p.Tries = append(p.Tries, Try{Quest: sisters, Chunk: andy, Diff: "normal", Level: lvl, Torso: torso})
		}
		return p
	}
	cases := []struct {
		name string
		p    Plan
		in   AutoInput
		want string // "" = may go, else a substring
	}{
		{"first", Plan{}, AutoInput{Level: 15}, ""},
		{"same state", at(1, 15, true), AutoInput{Level: 15, Torso: true}, "waits for"},
		{"one level", at(1, 15, true), AutoInput{Level: 16, Torso: true}, "waits for"},
		{"two levels", at(1, 15, true), AutoInput{Level: 17, Torso: true}, ""},
		{"torso filled", at(1, 15, false), AutoInput{Level: 15, Torso: true}, ""},
		{"merc back", at(1, 15, true), AutoInput{Level: 15, Torso: true, Merc: true}, ""},
		{"cap", at(3, 10, false), AutoInput{Level: 40, Torso: true, Merc: true}, "boss_failed"},
	}
	for _, c := range cases {
		got := retryWhy(c.p, q, andy, "normal", c.in)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// Two deaths park the chunk; it lifts only after a changed state and stops for good at the cap, in two builds.
func TestReadyBossRetryLedger(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 20)
			lvl := 20
			start := func() {
				t.Helper()
				a.c.add(2 * time.Hour) // past the gap between auto-starts
				if act := a.tickAuto(AutoInput{Calm: true, Level: lvl, Torso: true}); act.Kind != AutoStarted {
					t.Fatalf("start at %d: %+v", lvl, act)
				}
			}
			dieTwice := func() {
				t.Helper()
				d := a.next()
				if d.Kind != DecRun {
					t.Fatalf("not running: %+v", d)
				}
				a.x.Report(d, StepResult{Outcome: StepDied, Why: "died"})
				a.x.Report(d, StepResult{Outcome: StepDied, Why: "died"})
				if d := a.next(); d.Kind != DecBlocked {
					t.Fatalf("not parked: %+v", d)
				}
			}
			start()
			dieTwice()
			in := AutoInput{Calm: true, Level: lvl, Torso: true}
			a.tickAuto(in)
			if d := a.next(); d.Kind != DecBlocked {
				t.Fatalf("same state must stay parked: %+v", d)
			}
			lvl += 2
			in.Level = lvl
			a.tickAuto(in)
			if d := a.next(); d.Kind != DecRun {
				t.Fatalf("changed state must retry: %+v", d)
			}
			if n := len(a.plan().Tries); n != 2 {
				t.Fatalf("tries %d", n)
			}
			dieTwice()
			lvl += 2
			in.Level = lvl
			a.tickAuto(in)
			dieTwice() // third attempt
			lvl += 10
			in.Level = lvl
			a.tickAuto(in)
			a.tickAuto(in)
			if d := a.next(); d.Kind != DecBlocked {
				t.Fatalf("the cap must keep it parked: %+v", d)
			}
			failed := 0
			for _, ev := range a.plan().AutoLog {
				if ev.Kind == EvBossFailed {
					failed++
				}
			}
			if n := len(a.plan().Tries); n != 3 || failed != 1 {
				t.Fatalf("tries %d, bossFailed events %d", n, failed)
			}
		})
	}
}

func TestReadyQuestNeedsRetryData(t *testing.T) {
	b := mustBoard(t)
	q, _ := b.Quest(sisters)
	q.AutoRetry = nil
	if err := b.validateQuest(q); err == nil || !strings.Contains(err.Error(), "autoRetry") {
		t.Errorf("ready without a rule: %v", err)
	}
	q, _ = b.Quest(sisters)
	q.AutoStart = "never"
	if err := b.validateQuest(q); err == nil || !strings.Contains(err.Error(), "autoRetry") {
		t.Errorf("a rule without ready: %v", err)
	}
}
