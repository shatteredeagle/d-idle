package questboard

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Offline tests of the item choice board state (card choiceboard, docs/design/imbue-socket-ui-2026-12-07.md). The quest is
// Tools of the Trade with its chunk flagged `choice` per case: the state machine does not care which of the three services
// it is, the data flag decides, and the two builds (Sorceress, Paladin) prove nothing in it is class bound.

const (
	chQuest = "tools_of_the_trade"
	chChunk = "malus"
)

// fakeChoice is a ChoiceSource over a scripted world. It mimics input.FakeItemService: a spend that passes spends the
// reward, a second answers reward_unavailable; the tests script the failures.
type fakeChoice struct {
	mu       sync.Mutex
	items    []Candidate
	reward   RewardState
	unknown  bool    // Reward answers ErrRewardUnknown
	spendErr []error // consumed one per Spend call before the default
	lag      int     // Reward reads that still say pending after a successful spend
	lagLeft  int
	block    chan struct{} // Spend waits for it to close
	onSpend  func()        // runs when Spend is called
	calls    []string
	spent    bool
}

func newFakeChoice() *fakeChoice {
	return &fakeChoice{reward: RewardState{Pending: true}, items: []Candidate{
		{Item: 101, Name: "Quilted Armor", Slot: "body", Where: "pack", Quality: "normal", Adds: Adds{Text: "becomes rare"}},
		{Item: 102, Name: "Short Sword", Slot: "weapon", Where: "worn", Quality: "superior", Adds: Adds{Text: "becomes rare"}, Warns: []string{"worn: it is taken off first"}},
	}}
}

func (f *fakeChoice) Candidates(service string) (CandidateList, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return CandidateList{Items: append([]Candidate(nil), f.items...), AsOf: time.Unix(1000, 0)}, nil
}

