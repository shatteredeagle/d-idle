package talk

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
	"d2lod-bot/internal/town"
	"d2lod-bot/internal/town/sim"
)

// itemIn is the sim's input plus the fork's item service verbs over the sim world: the game's range rule (the hero must stand
// within rangeMax subtiles of the NPC), the eligibility, the effect on the item and the reward bits (FakeItemService).
// script lists answers a service gives before the game's own rules do (a swallowed spend, a busy cursor, a transport error).
type itemIn struct {
	*sim.Input
	w        *sim.World
	fake     *input.FakeItemService
	rangeMax float64
	attempts []string
	script   map[string][]error
}

var npcOf = map[string]int{input.ServiceImbue: 154, input.ServiceSocket: 511, input.ServicePersonalize: 512}

func (i *itemIn) SpendReward(service string, item uint32) error {
	i.attempts = append(i.attempts, service)
	if q := i.script[service]; len(q) > 0 {
		i.script[service] = q[1:]
		if q[0] != nil {
			return q[0]
		}
	}
	var npc d2.Unit
	for _, m := range i.w.Mons {
		if m.Class == npcOf[service] {
			npc = m
		}
	}
	dx, dy := float64(npc.X-i.w.Player.X), float64(npc.Y-i.w.Player.Y)
	if dx*dx+dy*dy > i.rangeMax*i.rangeMax {
		return input.Refusal(input.ItemNotInRange)
	}
	var it *d2.Unit
	for k := range i.w.Items {
		if i.w.Items[k].ID == item {
			it = &i.w.Items[k]
		}
	}
	if it == nil {
		return input.Refusal(input.ItemNoSuchItem)
	}
	if err := i.fake.SpendReward(service, item); err != nil {
		return err
	}
	switch service {
	case input.ServiceImbue:
		it.Item.Quality = d2.QualityRare
	case input.ServiceSocket:
		it.Item.Flags |= d2.FlagSocketed
	}
	return nil
}

func (i *itemIn) RewardStates() ([]input.RewardState, error) { return i.fake.RewardStates() }

type simReader struct {
	d2.StateReader
	w *sim.World
}

func (r simReader) Snapshot() (*d2.Snapshot, error) { return r.w.Snapshot() }

type choiceRig struct {
	r   *sim.Rig
	t   *town.Town
	in  *itemIn
	ch  Choices
	svc *fakeServices
}

// newChoiceRig builds a town of the service's act on a sim world: the NPCs, a hero 60 subtiles from them, the verbs on.
func newChoiceRig(t *testing.T, class d2.Class, act int, caps ...string) *choiceRig {
	geartest.Need(t)
	r := sim.NewRig(t)
	w := r.W
	w.Player.Class, w.Player.Gold = class, 3000
	w.Player.Strength, w.Player.Dexterity = 120, 120
	if act == 5 {
		w.Player.Area, w.Player.Act = 109, 4
		w.AddNPC(511, 5100, 5030)
		w.AddNPC(512, 5110, 5040)
		w.Player.X, w.Player.Y = 5160, 5100
	} else {
		w.AddNPC(154, 5984, 4922)
		w.Lines = map[int]int{154: 4}
		w.Services = map[int]map[int]string{154: {2: "imbue"}}
		w.Player.X, w.Player.Y = 6044, 4982
	}
	tw := town.New(r.Env, r.Mv)
	tw.UseSource(town.Source{Snapshot: w.Snapshot, Items: w.AllItems, Owner: w.Owner, Stats: w.UnitStats})
	in := &itemIn{Input: r.In, w: w, fake: input.NewFakeItemService(), rangeMax: 12, script: map[string][]error{}}
	r.Env.In = in
	r.Env.Read = simReader{w: w}
	if caps == nil {
		caps = []string{input.CapItemService}
	}
	r.Env.Planner = &input.Planner{CapsFn: func() []string { return caps }}
	svc := &fakeServices{}
	ad := Adapter{T: svc, E: r.Env, Status: testStatus}
	return &choiceRig{r: r, t: tw, in: in, svc: svc, ch: Choices{A: ad, cs: tw}}
}

func (c *choiceRig) put(code string, q, x, y int) d2.Unit {
	u := c.r.W.NewItem(code, q)
	u.Item.ILvl = 40
	return c.r.W.Put(u, d2.ContInventory, x, y)
}

func (c *choiceRig) unit(id uint32) *d2.Unit {
	for i := range c.r.W.Items {
		if c.r.W.Items[i].ID == id {
			return &c.r.W.Items[i]
		}
	}
	return nil
}

