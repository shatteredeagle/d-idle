package questboard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// The item choice (docs/design/imbue-socket-ui-2026-12-07.md, card C1): Charsi's imbue, Larzuk's sockets and Anya's
// personalize are one-time rewards the PLAYER aims at an item in the UI. A chunk whose data says `choice` waits in the
// state awaiting_choice (run status choosing): the bot never picks, no mode advances it, the plain hand-in tap is refused
// `choice_needed`, and the board moves on to other quests while it waits. The reward itself is the game's own; this file
// keeps no ledger. The Desk asks a ChoiceSource (late bound by the bot, so the board stays free of town and d2 types) for
// the candidate list, spends the reward through it and reads the game's reward state before and after.
//
// Codes of Reply.Code added here: choice_needed (desk.go), confirm_needed (the route), choice_unavailable, not_choosing,
// list_changed, not_a_candidate, choice_taken, already_applied, reward_spent.
const (
	CodeConfirmNeeded  = "confirm_needed"
	CodeNoChoiceSource = "choice_unavailable"
	CodeNotChoosing    = "not_choosing"
	CodeListChanged    = "list_changed"
	CodeNotCandidate   = "not_a_candidate"
	CodeChoiceTaken    = "choice_taken"
	CodeAlreadyApplied = "already_applied"
	CodeRewardSpent    = "reward_spent"

	// EventChoiceWaiting is the one notification event of a choice that first appears.
	EventChoiceWaiting = "quest.choice_waiting"

	choiceVerifyTries = 6
	choiceSpendTries  = 40
)

// The services of Chunk.Choice.
const (
	ServiceImbue       = "imbue"
	ServiceSockets     = "sockets"
	ServicePersonalize = "personalize"
)

// ChoiceEvent is what OnChoiceWaiting gets: enough for a generic push ("something is waiting", no item names) and the
// one feed line.
type ChoiceEvent struct {
	Event      string // EventChoiceWaiting
	Quest      string
	QuestTitle string
	Chunk      string
	Service    string
	NPC        string
}

// RewardState is the game's own state of one reward: Pending is owed and unspent, Granted already spent.
type RewardState struct {
	Pending bool
	Granted bool
}

// ErrRewardUnknown is what ChoiceSource.Reward answers when the build cannot read the reward state (an older fork, the
// dialogue fallback): the guard then rests on the quest bit and the engine's own refusal of a second use.
var ErrRewardUnknown = errors.New("questboard: the reward state cannot be read")

// SpendError is a spend the game refused by its rules; Code is the refusal result ("no_such_item", "not_eligible",
// "not_in_range", "cursor_busy", "reward_unavailable"). Any other error means a transport or fallback failure.
type SpendError struct{ Code string }

func (e SpendError) Error() string { return "questboard: the game refused the spend: " + e.Code }

// ChoiceSource is the bot side of the choice: the candidate list, the spend and the reward read. The bot implements it
// with the town candidates, internal/gearscore and the fork's item service verbs (input.ItemServiceVerbs, branch itemsvc).
type ChoiceSource interface {
	// Candidates lists what the service can apply to now, best hint first, then pack order; stable unit ids.
	Candidates(service string) (CandidateList, error)
	// Spend applies the reward to the unit and waits for the game's answer; nil is "the messages were sent / the game said
	// spent", the board then verifies through Reward. A SpendError carries a rule refusal.
	Spend(ctx context.Context, service string, item uint32) error
	// Reward reads the game's reward state of the service; ErrRewardUnknown when it cannot.
	Reward(service string) (RewardState, error)
}

// CandidateList is the source's answer. Stale says the last read of the pack is old or the hero is not in town.
type CandidateList struct {
	Items []Candidate `json:"items"`
	Stale bool        `json:"stale,omitempty"`
	AsOf  time.Time   `json:"asOf,omitempty"`
}

// Candidate is one item the reward can go on.
type Candidate struct {
	Item    uint32   `json:"item"` // unit id
	Name    string   `json:"name"`
	Slot    string   `json:"slot,omitempty"`
	Where   string   `json:"where"` // pack | worn
	Base    string   `json:"base,omitempty"`
	Quality string   `json:"quality,omitempty"`
	Stats   []string `json:"stats,omitempty"` // visible stats in the item panel's words
	Adds    Adds     `json:"adds"`
	Hint    *Hint    `json:"hint,omitempty"` // informational only; nil for personalize
	Warns   []string `json:"warns,omitempty"`
}