func (f *fakeChoice) Spend(ctx context.Context, service string, item uint32) error {
	f.mu.Lock()
	f.calls = append(f.calls, service+" "+strconv.FormatUint(uint64(item), 10))
	var err error
	if len(f.spendErr) > 0 {
		err, f.spendErr = f.spendErr[0], f.spendErr[1:]
	}
	block, hook := f.block, f.onSpend
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	if block != nil {
		select {
		case <-block:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.reward.Pending {
		return SpendError{"reward_unavailable"}
	}
	f.spent, f.lagLeft = true, f.lag
	return nil
}

func (f *fakeChoice) Reward(service string) (RewardState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.unknown {
		return RewardState{}, ErrRewardUnknown
	}
	if f.spent {
		if f.lagLeft > 0 {
			f.lagLeft--
			return RewardState{Pending: true}, nil
		}
		f.reward = RewardState{Granted: true}
	}
	return f.reward, nil
}

func (f *fakeChoice) callList() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

type choiceRigT struct {
	*rig
	d     *Desk
	src   *fakeChoice
	notes *[]ChoiceEvent
	feed  *[]string
	clock *time.Time
}

// choiceRig builds a rig whose chunk reads awaiting_choice with the given service.
func choiceRig(t *testing.T, class, service string) *choiceRigT {
	t.Helper()
	r := newRigSM(t, class, 30, true)
	q, err := r.b.Quest(chQuest)
	if err != nil {
		t.Fatal(err)
	}
	for i := range r.b.quests {
		if r.b.quests[i].ID == q.ID {
			for j := range r.b.quests[i].Chunks {
				if r.b.quests[i].Chunks[j].ID == chChunk {
					r.b.quests[i].Chunks[j].Choice = service
				}
			}
		}
	}
	r.f.PendingBit = true
	cr := &choiceRigT{rig: r, src: newFakeChoice(), notes: new([]ChoiceEvent), feed: new([]string), clock: new(time.Time)}
	*cr.clock = time.Unix(1_800_000_000, 0)
	cr.build()
	return cr
}

// build makes the Exec and the Desk anew over the same plan file and world (a restart of the process).
func (cr *choiceRigT) build() {
	r := cr.rig
	st, err := Open(r.b, r.dir, r.hero)
	if err != nil {
		r.t.Fatal(err)
	}
	var mu sync.Mutex
	r.x = NewExec(r.b, st, r.f, r.f, Options{Enabled: true, SM: true, Now: func() time.Time { return *cr.clock },
		OnChoiceWaiting: func(ev ChoiceEvent) { mu.Lock(); *cr.notes = append(*cr.notes, ev); mu.Unlock() }})
	cr.d = NewDesk(r.b, DeskConfig{
		Exec:       func() (*Exec, *Store) { return r.x, st },
		Class:      func() string { return r.f.Class },
		Choice:     func() ChoiceSource { return cr.src },
		Feed:       func(l string) { mu.Lock(); *cr.feed = append(*cr.feed, l); mu.Unlock() },
		SpendRetry: time.Hour, VerifyWait: time.Millisecond,
	})
}

// reach starts the quest and runs the steps until the chunk waits for the choice.
func (cr *choiceRigT) reach() ChoiceView {
	t := cr.t
	t.Helper()
	if a := cr.d.Start(chQuest, ""); !a.OK {
		t.Fatalf("start: %+v", a)
	}
	cr.tick(8)
	v := cr.d.viewFresh()
	if v.Choice == nil {
		t.Fatalf("no choice card: awaiting=%+v quests=%+v", v.Awaiting, v.Running)
	}
	return *v.Choice
}

func (cr *choiceRigT) run() Run {
	cr.t.Helper()
	runs := cr.x.SMRuns()
	return runs[ChunkKey(chQuest, chChunk)]
}

func (cr *choiceRigT) waitHand(want string) HandInView {
	cr.t.Helper()
	for i := 0; i < 400; i++ {
		cr.d.invalidate()
		if h := cr.d.View().HandIn; h != nil && h.State != "running" {
			if want != "" && h.State != want {
				cr.t.Fatalf("hand-in state %q (%s), want %q", h.State, h.Reason, want)
			}
			return *h
		}
		time.Sleep(5 * time.Millisecond)
	}
	cr.t.Fatal("the spend never finished")
	return HandInView{}
}

var choiceCases = []struct{ class, service string }{
	{"Sorceress", ServiceImbue}, {"Paladin", ServiceImbue},
	{"Sorceress", ServiceSockets}, {"Paladin", ServiceSockets},
	{"Sorceress", ServicePersonalize}, {"Paladin", ServicePersonalize},
}

func TestChoiceBoardStateTable(t *testing.T) {
	for _, tc := range choiceCases {
		t.Run(tc.class+"/"+tc.service, func(t *testing.T) {
			cr := choiceRig(t, tc.class, tc.service)
			ch := cr.reach()
			if ch.Service != tc.service || ch.Deferred || !ch.Permanent || ch.Nonce == "" || len(ch.Candidates) != 2 || ch.Reward != "unspent" ||
				!strings.Contains(ch.HintNote, "Nothing is picked for you") || ch.NPC != "Charsi" || ch.Since == nil {
				t.Fatalf("choice view: %+v", ch)
			}
			_, cv, _ := chunkView(cr.statusViews(), chQuest, chChunk)
			if cv.State != AwaitingChoice {
				t.Fatalf("chunk state %s", cv.State)
			}
			if run := cr.run(); run.Status != RunChoosing || run.Code != "choice_wanted" {
				t.Fatalf("run %+v", run)
			}
			v := cr.d.viewFresh()
			if v.Awaiting != nil || v.Running != nil || v.Strip != nil {
				t.Fatalf("a choosing chunk is neither awaiting nor running: %+v", v)
			}
			if len(v.Needs) < 1 || v.Needs[0].Kind != "quest_choice" || v.Needs[0].Actions[0].Post != "/api/quests/"+chQuest+"/choose" {
				t.Fatalf("needs: %+v", v.Needs)
			}
			// the plain hand-in tap cannot reach it, nothing is queued
			if h := cr.d.HandIn(chQuest, ""); h.OK || h.Code != CodeChoiceNeeded || h.Status != http.StatusConflict {
				t.Fatalf("hand-in: %+v", h)
			}
			if s := cr.d.Start(chQuest, ""); s.OK || s.Code != CodeChoiceNeeded {
				t.Fatalf("start: %+v", s)
			}
			if cr.f.Count("handin") != 0 {
				t.Fatal("a dialogue ran")
			}
			// the bot never advances it and the board moves on: the next quest starts while this one waits
			if d := cr.x.Tick0(t); d.Kind == DecRun {
				t.Fatalf("the bot works on a choosing chunk: %+v", d)
			}
			if a := cr.d.Start(den, ""); !a.OK || a.State != "accepted" {
				t.Fatalf("another quest while choosing: %+v", a)
			}
			if lines := cr.d.WaitingLines(); len(lines) != 1 || !strings.Contains(lines[0], "Waiting for your choice") {
				t.Fatalf("waiting lines: %v", lines)
			}
			// exactly one notification, however often the board is derived and across a restart
			for i := 0; i < 3; i++ {
				cr.d.viewFresh()
			}
			cr.build()
			cr.d.viewFresh()
			if len(*cr.notes) != 1 || (*cr.notes)[0].Event != EventChoiceWaiting || (*cr.notes)[0].Service != tc.service || (*cr.notes)[0].Chunk != chChunk {
				t.Fatalf("notes: %+v", *cr.notes)
			}
			// no hold budget: a fake week later it still waits, parked nowhere
			*cr.clock = cr.clock.Add(7 * 24 * time.Hour)
			cr.tick(3)
			if run := cr.run(); run.Status != RunChoosing {
				t.Fatalf("after a week: %+v", run)
			}
			if v := cr.d.viewFresh(); v.Choice == nil || v.Blocked != nil {
				t.Fatalf("after a week: %+v", v.Blocked)
			}
			if len(*cr.notes) != 1 {
				t.Fatalf("a reminder went out: %+v", *cr.notes)
			}
		})
	}
}

// statusViews returns the derived views.
func (cr *choiceRigT) statusViews() []QuestView {
	st, err := cr.x.State()
	if err != nil {
		cr.t.Fatal(err)
	}
	return st.Views
}

// Tick0 is Next without a step: what the bot would be told now.
func (e *Exec) Tick0(t *testing.T) Decision {
	t.Helper()
	d, err := e.Next()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestChoiceChooseHappyPath(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			cr := choiceRig(t, bd.class, ServiceImbue)
			ch := cr.reach()
			a := cr.d.Choose(chQuest, chChunk, 101, ch.Nonce)
			if !a.OK || !a.Pending || a.Status != http.StatusAccepted {
				t.Fatalf("choose: %+v", a)
			}
			if h := cr.waitHand("done"); h.Chunk != chChunk {
				t.Fatalf("hand-in view: %+v", h)
			}
			if got := cr.src.callList(); len(got) != 1 || got[0] != "imbue 101" {
				t.Fatalf("calls: %v", got)
			}
			if len(*cr.feed) != 1 || !strings.Contains((*cr.feed)[0], "Quilted Armor") {
				t.Fatalf("feed: %v", *cr.feed)
			}
			// the game's reward state says used: the card is gone even before the quest word lands
			if v := cr.d.viewFresh(); v.Choice != nil {
				t.Fatalf("card after the spend: %+v", v.Choice)
			}
			// the quest word follows: done, the run is finished
			cr.f.DoneQuest[chQuest] = TierMemory
			cr.f.ChunkDone[ChunkKey(chQuest, chChunk)] = TierMemory
			cr.tick(2)
			if cv := cr.chunk(chQuest, chChunk); cv.State != Done {
				t.Fatalf("state %s", cv.State)
			}
			if _, live := cr.x.SMRuns()[ChunkKey(chQuest, chChunk)]; live {
				t.Fatal("run still live")
			}
		})
	}
}