func spendCode(err error) string {
	var se questboard.SpendError
	if errors.As(err, &se) {
		return se.Code
	}
	return ""
}

type svcCase struct {
	service string
	verb    string
	act     int
	code    string
	quality int
}

var svcCases = []svcCase{
	{questboard.ServiceImbue, input.ServiceImbue, 1, "qui", d2.QualityNormal},
	{questboard.ServiceSockets, input.ServiceSocket, 5, "qui", d2.QualityNormal},
	{questboard.ServicePersonalize, input.ServicePersonalize, 5, "ssd", d2.QualityMagic},
}

// The three services on two builds: the candidate list reaches the board's shape, the hero is out of range, the first ask is
// refused not_in_range, the bot walks to the NPC and asks again, the game spends and the reward state reads granted.
func TestSpendByVerbWalksToTheNPCAndRetries(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, sc := range svcCases {
			c := newChoiceRig(t, class, sc.act)
			it := c.put(sc.code, sc.quality, 0, 0)
			list, err := c.ch.Candidates(sc.service)
			if err != nil || len(list.Items) != 1 || list.Items[0].Item != it.ID || list.Stale {
				t.Fatalf("%v %s: candidates %+v %v", class, sc.service, list, err)
			}
			cand := list.Items[0]
			switch sc.service {
			case questboard.ServiceImbue:
				if cand.Hint == nil || cand.Adds.Text == "" {
					t.Fatalf("%v: imbue card %+v", class, cand)
				}
			case questboard.ServiceSockets:
				if cand.Adds.Sockets < 1 {
					t.Fatalf("%v: sockets card %+v", class, cand)
				}
			case questboard.ServicePersonalize:
				if cand.Hint != nil || cand.Adds.NewName == "" {
					t.Fatalf("%v: personalize card %+v", class, cand)
				}
			}
			if rs, err := c.ch.Reward(sc.service); err != nil || !rs.Pending || rs.Granted {
				t.Fatalf("%v %s: reward before: %+v %v", class, sc.service, rs, err)
			}
			if err := c.ch.Spend(context.Background(), sc.service, it.ID); err != nil {
				t.Fatalf("%v %s: %v", class, sc.service, err)
			}
			if len(c.in.attempts) != 2 || len(c.in.fake.Calls) != 1 || c.in.fake.Calls[0] == "" {
				t.Fatalf("%v %s: attempts %v calls %v (want a refused ask, a walk, one spend)", class, sc.service, c.in.attempts, c.in.fake.Calls)
			}
			if len(c.r.Mv.Calls) == 0 {
				t.Fatalf("%v %s: the hero did not walk", class, sc.service)
			}
			if rs, _ := c.ch.Reward(sc.service); rs.Pending || !rs.Granted {
				t.Fatalf("%v %s: reward after: %+v", class, sc.service, rs)
			}
			got := c.unit(it.ID).Item
			if sc.service == questboard.ServiceImbue && got.Quality != d2.QualityRare || sc.service == questboard.ServiceSockets && !got.Socketed() {
				t.Fatalf("%v %s: the world item did not change: %+v", class, sc.service, got)
			}
		}
	}
}

// A walk that does not bring the hero into range gives the board a not_in_range to retry on its timer; the next Spend walks
// again (a hero already beside the NPC does not walk twice). Nothing was spent.
func TestSpendNotInRangeStaysRefused(t *testing.T) {
	c := newChoiceRig(t, d2.Sorceress, 1)
	c.in.rangeMax = 0.5
	it := c.put("qui", d2.QualityNormal, 0, 0)
	for i := 0; i < 2; i++ {
		err := c.ch.Spend(context.Background(), questboard.ServiceImbue, it.ID)
		if spendCode(err) != input.ItemNotInRange {
			t.Fatalf("try %d: %v", i, err)
		}
	}
	if len(c.in.fake.Calls) != 0 || c.in.fake.States[input.ServiceImbue].Granted {
		t.Fatalf("the reward was spent out of range: %v", c.in.fake.Calls)
	}
	if len(c.r.Mv.Calls) != 1 || len(c.in.attempts) != 4 {
		t.Fatalf("one walk (the hero then stands at the NPC), two asks per try: walks %v asks %v", c.r.Mv.Calls, c.in.attempts)
	}
}