// Adds is what the reward does to the candidate.
type Adds struct {
	Text         string   `json:"text"`
	Pool         []string `json:"pool,omitempty"`    // imbue: the property pool of the slot (names only)
	Sockets      int      `json:"sockets,omitempty"` // sockets: how many the base takes
	RunewordBase bool     `json:"runewordBase,omitempty"`
	NewName      string   `json:"newName,omitempty"` // personalize
}

// Hint is the gear score expectation: a guide, never a default or a "Recommended" mark.
type Hint struct {
	GearScoreDelta float64 `json:"gearScoreDelta"`
	Basis          string  `json:"basis"`
}

// ChoiceView is View.Choice: the card while an item choice waits (or is deferred), with the candidate list.
type ChoiceView struct {
	Quest      string      `json:"quest"`
	QuestTitle string      `json:"questTitle"`
	Chunk      string      `json:"chunk"`
	Service    string      `json:"service"`
	NPC        string      `json:"npc,omitempty"`
	Deferred   bool        `json:"deferred"`
	Prompt     string      `json:"prompt"`
	Permanent  bool        `json:"permanent"`
	Since      *time.Time  `json:"since,omitempty"`
	Nonce      string      `json:"nonce"`
	Candidates []Candidate `json:"candidates"`
	HintNote   string      `json:"hintNote"`
	Stale      bool        `json:"stale,omitempty"`
	AsOf       *time.Time  `json:"asOf,omitempty"`
	// Reward is the game's reward state in words: "unspent" or "unknown" (the build cannot read it). Never a count.
	Reward string `json:"reward"`
	Empty  string `json:"empty,omitempty"` // words when nothing can take the reward
	// Chosen is the recorded choice (a spend queued or in flight); the page shows "Charsi is on it".
	Chosen *ChosenView `json:"chosen,omitempty"`
	Error  string      `json:"error,omitempty"` // the source could not list candidates
}

// ChosenView is the choice the desk holds in memory.
type ChosenView struct {
	Item  uint32 `json:"item"`
	Phase string `json:"phase"` // queued | sent
}

var servicePrompt = map[string]string{
	ServiceImbue:       "Choose the item %s imbues. This is permanent and happens once.",
	ServiceSockets:     "Choose the item %s adds sockets to. This is permanent and happens once.",
	ServicePersonalize: "Choose the item %s personalizes. This is permanent and happens once.",
}

const choiceHintNote = "The score hint is a guide only. Nothing is picked for you."

// choiceRun is the choice the desk holds for one chunk: recorded by Choose, in flight until the game answers. Memory only.
type choiceRun struct {
	item   uint32
	name   string
	phase  string // queued: nothing sent yet (Cancel may clear it); sent: the spend was called
	cancel context.CancelFunc
}