func TestChoiceChooseGuards(t *testing.T) {
	cr := choiceRig(t, "Sorceress", ServiceSockets)
	ch := cr.reach()
	// stale nonce
	if a := cr.d.Choose(chQuest, chChunk, 101, "stale"); a.OK || a.Code != CodeListChanged || a.Status != http.StatusConflict {
		t.Fatalf("stale: %+v", a)
	}
	if a := cr.d.Choose(chQuest, chChunk, 101, ""); a.OK || a.Code != CodeListChanged {
		t.Fatalf("empty nonce: %+v", a)
	}
	// not in the list
	if a := cr.d.Choose(chQuest, chChunk, 999, ch.Nonce); a.OK || a.Code != CodeNotCandidate {
		t.Fatalf("stranger: %+v", a)
	}
	// the list changed since the page loaded (item sold): the old nonce is refused, the fresh view carries the new one
	cr.src.mu.Lock()
	cr.src.items = cr.src.items[1:]
	cr.src.mu.Unlock()
	if a := cr.d.Choose(chQuest, chChunk, 102, ch.Nonce); a.OK || a.Code != CodeListChanged {
		t.Fatalf("moved item: %+v", a)
	}
	fresh := cr.d.viewFresh().Choice
	if fresh.Nonce == ch.Nonce || len(fresh.Candidates) != 1 {
		t.Fatalf("fresh view: %+v", fresh)
	}
	if got := cr.src.callList(); len(got) != 0 {
		t.Fatalf("a refused choice spent something: %v", got)
	}
	// double click and a second tab: block the spend so the choice stays recorded
	cr.src.block = make(chan struct{})
	a := cr.d.Choose(chQuest, chChunk, 102, fresh.Nonce)
	if !a.OK || !a.Pending {
		t.Fatalf("choose: %+v", a)
	}
	if b := cr.d.Choose(chQuest, chChunk, 102, fresh.Nonce); !b.OK || !b.Already {
		t.Fatalf("double click: %+v", b)
	}
	if b := cr.d.Choose(chQuest, chChunk, 101, fresh.Nonce); b.OK || b.Code != CodeChoiceTaken {
		t.Fatalf("second tab: %+v", b)
	}
	// once the spend was called neither Cancel nor Skip applies
	waitPhase(t, cr.d, "sent")
	if c := cr.d.ChooseCancel(chQuest, chChunk); c.OK || c.Code != CodeAlreadyApplied {
		t.Fatalf("cancel after send: %+v", c)
	}
	if s := cr.d.ChooseSkip(chQuest, chChunk); s.OK || s.Code != CodeAlreadyApplied {
		t.Fatalf("skip after send: %+v", s)
	}
	if v := cr.d.viewFresh(); v.Choice == nil || v.Choice.Chosen == nil || v.Choice.Chosen.Item != 102 {
		t.Fatalf("chosen: %+v", v.Choice)
	}
	close(cr.src.block)
	cr.waitHand("done")
	if got := cr.src.callList(); len(got) != 1 {
		t.Fatalf("the reward was spent %d times: %v", len(got), got)
	}
	// a spent reward is refused outright
	if x := cr.d.Choose(chQuest, chChunk, 102, fresh.Nonce); x.OK {
		t.Fatalf("choose after spend: %+v", x)
	}
}

