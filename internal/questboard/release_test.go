package questboard

import (
	"strings"
	"testing"
	"time"
)

// Card parkrelease (owner decision 2026-12-06): a parked chunk stops holding the board after quests.parkReleaseMin, the
// other quests start under their own gates, the released chunk is retried with a back-off. Two classes, a fake clock.

// parkDen starts the Den by the player's tap and fails it three times: gave_up, a parked head that holds the board.
func parkDen(t *testing.T, a *autoRig) {
	t.Helper()
	if _, err := a.x.AcceptRuns(den, clr); err != nil {
		t.Fatal(err)
	}
	failDen(t, a)
}

// failDen fails the running Den three times (the rig's MaxFailures) and checks it parked.
func failDen(t *testing.T, a *autoRig) {
	t.Helper()
	a.f.Script = []StepResult{{StepFailed, "route guard: needs 180 life, has 165", ""}, {StepFailed, "route guard: needs 180 life, has 165", ""}, {StepFailed, "route guard: needs 180 life, has 165", ""}}
	a.tick(3)
	if d := a.next(); d.Kind != DecBlocked || d.Quest != den {
		t.Fatalf("the Den did not park: %+v", d)
	}
}

func liveRuns(t *testing.T, a *autoRig) []Run {
	t.Helper()
	m, err := a.x.st.LoadSM(nil)
	if err != nil {
		t.Fatal(err)
	}
	return m.Live(a.b, "normal")
}

func startable(t *testing.T, a *autoRig, quest, chunk string) bool {
	t.Helper()
	off, err := a.x.Offers()
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range off {
		if o.Quest == quest && o.Chunk == chunk {
			return o.Startable
		}
	}
	return false
}

func hasEvent(p Plan, kind, quest string) bool {
	for _, ev := range p.AutoLog {
		if ev.Kind == kind && ev.Quest == quest {
			return true
		}
	}
	return false
}

// The incident: a parked chunk held Andariel for 1.7 h. Now it is released after the wait and the act boss starts under
// its own gate (the readiness word, safe at clvl 20); before the wait the offer says when the board lets go.
func TestParkReleaseFreesTheBoardForAndariel(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 20)
			in := AutoInput{Calm: true, Level: 20, Torso: true, Gold: 5000, Kit: "a"}
			parkDen(t, a)
			if act := a.tickAuto(in); act.Kind != AutoNone {
				t.Fatalf("a fresh park released at once: %+v", act)
			}
			if startable(t, a, sisters, andy) {
				t.Fatal("Andariel startable while the Den park holds the board")
			}
			v := a.deskAuto(nil).View()
			var why string
			for _, o := range v.Offers {
				if o.Quest == sisters {
					why = o.Why
				}
			}
			if !strings.Contains(why, "holds the board") || !strings.Contains(why, "releases it in 10 min") {
				t.Fatalf("offer why %q", why)
			}
			a.c.add(9 * time.Minute)
			if _, ok := a.x.ReleaseTick(in); ok {
				t.Fatal("released before quests.parkReleaseMin")
			}
			a.c.add(time.Minute)
			act := a.tickAuto(in)
			if act.Kind != AutoStarted || act.Quest != sisters || act.Chunk != andy {
				t.Fatalf("Andariel did not start after the release: %+v", act)
			}
			p := a.plan()
			r := p.releaseOf("normal", den, clr)
			if r == nil || r.By != ReleaseByBoard || r.N != 1 || !strings.Contains(r.Why, "180 life") || r.Level != 20 {
				t.Fatalf("release record %+v", r)
			}
			if !hasEvent(p, EvParkRelease, den) {
				t.Fatalf("no release event: %+v", p.AutoLog)
			}
			if got := a.chunk(den, clr).State; got != Ready {
				t.Fatalf("released Den reads %s, want ready", got)
			}
			if h := a.x.ReleaseHolds()[ChunkKey(den, clr)]; !strings.Contains(h, "tries it again") {
				t.Fatalf("cooling %q", h)
			}
			// the gates still apply to what starts: a Sorceress at clvl 6 gets nothing after the release
		})
	}
}