// nonceOf changes whenever the candidate list changes, so a page that loaded an older list is refused list_changed.
func nonceOf(quest, chunk, service string, items []Candidate) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s/%s/%s", quest, chunk, service)
	for _, c := range items {
		fmt.Fprintf(h, "|%d:%s:%s", c.Item, c.Name, c.Where)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

func hasCandidate(items []Candidate, item uint32) (Candidate, bool) {
	for _, c := range items {
		if c.Item == item {
			return c, true
		}
	}
	return Candidate{}, false
}

// ---- executor side ----------------------------------------------------------------------------------------

// smChoosing moves the live run of a chunk that reads awaiting_choice to choosing in one save. It reports whether it
// changed the file.
func (e *Exec) smChoosing(vs []QuestView, diff int) bool {
	d := Difficulties[diff]
	m, err := e.st.LoadSM(nil)
	if err != nil {
		return false
	}
	var todo []Ref
	for _, r := range m.Live(e.b, d) {
		_, cv, ok := chunkView(vs, r.Quest, r.Chunk)
		if ok && cv.State == AwaitingChoice && (r.Status == RunRunning || r.Status == RunHeld || r.Status == RunAwaiting) {
			todo = append(todo, Ref{r.Quest, r.Chunk})
		}
	}
	if len(todo) == 0 {
		return false
	}
	err = e.st.UpdateSM(nil, func(m *SM) error {
		for _, ref := range todo {
			if _, err := m.Apply(e.b, d, ref.Quest, ref.Chunk, EvChoiceWanted, ""); err != nil {
				return err
			}
			e.o.Log("quest board: "+ref.String()+" waits for the player's item choice", "quest", ref.Quest, "chunk", ref.Chunk)
		}
		return nil
	})
	return err == nil
}

// choiceNotify raises OnChoiceWaiting once per quest and chunk (stored in Plan.Choices, so a restart, a refresh or a Skip
// never repeats it). Callers hold e.mu.
func (e *Exec) choiceNotify(vs []QuestView, diff int) {
	if e.o.OnChoiceWaiting == nil {
		return
	}
	d := Difficulties[diff]
	for _, qv := range vs {
		for _, cv := range qv.Chunks {
			if cv.State != AwaitingChoice {
				continue
			}
			plan, _, err := e.st.Load()
			if err != nil {
				return
			}
			if rec, ok := plan.choice(d, qv.ID, cv.ID); ok && !rec.Notified.IsZero() {
				continue
			}
			now := e.o.Now().UTC()
			if err := e.st.updateChoice(d, qv.ID, cv.ID, func(c *ChoiceRec) { c.Notified = now }); err != nil {
				e.o.Log("quest board: choice notice not saved", "chunk", ChunkKey(qv.ID, cv.ID), "err", err)
				continue
			}
			ev := ChoiceEvent{Event: EventChoiceWaiting, Quest: qv.ID, QuestTitle: qv.Title, Chunk: cv.ID}
			if c, err := e.b.Chunk(qv.ID, cv.ID); err == nil {
				ev.Service = c.Choice
				if c.Giver != nil {
					ev.NPC = c.Giver.NPC
				}
			}
			e.o.OnChoiceWaiting(ev)
		}
	}
}

// SetChoiceDeferred stores the player's Skip ("Decide later") or clears it.
func (e *Exec) SetChoiceDeferred(quest, chunk string, on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.st.updateChoice(Difficulties[e.env.Diff()], quest, chunk, func(c *ChoiceRec) { c.Deferred = on })
}

// ---- desk side --------------------------------------------------------------------------------------------

func (d *Desk) choiceSource() ChoiceSource {
	if d.cfg.Choice == nil {
		return nil
	}
	return d.cfg.Choice()
}

func (d *Desk) feed(line string) {
	if d.cfg.Feed != nil && line != "" {
		d.cfg.Feed(line)
	}
}

// choiceChunk finds the chunk's view state and data; ok is false for an unknown chunk.
func (d *Desk) choiceState(x *Exec, quest, chunk string) (State, Chunk, *Reply) {
	if _, err := d.b.Quest(quest); err != nil {
		r := refuse(http.StatusNotFound, CodeUnknown, "There is no quest %q.", quest)
		return "", Chunk{}, &r
	}
	c, err := d.b.Chunk(quest, chunk)
	if err != nil {
		r := refuse(http.StatusNotFound, CodeUnknown, "Quest %s has no part %q.", quest, chunk)
		return "", Chunk{}, &r
	}
	st, err := x.State()
	if err != nil {
		r := refuse(http.StatusInternalServerError, CodeInternal, "The board could not be read: %v", err)
		return "", Chunk{}, &r
	}
	_, cv, _ := chunkView(st.Views, quest, chunk)
	return cv.State, c, nil
}

// pickChoiceChunk resolves the chunk a choice verb means: the named one, else the quest's chunk that waits for a choice.
func (d *Desk) pickChoiceChunk(x *Exec, quest, chunk string) (string, *Reply) {
	if chunk != "" {
		return chunk, nil
	}
	q, err := d.b.Quest(quest)
	if err != nil {
		r := refuse(http.StatusNotFound, CodeUnknown, "There is no quest %q.", quest)
		return "", &r
	}
	st, err := x.State()
	if err != nil {
		r := refuse(http.StatusInternalServerError, CodeInternal, "The board could not be read: %v", err)
		return "", &r
	}
	for _, c := range q.Chunks {
		if _, cv, ok := chunkView(st.Views, quest, c.ID); ok && cv.State == AwaitingChoice {
			return c.ID, nil
		}
	}
	r := refuse(http.StatusConflict, CodeNotChoosing, "%s is not waiting for an item choice.", q.Title)
	return "", &r
}

func (d *Desk) choiceKey(quest, chunk string) string { return ChunkKey(quest, chunk) }

// Choose records the player's pick and spends the reward on the runner side. The caller (the route) has checked that the
// body carried confirm:true. 202 with Pending; the result is in View.HandIn and the feed.
func (d *Desk) Choose(quest, chunk string, item uint32, nonce string) Reply {
	x, _, bad := d.gate()
	if bad != nil {
		return *bad
	}
	chunk, bad = d.pickChoiceChunk(x, quest, chunk)
	if bad != nil {
		return *bad
	}
	state, c, bad := d.choiceState(x, quest, chunk)
	if bad != nil {
		return *bad
	}
	base := Reply{Quest: quest, Chunk: chunk, State: string(state)}
	k := d.choiceKey(quest, chunk)
	// One lock holds the guard and the record, so two simultaneous requests cannot both pass.
	d.mu.Lock()
	if cur := d.choices[k]; cur != nil {
		d.mu.Unlock()
		if cur.item == item {
			base.OK, base.Already, base.Pending, base.Status, base.Reason = true, true, true, http.StatusAccepted, "That choice is already recorded."
			return base
		}
		return withBase(base, refuse(http.StatusConflict, CodeChoiceTaken, "A choice for %s is already recorded; cancel it first to pick another item.", d.title(quest)))
	}
	d.mu.Unlock()
	if state != AwaitingChoice {
		if state == Done {
			return withBase(base, refuse(http.StatusConflict, CodeNotChoosing, "%s is already done; the reward is used.", d.title(quest)))
		}
		return withBase(base, refuse(http.StatusConflict, CodeNotChoosing, "%s is not waiting for an item choice%s.", d.title(quest), whyState(state)))
	}
	if d.paused() {
		return withBase(base, refuse(http.StatusConflict, CodePaused, "The bot is paused; resume it to spend the reward."))
	}
	src := d.choiceSource()
	if src == nil {
		return withBase(base, refuse(http.StatusServiceUnavailable, CodeNoChoiceSource, "The item list is not available yet; try again in a moment."))
	}
	if rs, err := src.Reward(c.Choice); err == nil && !rs.Pending {
		return withBase(base, refuse(http.StatusConflict, CodeRewardSpent, "The game says this reward is already used."))
	}
	list, err := src.Candidates(c.Choice)
	if err != nil {
		return withBase(base, refuse(http.StatusServiceUnavailable, CodeNoChoiceSource, "The item list could not be read: %v", err))
	}
	if nonce == "" || nonce != nonceOf(quest, chunk, c.Choice, list.Items) {
		return withBase(base, refuse(http.StatusConflict, CodeListChanged, "The list of items changed since you opened it; look at it again and choose."))
	}
	cand, ok := hasCandidate(list.Items, item)
	if !ok {
		return withBase(base, refuse(http.StatusConflict, CodeNotCandidate, "That item cannot take this reward."))
	}
	ctx, cancel := context.WithCancel(d.cfg.Ctx)
	d.mu.Lock()
	if cur := d.choices[k]; cur != nil { // lost the race
		d.mu.Unlock()
		cancel()
		if cur.item == item {
			base.OK, base.Already, base.Pending, base.Status, base.Reason = true, true, true, http.StatusAccepted, "That choice is already recorded."
			return base
		}
		return withBase(base, refuse(http.StatusConflict, CodeChoiceTaken, "A choice for %s is already recorded; cancel it first to pick another item.", d.title(quest)))
	}
	run := &choiceRun{item: item, name: cand.Name, phase: "queued", cancel: cancel}
	d.choices[k] = run
	d.last = &HandInView{Quest: quest, Chunk: chunk, State: "running"}
	d.cache = nil
	d.mu.Unlock()
	if err := x.SetChoiceDeferred(quest, chunk, false); err != nil {
		x.o.Log("quest board: deferred flag not cleared", "chunk", k, "err", err)
	}
	go d.runChoice(ctx, x, src, quest, chunk, c, run)
	base.OK, base.Pending, base.Status, base.Reason = true, true, http.StatusAccepted, "Applying the reward to "+cand.Name+"."
	return base
}

// ChooseCancel clears a recorded choice that has not started (the player changed their mind before the hero reached the
// NPC). Refused already_applied once the spend was called.
func (d *Desk) ChooseCancel(quest, chunk string) Reply {
	x, _, bad := d.gate()
	if bad != nil {
		return *bad
	}
	chunk, bad = d.pickChoiceChunk(x, quest, chunk)
	if bad != nil {
		return *bad
	}
	base := Reply{Quest: quest, Chunk: chunk, State: string(AwaitingChoice)}
	k := d.choiceKey(quest, chunk)
	d.mu.Lock()
	run := d.choices[k]
	switch {
	case run == nil:
		d.mu.Unlock()
		base.OK, base.Already, base.Status, base.Reason = true, true, http.StatusOK, "No choice is recorded."
		return base
	case run.phase != "queued":
		d.mu.Unlock()
		return withBase(base, refuse(http.StatusConflict, CodeAlreadyApplied, "The reward is already being spent; it cannot be taken back."))
	}
	delete(d.choices, k)
	run.cancel()
	d.last, d.cache = nil, nil
	d.mu.Unlock()
	base.OK, base.Status, base.Reason = true, http.StatusOK, "Choice cleared. Nothing was spent."
	return base
}

// ChooseSkip defers the choice ("Decide later"). It never consumes the reward: no spend, no memory write, no dialogue.
func (d *Desk) ChooseSkip(quest, chunk string) Reply {
	x, st, bad := d.gate()
	if bad != nil {
		return *bad
	}
	chunk, bad = d.pickChoiceChunk(x, quest, chunk)
	if bad != nil {
		return *bad
	}
	state, _, bad := d.choiceState(x, quest, chunk)
	if bad != nil {
		return *bad
	}
	base := Reply{Quest: quest, Chunk: chunk, State: string(state)}
	if state != AwaitingChoice {
		return withBase(base, refuse(http.StatusConflict, CodeNotChoosing, "%s is not waiting for an item choice%s.", d.title(quest), whyState(state)))
	}
	d.mu.Lock()
	busy := d.choices[d.choiceKey(quest, chunk)] != nil
	used := d.spent[d.choiceKey(quest, chunk)]
	d.mu.Unlock()
	if src := d.choiceSource(); src != nil && !used {
		if c, err := d.b.Chunk(quest, chunk); err == nil {
			if rs, err := src.Reward(c.Choice); err == nil && !rs.Pending {
				used = true
			}
		}
	}
	if used {
		return withBase(base, refuse(http.StatusConflict, CodeRewardSpent, "The reward is already used; there is nothing to decide."))
	}
	if busy {
		return withBase(base, refuse(http.StatusConflict, CodeAlreadyApplied, "A choice is already in flight; wait for the result."))
	}
	plan, _, err := st.Load()
	if err != nil {
		return withBase(base, refuse(http.StatusInternalServerError, CodeInternal, "Could not read the plan: %v", err))
	}
	if rec, ok := plan.choice(Difficulties[x.diffNow()], quest, chunk); ok && rec.Deferred {
		base.OK, base.Already, base.Status, base.Reason = true, true, http.StatusOK, d.title(quest)+": you already decided to choose later."
		return base
	}
	if err := x.SetChoiceDeferred(quest, chunk, true); err != nil {
		return withBase(base, refuse(http.StatusInternalServerError, CodeInternal, "Could not save it: %v", err))
	}
	d.invalidate()
	base.OK, base.Status, base.Reason = true, http.StatusOK, "Decide later: the reward stays unused. You can choose an item at any time from the Journey page."
	return base
}

func (e *Exec) diffNow() int { e.mu.Lock(); defer e.mu.Unlock(); return e.env.Diff() }

// runChoice spends the reward: retries the spend while the hero is not at the NPC, verifies through the reward state a
// few frames later and gives the choice back to the player when the item is gone or the outcome is unclear.
func (d *Desk) runChoice(ctx context.Context, x *Exec, src ChoiceSource, quest, chunk string, c Chunk, run *choiceRun) {
	k := d.choiceKey(quest, chunk)
	npc := ""
	if c.Giver != nil {
		npc = c.Giver.NPC
	}
	finish := func(hv HandInView, line string) {
		d.mu.Lock()
		if d.choices[k] == run {
			delete(d.choices, k)
		}
		hv.Quest, hv.Chunk, hv.At = quest, chunk, d.cfg.Now().UTC().Format(time.RFC3339)
		d.last, d.cache = &hv, nil
		d.mu.Unlock()
		d.feed(line)
	}
	wait := func(dur time.Duration) bool {
		t := time.NewTimer(dur)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return false
		case <-t.C:
			return true
		}
	}
	for try := 0; try < choiceSpendTries; try++ {
		d.mu.Lock()
		if ctx.Err() != nil {
			d.mu.Unlock()
			return // cancelled while it was still queued: ChooseCancel did the cleanup
		}
		run.phase = "sent"
		d.mu.Unlock()
		err := src.Spend(ctx, c.Choice, run.item)
		var se SpendError
		code := ""
		if errors.As(err, &se) {
			code = se.Code
		}
		switch {
		case err == nil || code == "reward_unavailable":
			d.verifyChoice(x, src, quest, chunk, c, run, npc, finish, wait, code == "reward_unavailable")
			return
		case code == "not_in_range" || code == "cursor_busy":
			d.mu.Lock()
			run.phase = "queued" // nothing happened in the game yet: the player may still cancel
			d.mu.Unlock()
			if !wait(d.cfg.SpendRetry) {
				return
			}
		case code == "no_such_item" || code == "not_eligible":
			finish(HandInView{State: "failed", Reason: "the item is no longer available"},
				fmt.Sprintf("The item you picked (%s) is no longer in your pack. Choose again.", run.name))
			return
		default:
			why := "the game did not take it"
			if err != nil {
				why = err.Error()
			}
			finish(HandInView{State: "failed", Reason: why}, fmt.Sprintf("%s could not use your reward on %s: %s. Choose again.", orWord(npc, "The NPC"), run.name, why))
			return
		}
	}
	finish(HandInView{State: "failed", Reason: "the hero did not reach the NPC"},
		fmt.Sprintf("%s could not reach %s to use your reward. Choose again.", "The hero", orWord(npc, "the NPC")))
}