// The game's other answers come back as typed refusals; none spends the reward.
func TestSpendRefusalsAreTyped(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, code := range []string{input.ItemCursorBusy, input.ItemNotEligible, input.ItemNoSuchItem, input.ItemRewardUnavailable} {
			c := newChoiceRig(t, class, 1)
			it := c.put("qui", d2.QualityNormal, 0, 0)
			c.in.rangeMax = 10000
			c.in.script[input.ServiceImbue] = []error{input.Refusal(code)}
			err := c.ch.Spend(context.Background(), questboard.ServiceImbue, it.ID)
			if spendCode(err) != code {
				t.Fatalf("%v %s: got %v", class, code, err)
			}
			if c.in.fake.States[input.ServiceImbue].Granted {
				t.Fatalf("%v %s: spent", class, code)
			}
			// busy cursor: the board waits and asks again; the second ask goes through
			if code == input.ItemCursorBusy {
				if err := c.ch.Spend(context.Background(), questboard.ServiceImbue, it.ID); err != nil {
					t.Fatalf("%v: retry after cursor_busy: %v", class, err)
				}
			}
		}
	}
}

// reward_unavailable from the game itself: the reward was spent before (a second tab, a restart); the reads agree.
func TestSpendRewardUnavailableFromTheGame(t *testing.T) {
	c := newChoiceRig(t, d2.Paladin, 5)
	it := c.put("qui", d2.QualityNormal, 0, 0)
	c.in.rangeMax = 10000
	c.in.fake.States[input.ServiceSocket] = input.RewardState{Service: input.ServiceSocket, Granted: true}
	err := c.ch.Spend(context.Background(), questboard.ServiceSockets, it.ID)
	if spendCode(err) != input.ItemRewardUnavailable {
		t.Fatalf("got %v", err)
	}
	if rs, _ := c.ch.Reward(questboard.ServiceSockets); rs.Pending || !rs.Granted {
		t.Fatalf("%+v", rs)
	}
}

// An item that left the pack, or no longer fits, is no_such_item before any verb is sent: the reward is not at risk.
func TestSpendItemGoneSendsNothing(t *testing.T) {
	c := newChoiceRig(t, d2.Sorceress, 1)
	it := c.put("qui", d2.QualityNormal, 0, 0)
	c.unit(it.ID).Item.Quality = d2.QualityMagic // it was identified/changed since the page loaded
	if err := c.ch.Spend(context.Background(), questboard.ServiceImbue, it.ID); spendCode(err) != input.ItemNoSuchItem {
		t.Fatalf("magic: %v", err)
	}
	if err := c.ch.Spend(context.Background(), questboard.ServiceImbue, 424242); spendCode(err) != input.ItemNoSuchItem {
		t.Fatalf("gone: %v", err)
	}
	if len(c.in.attempts) != 0 {
		t.Fatalf("a verb was sent: %v", c.in.attempts)
	}
}

// A worn pick is taken off before the verb (the verb needs a pack item); the card warned about it.
func TestSpendTakesAWornPickOff(t *testing.T) {
	c := newChoiceRig(t, d2.Paladin, 1)
	c.in.rangeMax = 10000
	w := c.r.W.Add("ssd", d2.ContEquipment, 0, 0)
	c.r.W.Items[len(c.r.W.Items)-1].Item.Body = d2.BodyRHand
	list, _ := c.ch.Candidates(questboard.ServiceImbue)
	if len(list.Items) != 1 || list.Items[0].Where != "worn" || len(list.Items[0].Warns) == 0 {
		t.Fatalf("%+v", list)
	}
	if err := c.ch.Spend(context.Background(), questboard.ServiceImbue, w.ID); err != nil {
		t.Fatal(err)
	}
	if got := c.unit(w.ID).Item; got.Where != d2.ContInventory || got.Quality != d2.QualityRare {
		t.Fatalf("%+v", got)
	}
}

// A transport failure (not a game rule) falls back to the dialogue flow for imbue and sockets; personalize has no dialogue
// flow and says so.
func TestSpendFallsBackToTheDialogue(t *testing.T) {
	boom := errors.New("transport closed")
	for _, sc := range svcCases {
		c := newChoiceRig(t, d2.Sorceress, sc.act)
		it := c.put(sc.code, sc.quality, 0, 0)
		c.in.script[sc.verb] = []error{boom}
		err := c.ch.Spend(context.Background(), sc.service, it.ID)
		switch sc.service {
		case questboard.ServicePersonalize:
			if !errors.Is(err, ErrNoDialogue) {
				t.Fatalf("personalize: %v", err)
			}
		default:
			if err != nil || c.svc.imbues+c.svc.sockets != 1 {
				t.Fatalf("%s: err %v imbues %d sockets %d", sc.service, err, c.svc.imbues, c.svc.sockets)
			}
		}
	}
}

