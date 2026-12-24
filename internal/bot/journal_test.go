package bot

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/journal"
	"d2lod-bot/internal/questboard"
)

func journalLines(t *testing.T, buf *lockedBuf) []journal.Line {
	t.Helper()
	var out []journal.Line
	for _, ln := range strings.Split(buf.String(), "\n") {
		if l, ok := journal.Parse([]byte(ln)); ok && l.Msg == journal.Msg {
			out = append(out, l)
		}
	}
	return out
}

// A decision line is written when the ring opens an entry, never per tick; a refusal writes a line when it is new, when it
// changes and when it ages out. Two classes: the lines carry codes and params, nothing names a class.
func TestJournalDecisionAndRefusalLines(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := newRig(t)
		g.w.set(func(w *world) { w.class = class })
		buf := &lockedBuf{}
		g.e.Log = slog.New(slog.NewJSONHandler(buf, nil))
		s, _ := g.w.snapshot()
		r := g.r
		put := func(code string, kv ...string) {
			r.setWhy(code, kv...)
			r.mu.Lock()
			r.why, r.pendingWhy = r.pendingWhy, goals.Why{}
			r.mu.Unlock()
			r.explainTick(s, true)
		}
		for i := 0; i < 500; i++ { // the same decision for 500 ticks: one line
			put(WhyQuestStep, "step", "a")
		}
		put(WhyTownTrip, "why", "belt 1 under 4")
		r.noteRefused("step:too_weak", refusalOf("clvl 5 under the floor 8"))
		r.noteRefused("step:too_weak", refusalOf("clvl 5 under the floor 8")) // same again: counted, not logged
		r.noteRefused("step:too_weak", refusalOf("clvl 6 under the floor 8")) // changed
		g.clock.Sleep(explainRefLife + time.Second)
		put(WhyTownTrip, "why", "belt 1 under 4") // ages the refusal out

		var dec, ref []journal.Line
		for _, l := range journalLines(t, buf) {
			switch l.Get("ev") {
			case journal.EvDecision:
				dec = append(dec, l)
			case journal.EvRefusal:
				ref = append(ref, l)
			}
		}
		if len(dec) != 2 || dec[0].Get("code") != WhyQuestStep || dec[0].Get("p.step") != "a" || dec[1].Get("held") != "500" || dec[1].Get("p.why") != "belt 1 under 4" {
			t.Fatalf("%v: decision lines %+v", class, dec)
		}
		if len(ref) != 3 || ref[0].Get("act") != journal.ActSet || ref[1].Get("act") != journal.ActChange || ref[2].Get("act") != journal.ActClear || ref[0].Get("code") == "" {
			t.Fatalf("%v: refusal lines %+v", class, ref)
		}
		if dec[0].VT == 0 {
			t.Fatalf("%v: no vtMs on the line", class)
		}
	}
}

func facts0(h invHero) invFacts { return h.facts(t0) }