func waitPhase(t *testing.T, d *Desk, phase string) {
	t.Helper()
	for i := 0; i < 400; i++ {
		d.mu.Lock()
		for _, c := range d.choices {
			if c.phase == phase {
				d.mu.Unlock()
				return
			}
		}
		d.mu.Unlock()
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no choice reached phase %q", phase)
}

func TestChoiceItemGoneGivesTheChoiceBack(t *testing.T) {
	for _, code := range []string{"no_such_item", "not_eligible"} {
		t.Run(code, func(t *testing.T) {
			cr := choiceRig(t, "Paladin", ServiceImbue)
			ch := cr.reach()
			cr.src.spendErr = []error{SpendError{code}}
			if a := cr.d.Choose(chQuest, chChunk, 101, ch.Nonce); !a.OK {
				t.Fatalf("choose: %+v", a)
			}
			h := cr.waitHand("failed")
			if !strings.Contains(h.Reason, "no longer") || len(*cr.feed) != 1 || !strings.Contains((*cr.feed)[0], "Choose again") {
				t.Fatalf("hand-in %+v feed %v", h, *cr.feed)
			}
			// reward unspent, the card is back with a fresh choice slot
			v := cr.d.viewFresh()
			if v.Choice == nil || v.Choice.Chosen != nil || v.Choice.Reward != "unspent" {
				t.Fatalf("card: %+v", v.Choice)
			}
			if a := cr.d.Choose(chQuest, chChunk, 102, v.Choice.Nonce); !a.OK {
				t.Fatalf("choose again: %+v", a)
			}
			cr.waitHand("done")
		})
	}
}

func TestChoiceCancelBeforeTheSpendStarts(t *testing.T) {
	cr := choiceRig(t, "Sorceress", ServicePersonalize)
	ch := cr.reach()
	cr.src.spendErr = []error{SpendError{"not_in_range"}}
	if a := cr.d.Choose(chQuest, chChunk, 101, ch.Nonce); !a.OK {
		t.Fatalf("choose: %+v", a)
	}
	for i := 0; i < 400 && len(cr.src.callList()) == 0; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	waitPhase(t, cr.d, "queued") // the hero is not at the NPC: nothing happened in the game
	if c := cr.d.ChooseCancel(chQuest, chChunk); !c.OK || c.Already {
		t.Fatalf("cancel: %+v", c)
	}
	if c := cr.d.ChooseCancel(chQuest, chChunk); !c.OK || !c.Already {
		t.Fatalf("cancel twice: %+v", c)
	}
	if v := cr.d.viewFresh(); v.Choice == nil || v.Choice.Chosen != nil {
		t.Fatalf("card: %+v", v.Choice)
	}
	if got := cr.src.callList(); len(got) != 1 {
		t.Fatalf("calls %v", got)
	}
	// another item can be picked now
	if a := cr.d.Choose(chQuest, chChunk, 102, ch.Nonce); !a.OK {
		t.Fatalf("choose after cancel: %+v", a)
	}
	cr.waitHand("done")
}

func TestChoiceSkipNeverConsumes(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			cr := choiceRig(t, bd.class, ServiceSockets)
			cr.reach()
			s := cr.d.ChooseSkip(chQuest, chChunk)
			if !s.OK || s.Already || s.Status != http.StatusOK {
				t.Fatalf("skip: %+v", s)
			}
			if got := cr.src.callList(); len(got) != 0 || cr.f.Count("handin") != 0 {
				t.Fatalf("skip touched the game: %v", got)
			}
			if s := cr.d.ChooseSkip(chQuest, chChunk); !s.OK || !s.Already {
				t.Fatalf("skip twice: %+v", s)
			}
			v := cr.d.viewFresh()
			if v.Choice == nil || !v.Choice.Deferred || v.Choice.Reward != "unspent" || len(v.Choices) != 1 {
				t.Fatalf("view after skip: %+v", v.Choice)
			}
			for _, n := range v.Needs {
				if n.Kind == "quest_choice" {
					t.Fatalf("a deferred choice is still a Needs row: %+v", n)
				}
			}
			for _, l := range cr.d.WaitingLines() {
				if strings.Contains(l, "your choice") {
					t.Fatalf("waiting line after skip: %v", l)
				}
			}
			// the board moves on and the plain hand-in is still refused
			if h := cr.d.HandIn(chQuest, ""); h.OK || h.Code != CodeChoiceNeeded {
				t.Fatalf("hand-in after skip: %+v", h)
			}
			if a := cr.d.Start(den, ""); !a.OK {
				t.Fatalf("next quest after skip: %+v", a)
			}
			// the deferral and the single notification survive a restart; the card stays for later
			cr.build()
			v = cr.d.viewFresh()
			if v.Choice == nil || !v.Choice.Deferred || len(*cr.notes) != 1 {
				t.Fatalf("after restart: %+v notes %d", v.Choice, len(*cr.notes))
			}
			// choose later: accepted with the normal checks, clears the deferral
			if a := cr.d.Choose(chQuest, chChunk, 101, v.Choice.Nonce); !a.OK {
				t.Fatalf("choose after skip: %+v", a)
			}
			cr.waitHand("done")
			plan, _, _ := cr.x.st.Load()
			if rec, _ := plan.choice("normal", chQuest, chChunk); rec.Deferred {
				t.Fatal("deferral not cleared")
			}
		})
	}
}