// Without the cap the dialogue flow carries the spend and the reward state is unknown (the board then trusts the quest bit).
func TestNoCapUsesTheDialogueFlow(t *testing.T) {
	c := newChoiceRig(t, d2.Paladin, 1, input.CapQuestTalk)
	it := c.put("qui", d2.QualityNormal, 0, 0)
	if err := c.ch.Spend(context.Background(), questboard.ServiceImbue, it.ID); err != nil || c.svc.imbues != 1 || len(c.in.attempts) != 0 {
		t.Fatalf("err %v imbues %d verbs %v", err, c.svc.imbues, c.in.attempts)
	}
	if _, err := c.ch.Reward(questboard.ServiceImbue); !errors.Is(err, questboard.ErrRewardUnknown) {
		t.Fatalf("reward: %v", err)
	}
}

// A restart while the choice waits: a fresh source over the same game lists the same items with the same ids (so the page's
// nonce still matches), the reward still reads pending, and once a spend landed the new source reads it granted.
func TestRestartWhileWaiting(t *testing.T) {
	c := newChoiceRig(t, d2.Sorceress, 1)
	c.in.rangeMax = 10000
	it := c.put("qui", d2.QualityNormal, 0, 0)
	c.put("cap", d2.QualityNormal, 4, 0)
	before, _ := c.ch.Candidates(questboard.ServiceImbue)
	again := Choices{A: c.ch.A, cs: c.t} // the process restarted: nothing of the old source is kept
	after, err := again.Candidates(questboard.ServiceImbue)
	if err != nil || len(after.Items) != len(before.Items) {
		t.Fatalf("%v %+v", err, after)
	}
	for i := range after.Items {
		if after.Items[i].Item != before.Items[i].Item || after.Items[i].Name != before.Items[i].Name {
			t.Fatalf("list changed over a restart: %+v vs %+v", before.Items, after.Items)
		}
	}
	if rs, _ := again.Reward(questboard.ServiceImbue); !rs.Pending {
		t.Fatalf("reward not pending after restart: %+v", rs)
	}
	if err := c.ch.Spend(context.Background(), questboard.ServiceImbue, it.ID); err != nil {
		t.Fatal(err)
	}
	if rs, _ := again.Reward(questboard.ServiceImbue); rs.Pending || !rs.Granted {
		t.Fatalf("a spend that landed before the restart reads %+v", rs)
	}
	// the second spend of the same reward is refused by the game itself
	if err := again.Spend(context.Background(), questboard.ServiceImbue, c.put("cap", d2.QualityNormal, 8, 0).ID); spendCode(err) != input.ItemRewardUnavailable {
		t.Fatalf("second spend: %v", err)
	}
}

// A step that carries a choice pick never chooses: nothing is clicked or sent.
func TestChoicePickIsRefusedByTheStep(t *testing.T) {
	c := newChoiceRig(t, d2.Sorceress, 1)
	for _, p := range [][2]string{{"Charsi", "imbue:choose"}, {"Larzuk", "sockets:choose"}, {"Anya", "personalize:choose"}} {
		if err := c.ch.A.Talk(context.Background(), p[0], p[1]); !errors.Is(err, ErrChoiceNeeded) {
			t.Fatalf("%v: %v", p, err)
		}
	}
	if len(c.svc.opened) != 0 || len(c.in.attempts) != 0 || len(c.r.W.Clicks) != 0 {
		t.Fatalf("something was sent: opened %v verbs %v clicks %v", c.svc.opened, c.in.attempts, c.r.W.Clicks)
	}
}

// The quest data flags the three item service chunks as the player's choice, with the NPC the bot walks to.
func TestChoiceChunksInTheQuestData(t *testing.T) {
	b, err := questboard.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []struct{ quest, chunk, service, npc string }{
		{"tools_of_the_trade", "malus", questboard.ServiceImbue, task.NPCCharsi},
		{"siege_harrogath", "shenk", questboard.ServiceSockets, task.NPCLarzuk},
		{"betrayal_harrogath", "nihlathak", questboard.ServicePersonalize, task.NPCAnya},
	} {
		c, err := b.Chunk(w.quest, w.chunk)
		if err != nil || c.Choice != w.service || c.Giver == nil || c.Giver.NPC != w.npc || c.Ends != "handin" {
			t.Errorf("%s/%s: %+v %v", w.quest, w.chunk, c, err)
		}
	}
}