// The gates are unchanged: after a release only what its own readiness allows starts; a low hero gets the board back
// (every offer is startable, Blood Raven too for the Paladin at clvl 6; nothing auto-starts for either class).
func TestParkReleaseKeepsGates(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 6)
			in := AutoInput{Calm: true, Level: 6}
			parkDen(t, a)
			a.c.add(10 * time.Minute)
			if act := a.tickAuto(in); act.Kind != AutoNone {
				t.Fatalf("something started at clvl 6: %+v", act)
			}
			if len(liveRuns(t, a)) != 0 {
				t.Fatalf("board still held: %+v", liveRuns(t, a))
			}
			if startable(t, a, sisters, andy) {
				t.Fatal("Andariel startable at clvl 6")
			}
			off, err := a.x.Offers()
			if err != nil {
				t.Fatal(err)
			}
			for _, o := range off {
				if !o.Startable {
					t.Fatalf("%s/%s offered but not startable on a free board", o.Quest, o.Chunk)
				}
			}
			if bd.class == "Paladin" && !startable(t, a, brq, brc) {
				t.Fatal("Blood Raven (risky for the Paladin) not startable on a free board")
			}
		})
	}
}

// A player-paused bot releases nothing and starts nothing; the player's Stop is never undone by the board's retry, and an
// opted-in auto-start of the stopped chunk waits out the back-off; the player's own Start clears the record.
func TestParkReleasePauseAndStop(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 6)
			paused := AutoInput{Calm: true, Paused: true, Level: 6}
			parkDen(t, a)
			a.c.add(time.Hour)
			if act := a.tickAuto(paused); act.Kind != AutoNone {
				t.Fatalf("paused: %+v", act)
			}
			if _, ok := a.x.ReleaseTick(paused); ok {
				t.Fatal("released while paused")
			}
			if l := liveRuns(t, a); len(l) != 1 || l[0].Status != RunParked {
				t.Fatalf("paused bot changed the park: %+v", l)
			}
			// the player stops the parked Den: a player record, never retried by the board
			if _, err := a.x.CancelRuns(den, clr); err != nil {
				t.Fatal(err)
			}
			if r := a.plan().releaseOf("normal", den, clr); r == nil || r.By != ReleaseByPlayer {
				t.Fatalf("stop record %+v", r)
			}
			for i := 0; i < 30; i++ {
				a.c.add(10 * time.Minute)
				if act := a.tickAuto(AutoInput{Calm: true, Level: 6 + i}); act.Kind != AutoNone {
					t.Fatalf("the board restarted a chunk the player stopped: %+v", act)
				}
			}
			// opted in: the auto-start waits out the back-off after a fresh stop, then the existing rule applies
			a.opt(den)
			if _, err := a.x.AcceptRuns(den, clr); err != nil {
				t.Fatal(err)
			}
			if r := a.plan().releaseOf("normal", den, clr); r != nil {
				t.Fatalf("the player's Start kept the record: %+v", r)
			}
			if _, err := a.x.CancelRuns(den, clr); err != nil {
				t.Fatal(err)
			}
			a.c.add(5 * time.Minute)
			if act := a.tickAuto(calm); act.Kind != AutoNone {
				t.Fatalf("auto-start 5 min after the player's Stop: %+v", act)
			}
			if !strings.Contains(a.x.AutoState().Why, "you stopped it") {
				t.Fatalf("held-back why %q", a.x.AutoState().Why)
			}
			a.c.add(6 * time.Minute)
			if act := a.tickAuto(calm); act.Kind != AutoStarted || act.Quest != den {
				t.Fatalf("after the back-off: %+v", act)
			}
		})
	}
}