func TestChoiceVerifiesThroughRewardState(t *testing.T) {
	t.Run("lagging state", func(t *testing.T) {
		cr := choiceRig(t, "Sorceress", ServiceImbue)
		ch := cr.reach()
		cr.src.lag = 3 // the verb replied spent; the state reads pending for three more reads
		cr.d.Choose(chQuest, chChunk, 101, ch.Nonce)
		cr.waitHand("done")
	})
	t.Run("never confirmed", func(t *testing.T) {
		cr := choiceRig(t, "Sorceress", ServiceImbue)
		ch := cr.reach()
		cr.src.lag = 1000
		cr.d.Choose(chQuest, chChunk, 101, ch.Nonce)
		h := cr.waitHand("failed")
		if !strings.Contains(h.Reason, "not confirmed") {
			t.Fatalf("reason: %+v", h)
		}
		if v := cr.d.viewFresh(); v.Choice == nil || v.Choice.Chosen != nil {
			t.Fatalf("the choice must be open again: %+v", v.Choice)
		}
	})
	t.Run("state unreadable", func(t *testing.T) {
		cr := choiceRig(t, "Paladin", ServiceSockets)
		ch := cr.reach()
		cr.src.unknown = true
		cr.d.Choose(chQuest, chChunk, 101, ch.Nonce)
		cr.waitHand("confirming")
	})
	t.Run("already spent in the game", func(t *testing.T) {
		cr := choiceRig(t, "Paladin", ServiceImbue)
		cr.reach()
		cr.src.mu.Lock()
		cr.src.reward = RewardState{Granted: true}
		cr.src.mu.Unlock()
		if v := cr.d.viewFresh(); v.Choice != nil {
			t.Fatalf("card for a spent reward: %+v", v.Choice)
		}
		if a := cr.d.Choose(chQuest, chChunk, 101, "x"); a.OK || a.Code != CodeRewardSpent {
			t.Fatalf("choose: %+v", a)
		}
	})
	t.Run("engine refuses a second use", func(t *testing.T) {
		cr := choiceRig(t, "Paladin", ServiceImbue)
		ch := cr.reach()
		cr.src.spendErr = []error{SpendError{"reward_unavailable"}} // spent behind our back (the other client)
		cr.src.onSpend = func() { cr.src.mu.Lock(); cr.src.spent = true; cr.src.mu.Unlock() }
		cr.d.Choose(chQuest, chChunk, 101, ch.Nonce)
		cr.waitHand("done")
	})
}