// verifyChoice is the step after `spent`: the fork's verb replies spent when the messages were sent, so the board reads the
// game's reward state a few frames later before it treats the reward as consumed.
func (d *Desk) verifyChoice(x *Exec, src ChoiceSource, quest, chunk string, c Chunk, run *choiceRun, npc string, finish func(HandInView, string), wait func(time.Duration) bool, refused bool) {
	for i := 0; i < choiceVerifyTries; i++ {
		if !wait(d.cfg.VerifyWait) {
			return
		}
		rs, err := src.Reward(c.Choice)
		switch {
		case errors.Is(err, ErrRewardUnknown):
			// The build cannot read it: the quest bit decides. The run goes back to choosing; evidence closes it when the bit lands.
			finish(HandInView{State: "confirming", Reason: "The reward was sent; waiting for the game to confirm it."},
				fmt.Sprintf("%s used your reward on %s; waiting for the game to confirm it.", orWord(npc, "The NPC"), run.name))
			return
		case err != nil:
			continue
		case rs.Granted && !rs.Pending:
			d.mu.Lock()
			d.spent[d.choiceKey(quest, chunk)] = true
			d.mu.Unlock()
			finish(HandInView{State: "done"}, fmt.Sprintf("%s used your reward on %s.", orWord(npc, "The NPC"), run.name))
			return
		}
	}
	why := "the game has not confirmed it and the reward still reads unspent"
	if refused {
		why = "the game says the reward was used, but the state does not show it yet"
	}
	finish(HandInView{State: "failed", Reason: why}, fmt.Sprintf("%s: your reward is still available. Choose again.", capFirst(why)))
}