// The three watchdog rows fire on their condition and stay silent on the healthy variant, for two heroes.
func TestWatchdogRows(t *testing.T) {
	for _, h := range invHeroes {
		// gate-flapping: a gate that toggles every 30 s for 5 minutes
		m := &invMon{}
		got := runInv(m, facts0(h), 400, func(f *invFacts, i int) {
			if i%30 == 0 {
				m.noteGateEval("quest_a", (i/30)%2 == 0, f.now)
			}
		})
		if got["gate-flapping"] == 0 {
			t.Errorf("%s: a flapping gate did not fire (%v)", h.name, got)
		}
		m = &invMon{}
		got = runInv(m, facts0(h), 400, func(f *invFacts, i int) {
			if i%30 == 0 {
				m.noteGateEval("quest_a", i < 120, f.now) // one change only
			}
		})
		if got["gate-flapping"] != 0 {
			t.Errorf("%s: a single change fired gate-flapping", h.name)
		}

		// boss-gate-unevaluated: ready for the whole window with no evaluation, then with evaluations
		m = &invMon{}
		ready := func(f *invFacts, _ int) { f.bossReady = []string{"quest_a"} }
		if got = runInv(m, facts0(h), invRowOf("boss-gate-unevaluated").Secs+10, ready); got["boss-gate-unevaluated"] == 0 {
			t.Errorf("%s: a ready boss with no evaluation did not fire (%v)", h.name, got)
		}
		m = &invMon{}
		got = runInv(m, facts0(h), invRowOf("boss-gate-unevaluated").Secs*2, func(f *invFacts, i int) {
			ready(f, i)
			if i%30 == 0 {
				m.noteGateEval("quest_a", false, f.now)
			}
		})
		if got["boss-gate-unevaluated"] != 0 {
			t.Errorf("%s: an evaluated gate fired boss-gate-unevaluated", h.name)
		}

		// boss-killed-outside-chunk
		m = &invMon{}
		got = runInv(m, facts0(h), 3, func(f *invFacts, i int) {
			if i == 1 {
				f.bossKills = []invBossKill{{Quest: "quest_a", Boss: "boss_a", InChunk: false}}
			}
		})
		if got["boss-killed-outside-chunk"] != 1 {
			t.Errorf("%s: a boss killed outside its chunk: %v", h.name, got)
		}
		m = &invMon{}
		got = runInv(m, facts0(h), 3, func(f *invFacts, i int) {
			f.bossKills = []invBossKill{{Quest: "quest_a", Boss: "boss_a", InChunk: true}}
		})
		if got["boss-killed-outside-chunk"] != 0 {
			t.Errorf("%s: a kill inside its chunk fired", h.name)
		}
	}
}

func TestBossOfIsDataDriven(t *testing.T) {
	for _, c := range []struct{ boss, name string }{{"Andariel", "andariel"}, {"Duriel", "DURIEL"}} {
		q := questboard.Quest{ID: "q_" + c.boss, Boss: c.boss}
		if !bossOf(q, c.name) {
			t.Errorf("%s not matched", c.boss)
		}
		if bossOf(q, "somebody else") {
			t.Errorf("%s matched a stranger", c.boss)
		}
	}
	// a chunk's own boss counts as well
	if q := (questboard.Quest{ID: "q", Chunks: []questboard.Chunk{{ID: "c", Boss: "Izual"}}}); !bossOf(q, "izual") {
		t.Error("chunk boss not matched")
	}
}

// A kill counts as inside its chunk only while a run of the quest is worked: queued and parked runs do not count.
func TestWorkingRun(t *testing.T) {
	run := func(st questboard.RunStatus) map[string]questboard.Run {
		return map[string]questboard.Run{"q/c": {Quest: "q", Chunk: "c", Status: st}}
	}
	for st, want := range map[questboard.RunStatus]bool{questboard.RunRunning: true, questboard.RunHeld: true, questboard.RunAwaiting: true,
		questboard.RunQueued: false, questboard.RunParked: false} {
		if got := workingRun(run(st), "q"); got != want {
			t.Errorf("%s: %v want %v", st, got, want)
		}
	}
	if workingRun(run(questboard.RunRunning), "other") || workingRun(nil, "q") {
		t.Error("another quest's run or no run counted")
	}
}

func TestRunChanges(t *testing.T) {
	mk := func(st questboard.RunStatus, code string) questboard.Run {
		return questboard.Run{Quest: "q", Chunk: "c", Status: st, Code: code}
	}
	if got := runChanges(nil, map[string]questboard.Run{"q/c": mk(questboard.RunQueued, "waits_for")}); len(got) != 1 || got[0].From != "" || got[0].To != "queued" {
		t.Fatalf("first: %+v", got)
	}
	a := map[string]questboard.Run{"q/c": mk(questboard.RunRunning, "")}
	if got := runChanges(a, a); len(got) != 0 {
		t.Fatalf("unchanged runs wrote lines: %+v", got)
	}
	b := map[string]questboard.Run{"q/c": mk(questboard.RunParked, "kit_antidotes")}
	if got := runChanges(a, b); len(got) != 1 || got[0].To != "parked" || got[0].Code != "kit_antidotes" {
		t.Fatalf("park: %+v", got)
	}
	if got := runChanges(b, map[string]questboard.Run{}); len(got) != 1 || got[0].To != "closed" || got[0].Quest != "q" {
		t.Fatalf("closed: %+v", got)
	}
}