func TestChoiceUnknownSourceAndOtherErrors(t *testing.T) {
	cr := choiceRig(t, "Sorceress", ServiceImbue)
	ch := cr.reach()
	cr.src.spendErr = []error{errors.New("transport down")}
	cr.d.Choose(chQuest, chChunk, 101, ch.Nonce)
	h := cr.waitHand("failed")
	if !strings.Contains(h.Reason, "transport down") {
		t.Fatalf("%+v", h)
	}
	cr.d.cfg.Choice = func() ChoiceSource { return nil }
	if a := cr.d.Choose(chQuest, chChunk, 101, ch.Nonce); a.OK || a.Code != CodeNoChoiceSource {
		t.Fatalf("no source: %+v", a)
	}
	// a quest that does not wait
	if a := cr.d.Choose(den, "", 1, "n"); a.OK || a.Code != CodeNotChoosing {
		t.Fatalf("not waiting: %+v", a)
	}
	if a := cr.d.ChooseSkip(den, clr); a.OK || a.Code != CodeNotChoosing {
		t.Fatalf("skip not waiting: %+v", a)
	}
}

func TestChoiceDataValidation(t *testing.T) {
	b := mustBoard(t)
	for i := range b.quests {
		if b.quests[i].ID == chQuest {
			b.quests[i].Chunks[0].Choice = "teleport"
			if err := b.validateQuest(b.quests[i]); err == nil || !strings.Contains(err.Error(), "choice") {
				t.Fatalf("a bad choice passed: %v", err)
			}
		}
	}
}

func TestRunChoosingMachine(t *testing.T) {
	for _, from := range []RunStatus{RunRunning, RunHeld, RunAwaiting} {
		tr, err := Step(from, EvChoiceWanted, "")
		if err != nil || tr.Noop || tr.To != RunChoosing || tr.Code != "choice_wanted" {
			t.Fatalf("%s: %+v %v", from, tr, err)
		}
	}
	for _, from := range []RunStatus{RunQueued, RunParked, RunChoosing, RunHandingIn, RunFinished, RunStopped} {
		if tr, _ := Step(from, EvChoiceWanted, ""); !tr.Noop {
			t.Errorf("%s moved on choice_wanted: %+v", from, tr)
		}
	}
	if RunChoosing.Head() || RunChoosing.Wire() != AwaitingChoice || !RunChoosing.Live() {
		t.Fatal("choosing is a live, non-head run that shows as awaiting_choice")
	}
	if r, ok := ReasonOf("choice_wanted"); !ok || r.Kind != KindNeeds || r.Remedy != RemedyPlayer {
		t.Fatalf("reason %+v", r)
	}
	// a choosing run holds nothing: another quest starts, it stays live, and the machine is sound
	b := mustBoard(t)
	var m SM
	at := time.Unix(1, 0)
	if _, _, err := m.Start(b, "normal", chQuest, chChunk, "player", at, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Apply(b, "normal", chQuest, chChunk, EvChoiceWanted, ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Start(b, "normal", den, clr, "player", at, nil); err != nil {
		t.Fatalf("a choosing run blocked the next quest: %v", err)
	}
	if v := m.Check(b, "normal"); len(v) != 0 {
		t.Fatalf("violations: %+v", v)
	}
	if r := m.find(den, clr, "normal"); r == nil || r.Status != RunRunning {
		t.Fatalf("next run: %+v", r)
	}
	if r := m.find(chQuest, chChunk, "normal"); r == nil || r.Status != RunChoosing {
		t.Fatalf("choosing run: %+v", r)
	}
}