func orWord(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func capFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// choiceViewFor builds View.Choice for the chunk that waits (nil when the game says the reward is used).
func (d *Desk) choiceViewFor(qv QuestView, cv ChunkView, plan Plan, diff int) *ChoiceView {
	c, err := d.b.Chunk(qv.ID, cv.ID)
	if err != nil || c.Choice == "" {
		return nil
	}
	k := d.choiceKey(qv.ID, cv.ID)
	d.mu.Lock()
	spent := d.spent[k]
	run := d.choices[k]
	d.mu.Unlock()
	if spent {
		return nil // verified spent; the quest word follows
	}
	v := &ChoiceView{Quest: qv.ID, QuestTitle: qv.Title, Chunk: cv.ID, Service: c.Choice, Permanent: true, HintNote: choiceHintNote,
		Candidates: []Candidate{}, Reward: "unknown"}
	if c.Giver != nil {
		v.NPC = c.Giver.NPC
	}
	who := orWord(v.NPC, "The NPC")
	v.Prompt = fmt.Sprintf(servicePrompt[c.Choice], who)
	if rec, ok := plan.choice(Difficulties[diff], qv.ID, cv.ID); ok {
		v.Deferred = rec.Deferred
		if !rec.Notified.IsZero() {
			t := rec.Notified
			v.Since = &t
		}
	}
	if run != nil {
		v.Chosen = &ChosenView{Item: run.item, Phase: run.phase}
	}
	src := d.choiceSource()
	if src == nil {
		v.Error = "The item list is not available yet."
		return v
	}
	if rs, err := src.Reward(c.Choice); err == nil {
		if !rs.Pending {
			return nil // the game says it is used
		}
		v.Reward = "unspent"
	}
	list, err := src.Candidates(c.Choice)
	if err != nil {
		v.Error = "The item list could not be read: " + err.Error()
		return v
	}
	if list.Items != nil {
		v.Candidates = list.Items
	}
	v.Stale = list.Stale
	if !list.AsOf.IsZero() {
		t := list.AsOf.UTC()
		v.AsOf = &t
	}
	v.Nonce = nonceOf(qv.ID, cv.ID, c.Choice, v.Candidates)
	if len(v.Candidates) == 0 {
		v.Empty = emptyWords[c.Choice]
	}
	return v
}

var emptyWords = map[string]string{
	ServiceImbue:       "Nothing in your pack can take this reward (needs a normal or superior item without sockets). The quest stays open; pick something up and this card returns.",
	ServiceSockets:     "Nothing in your pack can take sockets (needs an item that is not socketed yet and has room for them). The quest stays open; pick something up and this card returns.",
	ServicePersonalize: "Nothing in your pack can be personalized (needs a magic, rare, set, unique or crafted item that is not personalized yet). The quest stays open; pick something up and this card returns.",
}

// choiceNeed is the Needs-you row of a choice that waits (not a deferred one).
func choiceNeed(c *ChoiceView) NeedRow {
	who := orWord(c.NPC, "The quest giver")
	return NeedRow{ID: "quest:choice:" + c.Quest + "/" + c.Chunk, Kind: "quest_choice", Sev: "event",
		Text: fmt.Sprintf("%s is waiting for your choice: pick the item for %s", who, c.QuestTitle),
		Actions: []Verb{
			{Label: "Choose an item", Post: QuestRoute(c.Quest, "choose"), Body: map[string]any{"chunk": c.Chunk}},
			{Label: "Decide later", Post: QuestRoute(c.Quest, "choose/skip"), Body: map[string]any{"chunk": c.Chunk}},
		}}
}

// choiceWaitingLines is the Return screen's list of choices that wait for the player now (current state, not a reminder).
func choiceWaitingLines(v View) []string {
	if v.Choice == nil || v.Choice.Deferred {
		return nil
	}
	c := v.Choice
	return []string{"Waiting for your choice: " + c.QuestTitle + ": pick the item " + orWord(c.NPC, "the quest giver") + " uses."}
}
