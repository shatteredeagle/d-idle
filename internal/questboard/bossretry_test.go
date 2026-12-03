package questboard

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Card bossretry: a hold_timeout park lifts when the hero gains levels, and the held-back reason follows an open chunk.

func levelRow() ResumeOptions {
	return ResumeOptions{Enabled: true, Policy: ResumePolicy{Rows: []ResumeRow{
		{Code: "hold_timeout", AfterMin: 5, MinLifePct: 95, MaxAutoResumes: 4, DayCap: 6, LevelGain: 1},
		{Code: "died_too_often", AfterMin: 5, MinLifePct: 95, MaxAutoResumes: 1, DayCap: 3},
	}}}
}

func TestDecideResumeLevelGain(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	in := ResumeInput{Calm: true, LifePct: 100, Level: 10}
	for _, code := range []string{"hold_timeout", "died_too_often"} { // two park codes: the gain applies to the row that asks for it only
		run := Run{Status: RunParked, Code: code, ParkedAt: now.Add(-time.Hour), ParkLevel: 10}
		v := decideResume(levelRow(), run, in, now, 0)
		if want := code == "died_too_often"; v.Go != want {
			t.Fatalf("%s at the park level: Go %v, want %v (%q)", code, v.Go, want, v.Wait)
		}
		in2 := in
		in2.Level = 11
		if v := decideResume(levelRow(), run, in2, now, 0); !v.Go {
			t.Fatalf("%s one level up: %q", code, v.Wait)
		}
	}
	// an unstamped park level and an unknown hero level both wait
	run := Run{Status: RunParked, Code: "hold_timeout", ParkedAt: now.Add(-time.Hour)}
	if v := decideResume(levelRow(), run, in, now, 0); v.Go || !strings.Contains(v.Wait, "level") {
		t.Fatalf("unstamped: %+v", v)
	}
	// the shipped table carries the row
	p, err := LoadResume()
	if err != nil {
		t.Fatal(err)
	}
	if r, ok := p.row("hold_timeout"); !ok || r.LevelGain < 1 {
		t.Fatalf("resume.json has no level-gain hold_timeout row: %+v", r)
	}
}

// ResumeTick stamps the park level on first sight and lifts after the gain, for two classes.
func TestResumeTickLevelGain(t *testing.T) {
	for _, class := range smClasses {
		t.Run(class, func(t *testing.T) {
			r, ck := diedRig(t, class, true)
			opt := levelRow()
			opt.Policy.Rows[1].LevelGain = 2 // the died_too_often park of the rig stands in for a hold park
			r.x.SetResume(opt)
			in := ResumeInput{Calm: true, LifePct: 100, Level: 6}
			ck.add(time.Hour)
			if _, ok := r.x.ResumeTick(in); ok {
				t.Fatal("lifted at the park level")
			}
			if got := r.x.runOf(t, den, clr).ParkLevel; got != 6 {
				t.Fatalf("park level %d, want 6", got)
			}
			in.Level = 7
			if _, ok := r.x.ResumeTick(in); ok {
				t.Fatal("lifted after one of two levels")
			}
			in.Level = 8
			if _, ok := r.x.ResumeTick(in); !ok {
				t.Fatal("not lifted after the gain")
			}
			if got := r.x.runOf(t, den, clr).ParkLevel; got != 0 {
				t.Fatalf("park level %d after the retry, want 0", got)
			}
		})
	}
}

func TestOpenWhyFollowsTheRun(t *testing.T) {
	plan := Plan{Runs: []Run{{Quest: "q", Chunk: "c", Diff: "normal", Status: RunParked, Code: "hold_timeout"}}}
	a := openWhy(plan, 0, []Ref{{"q", "c"}})
	plan.Runs[0].Code = "died_too_often"
	b := openWhy(plan, 0, []Ref{{"q", "c"}})
	if a == b || !strings.Contains(a, "hold_timeout") || !strings.Contains(b, "died_too_often") {
		t.Fatalf("%q / %q", a, b)
	}
}

// An open chunk no longer freezes the held-back line: it is logged once per change.
func TestAutoOpenChunkLogsReason(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newAutoRig(t, bd.class, 6, opts(0))
			var logs []string
			a.x.o.Log = func(msg string, kv ...any) {
				if msg == "quest auto-start held back" {
					logs = append(logs, fmt.Sprint(kv[1]))
				}
			}
			a.opt(den)
			if err := a.x.Accept(den, clr); err != nil {
				t.Fatal(err)
			}
			a.tickAuto(calm)
			a.tickAuto(calm)
			if len(logs) != 1 || !strings.Contains(logs[0], "is open") {
				t.Fatalf("logs %q", logs)
			}
		})
	}
}