// The released chunk is retried on a doubling wait (10, 20, 40 min after each release), then only after the hero changed;
// every retry that parks again is released again, so the board is free most of the time and another quest gets it.
func TestParkReleaseRetryBackOff(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 6)
			in := AutoInput{Calm: true, Level: 6, Gold: 2000, Kit: "k"}
			parkDen(t, a)
			for n, wait := range []time.Duration{10, 20, 40} {
				a.c.add(10 * time.Minute)
				if _, ok := a.x.ReleaseTick(in); !ok {
					t.Fatalf("release %d did not happen", n+1)
				}
				a.c.add((wait - 1) * time.Minute)
				if act := a.tickAuto(in); act.Kind != AutoNone {
					t.Fatalf("retry %d before its wait of %d min: %+v", n+1, wait, act)
				}
				a.c.add(time.Minute)
				if act := a.tickAuto(in); act.Kind != AutoStarted || act.Quest != den || act.Chunk != clr {
					t.Fatalf("retry %d after %d min: %+v", n+1, wait, act)
				}
				failDen(t, a)
			}
			a.c.add(10 * time.Minute)
			if _, ok := a.x.ReleaseTick(in); !ok {
				t.Fatal("fourth release did not happen")
			}
			if r := a.plan().releaseOf("normal", den, clr); r == nil || r.N != 4 {
				t.Fatalf("record %+v", r)
			}
			a.c.add(24 * time.Hour)
			same := in
			same.Gold = 2100 // a small gold change is no change
			if act := a.tickAuto(same); act.Kind != AutoNone {
				t.Fatalf("retried after the cap without a change: %+v", act)
			}
			if h := a.x.ReleaseHolds()[ChunkKey(den, clr)]; !strings.Contains(h, "level, gear or gold") {
				t.Fatalf("cooling %q", h)
			}
			for name, ch := range map[string]AutoInput{
				"level": {Calm: true, Level: 7, Gold: 2000, Kit: "k"},
				"gear":  {Calm: true, Level: 6, Gold: 2000, Kit: "k2"},
				"gold":  {Calm: true, Level: 6, Gold: 4000, Kit: "k"},
			} {
				if !heroChanged(*a.plan().releaseOf("normal", den, clr), ch) {
					t.Errorf("%s change does not wake it", name)
				}
			}
			if act := a.tickAuto(AutoInput{Calm: true, Level: 7, Gold: 2000, Kit: "k"}); act.Kind != AutoStarted || act.Quest != den {
				t.Fatalf("no retry after a level: %+v", act)
			}
		})
	}
}

// No oscillation: a chunk that always parks again never starves another quest. Over six hours at one-minute ticks the
// board is free most of the time, the chunk starts a bounded number of times, and the player's Start of Blood Raven in a
// free window goes through.
func TestParkReleaseNoStarvation(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 7) // the Paladin's Blood Raven floor; the Sorceress reads it too hard
			a.f.Level = 7
			in := AutoInput{Calm: true, Level: 7, Gold: 3000, Kit: "k"}
			parkDen(t, a)
			starts, free := 1, 0
			for m := 0; m < 360; m++ {
				a.c.add(time.Minute)
				if act := a.tickAuto(in); act.Kind == AutoStarted {
					if act.Quest != den {
						t.Fatalf("unexpected start %+v", act)
					}
					starts++
					failDen(t, a)
				}
				if len(liveRuns(t, a)) == 0 {
					free++
				}
			}
			if starts != 4 {
				t.Fatalf("the Den started %d times, want 4 (one tap, three retries)", starts)
			}
			if free < 300 {
				t.Fatalf("the board was free %d of 360 minutes", free)
			}
			if bd.burialSeen {
				if _, err := a.x.AcceptRuns(brq, brc); err != nil {
					t.Fatalf("Blood Raven refused in a free window: %v", err)
				}
			}
		})
	}
}

// A board released event reads as one plain sentence on the "while you were away" card.
func TestParkReleaseAwayLine(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 20)
			in := AutoInput{Calm: true, Level: 20, Torso: true}
			parkDen(t, a)
			a.c.add(30 * time.Minute) // away: no watch client
			if act := a.tickAuto(in); act.Kind != AutoStarted || act.Quest != sisters {
				t.Fatalf("%+v", act)
			}
			card := a.deskAuto(nil).View().WhileAway
			if card == nil {
				t.Fatal("no away card")
			}
			var line string
			for _, ev := range card.Events {
				if ev.Kind == "released" {
					line = ev.Text
				}
			}
			if !strings.HasPrefix(line, "Parked ") || !strings.Contains(line, "180 life") || !strings.HasSuffix(line, ". Moved on to "+a.x.b.mustTitle(t, sisters)+".") {
				t.Fatalf("line %q", line)
			}
		})
	}
}

func (b *Board) mustTitle(t *testing.T, quest string) string {
	t.Helper()
	q, err := b.Quest(quest)
	if err != nil {
		t.Fatal(err)
	}
	return q.Title
}

// The knob at 0 keeps the old rule: a park holds the board until the player acts.
func TestParkReleaseKnobOff(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 20)
			o := a.x.o.Auto
			o.ReleaseMin = 0
			a.x.SetAutoOptions(o)
			parkDen(t, a)
			a.c.add(24 * time.Hour)
			if act := a.tickAuto(AutoInput{Calm: true, Level: 20, Torso: true}); act.Kind != AutoNone {
				t.Fatalf("%+v", act)
			}
			if l := liveRuns(t, a); len(l) != 1 || l[0].Status != RunParked {
				t.Fatalf("%+v", l)
			}
		})
	}
}