func TestStallWatch(t *testing.T) {
	t0 := time.Unix(1000, 0)
	run := func(st questboard.RunStatus) map[string]questboard.Run {
		return map[string]questboard.Run{"q/c": {Quest: "q", Chunk: "c", Status: st}}
	}
	j := &journalRT{}
	ch := []runChange{{Quest: "q", Chunk: "c", From: "queued", To: "running"}}
	lim := 20 * time.Minute
	if got := stallWatch(j, run(questboard.RunRunning), ch, t0, lim); len(got) != 0 {
		t.Fatalf("fresh run: %v", got)
	}
	if got := stallWatch(j, run(questboard.RunRunning), nil, t0.Add(19*time.Minute), lim); len(got) != 0 {
		t.Fatalf("19 min: %v", got)
	}
	j.killAt = t0.Add(15 * time.Minute) // a kill is progress
	if got := stallWatch(j, run(questboard.RunRunning), nil, t0.Add(30*time.Minute), lim); len(got) != 0 {
		t.Fatalf("a kill 15 min in: %v", got)
	}
	got := stallWatch(j, run(questboard.RunRunning), nil, t0.Add(36*time.Minute), lim)
	if len(got) != 1 || got[0].Quest != "q" || got[0].Idle < lim {
		t.Fatalf("21 min after the kill: %v", got)
	}
	if again := stallWatch(j, run(questboard.RunRunning), nil, t0.Add(40*time.Minute), lim); len(again) != 0 {
		t.Errorf("written once per status: %v", again)
	}
	if held := stallWatch(j, run(questboard.RunHeld), nil, t0.Add(90*time.Minute), lim); len(held) != 0 {
		t.Errorf("a held run is not a stall: %v", held)
	}
}

func TestEngageFamily(t *testing.T) {
	for _, c := range []struct{ code, chain, want string }{
		{WhyWalk, "level", "walk"}, {WhyTownChores, "chores", "chores"}, {WhyClaimTrip, "claim", "claim"},
		{WhyQuestStep, "quest", "goal_hook"}, {WhyGuardExit, "survive", "survive"}, {WhyPlayerItems, "player", "player"},
	} {
		if got := engageFamily(c.code, c.chain); got != c.want {
			t.Errorf("%s/%s: %s, want %s", c.code, c.chain, got, c.want)
		}
	}
}

// Card giveupfix: a parked run stays parked in the journal for as long as it is on the list (no "closed" line, no change
// line per comparison); it reads closed only when the player stops it and it leaves the list. Two quests (two builds).
func TestParkedRunStaysParkedUntilStop(t *testing.T) {
	for _, quest := range []string{"forgotten_tower", "den_of_evil"} {
		parked := map[string]questboard.Run{quest + "/c": {Quest: quest, Chunk: "c", Status: questboard.RunParked, Code: "gave_up"}}
		for i := 0; i < 5; i++ {
			if got := runChanges(parked, parked); len(got) != 0 {
				t.Fatalf("%s: a parked run wrote lines while still listed: %+v", quest, got)
			}
		}
		got := runChanges(parked, map[string]questboard.Run{})
		if len(got) != 1 || got[0].From != "parked" || got[0].To != "closed" {
			t.Fatalf("%s: stop must read parked -> closed: %+v", quest, got)
		}
	}
}
