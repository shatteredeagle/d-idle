package talk

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/quest"
	"d2lod-bot/internal/task"
	"d2lod-bot/internal/town"
)

// refusal is a rule refusal as d2dctl.VerbRefusal reports it.
type refusal struct{ code string }

func (r refusal) Error() string       { return "refused (" + r.code + ")" }
func (r refusal) RuleRefusal() bool   { return true }
func (r refusal) RefusalCode() string { return r.code }

// fakeVerbs is the fork's quest verbs over a scripted NPC: each open takes the next state of opens (the last repeats).
type fakeVerbs struct {
	fakeIn
	opens    []input.QuestTalk
	cur      input.QuestTalk
	talks    []uint32
	heard    []int
	served   []uint32
	ends     int
	talkErr  error
	serveErr error
	never    bool // the talk never opens (the walk does not arrive)
	texts    map[int]string
	onClose  func() // the talk-closed hooks (a reward paid)
}

func (f *fakeVerbs) TalkTo(npc uint32) (int, error) {
	if f.talkErr != nil {
		return -1, f.talkErr
	}
	f.talks = append(f.talks, npc)
	idx := int(npc & 0xff)
	if !f.never {
		k := len(f.talks) - 1
		if k >= len(f.opens) {
			k = len(f.opens) - 1
		}
		f.cur = f.opens[k]
		f.cur.Talk = idx
	}
	return idx, nil
}
func (f *fakeVerbs) TalkState() (input.QuestTalk, error) { return f.cur, nil }
func (f *fakeVerbs) Hear(s int) error {
	f.heard = append(f.heard, s)
	f.shut()
	return nil
}
func (f *fakeVerbs) EndTalk() error { f.ends++; f.shut(); return nil }
func (f *fakeVerbs) Serve(item uint32) error {
	if f.serveErr != nil {
		return f.serveErr
	}
	f.served = append(f.served, item)
	f.cur.Phase = "none"
	return nil
}
func (f *fakeVerbs) Texts(ids ...int) (map[int]string, error) { return f.texts, nil }
func (f *fakeVerbs) shut() {
	if f.cur.Open() && f.onClose != nil {
		f.onClose()
	}
	f.cur = input.QuestTalk{Talk: -1, Phase: "none"}
}

type verbReader struct {
	d2.StateReader
	p    *d2.Player
	mons []d2.Unit
}

func (r *verbReader) Snapshot() (*d2.Snapshot, error) {
	return &d2.Snapshot{Player: r.p, Monsters: r.mons}, nil
}

// verbServices adds the town's verb services to fakeServices: the World's serve is apply on item 42 (or the choice).
type verbServices struct {
	fakeServices
	want []uint32
}

func (s *verbServices) ImbueVerb(ctx context.Context, w town.ImbueWant, apply town.ServiceVerb) (town.ServiceReport, error) {
	s.want = append(s.want, w.Item)
	item := w.Item
	if item == 0 {
		item = 42
	}
	return town.ServiceReport{}, apply(ctx, quest.Charsi, item)
}
func (s *verbServices) SocketVerb(ctx context.Context, w town.SocketWant, apply town.ServiceVerb) (town.ServiceReport, error) {
	return town.ServiceReport{}, apply(ctx, quest.Larzuk, 43)
}

var greeting = input.QuestTalk{Phase: "speech", Lines: []input.QuestLine{{String: 100, Greet: true, Title: 101}}}

// verbRig is rig with the quest verbs: caps lists input.quest-talk unless caps is given, the knob at its default.
func verbRig(class d2.Class, fv *fakeVerbs, svc *verbServices, caps ...string) (Adapter, *d2.Player, *env.Tuning) {
	if caps == nil {
		caps = []string{input.CapQuestTalk}
	}
	p := &d2.Player{Class: class}
	tune := env.DefaultTuning()
	mons := []d2.Unit{}
	for i, c := range []int{quest.Akara, quest.Charsi, quest.Kashya, quest.CainTown, quest.Larzuk} {
		mons = append(mons, d2.Unit{ID: 0x10000000 + uint32(i+1), Class: c, Mode: 1, X: 10 * i, Y: 5})
	}
	e := &env.Env{
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		Read:    &verbReader{p: p, mons: mons},
		In:      fv,
		Clock:   &fakeClock{t: time.Unix(1000, 0)},
		Tune:    &tune,
		Planner: &input.Planner{CapsFn: func() []string { return caps }},
	}
	return Adapter{T: svc, E: e, Status: testStatus}, p, &tune
}

// The Den reward by verb: one quest talk, the greeting pays as the talk closes, no click. Two builds.
func TestVerbDenRewardTwoBuilds(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		SetRespecSeen(false)
		fv := &fakeVerbs{opens: []input.QuestTalk{greeting}}
		svc := &verbServices{}
		d, p, _ := verbRig(class, fv, svc)
		fv.onClose = func() { p.SkillPoints++ }
		if err := d.Talk(context.Background(), task.NPCAkara, "reward"); err != nil {
			t.Fatalf("%v: %v", class, err)
		}
		if len(fv.talks) != 1 || fv.talks[0] != 0x10000001 || len(fv.heard) != 0 || len(svc.opened) != 0 || !RespecSeen() {
			t.Fatalf("%v: talks %x heard %v clicks %v respec %v", class, fv.talks, fv.heard, svc.opened, RespecSeen())
		}
	}
	SetRespecSeen(false)
}

// No greeting: the one topic is heard. Several topics: the one whose title (read at run time) is the path's row; none
// matching fails visibly with no click.
func TestVerbTopics(t *testing.T) {
	topics := input.QuestTalk{Phase: "menu", Lines: []input.QuestLine{{String: 200, Title: 201}, {String: 210, Title: 211}}}
	fv := &fakeVerbs{opens: []input.QuestTalk{{Phase: "menu", Lines: []input.QuestLine{{String: 300, Title: 301}}}}}
	d, _, _ := verbRig(d2.Sorceress, fv, &verbServices{})
	if err := d.Talk(context.Background(), task.NPCCharsi, "quest"); err != nil || len(fv.heard) != 1 || fv.heard[0] != 300 {
		t.Fatalf("one topic: %v %v", err, fv.heard)
	}
	fv = &fakeVerbs{opens: []input.QuestTalk{topics}, texts: map[int]string{201: "Sisters", 211: "ÿc4Den of Evil"}}
	svc := &verbServices{}
	d, _, _ = verbRig(d2.Paladin, fv, svc)
	if err := d.Talk(context.Background(), task.NPCAkara, "quest"); err != nil || len(fv.heard) != 1 || fv.heard[0] != 210 {
		t.Fatalf("named topic: %v %v", err, fv.heard)
	}
	fv = &fakeVerbs{opens: []input.QuestTalk{topics}, texts: map[int]string{201: "a", 211: "b"}}
	d, _, _ = verbRig(d2.Paladin, fv, svc)
	err := d.Talk(context.Background(), task.NPCAkara, "quest")
	if err == nil || !strings.Contains(err.Error(), "none is Den of Evil") || len(fv.heard) != 0 || len(svc.opened) != 0 || fv.cur.Open() {
		t.Fatalf("no match: %v heard %v clicks %v open %v", err, fv.heard, svc.opened, fv.cur.Open())
	}
}

// Charsi's imbue by verb: the greeting takes a talk, the second talk opens the menu, the chosen item is served; the
// click imbue never runs. The player's choice reaches the town as ImbueWant.Item.
func TestVerbImbueService(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		menu := input.QuestTalk{Phase: "menu", Service: true}
		fv := &fakeVerbs{opens: []input.QuestTalk{greeting, menu}}
		svc := &verbServices{}
		d, _, _ := verbRig(class, fv, svc)
		if err := d.Talk(context.Background(), task.NPCCharsi, "imbue:77"); err != nil {
			t.Fatalf("%v: %v", class, err)
		}
		if len(fv.talks) != 2 || len(fv.served) != 1 || fv.served[0] != 77 || svc.want[0] != 77 || svc.imbues != 0 || len(svc.opened) != 0 || fv.cur.Open() {
			t.Fatalf("%v: talks %d served %v want %v clicks %d/%v", class, len(fv.talks), fv.served, svc.want, svc.imbues, svc.opened)
		}
	}
}

// A rule refusal after the talk opened fails the step with its reason: no click retry of the one-time reward.
func TestVerbRefusalFailsVisibly(t *testing.T) {
	fv := &fakeVerbs{opens: []input.QuestTalk{{Phase: "menu", Service: true}}, serveErr: refusal{"refused"}}
	svc := &verbServices{}
	d, _, _ := verbRig(d2.Paladin, fv, svc)
	err := d.Talk(context.Background(), task.NPCCharsi, "imbue:best")
	if err == nil || !input.IsRuleRefusal(err) || input.RefusalCode(err) != "refused" || svc.imbues != 0 || len(svc.opened) != 0 {
		t.Fatalf("err %v imbues %d clicks %v", err, svc.imbues, svc.opened)
	}
	if fv.cur.Open() {
		t.Fatal("the talk was left open")
	}
	// A rule refusal before the talk opened that a click would meet too (no menu) does not click either.
	fv = &fakeVerbs{talkErr: refusal{"nomenu"}}
	d, _, _ = verbRig(d2.Sorceress, fv, svc)
	if err := d.Talk(context.Background(), task.NPCKashya, "reward"); err == nil || len(svc.opened) != 0 {
		t.Fatalf("nomenu: %v clicks %v", err, svc.opened)
	}
}

// Before the talk opened, a failure that is not a game rule falls back to the click dialogue: an older build (unknown
// verb), a busy NPC that stays busy, a talk that never opens (closed again so nothing opens behind the clicks).
func TestVerbFallsBackToClicks(t *testing.T) {
	for name, fv := range map[string]*fakeVerbs{
		"unknown": {talkErr: errors.New("err unknown verb quest")},
		"busy":    {talkErr: refusal{"busy"}},
		"never":   {opens: []input.QuestTalk{greeting}, never: true},
	} {
		svc := &verbServices{}
		d, _, _ := verbRig(d2.Paladin, fv, svc)
		if err := d.Talk(context.Background(), task.NPCKashya, "reward"); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(svc.opened) != 1 || svc.opened[0] != quest.Kashya {
			t.Fatalf("%s: click path not used: %v", name, svc.opened)
		}
		if name == "never" && fv.ends == 0 {
			t.Fatal("never: the pending talk was not closed before the clicks")
		}
	}
}

// Caps without input.quest-talk, the knob at 0, and a travel row all click; the verbs are not touched.
func TestVerbOffPaths(t *testing.T) {
	fv := &fakeVerbs{opens: []input.QuestTalk{greeting}}
	svc := &verbServices{}
	d, _, _ := verbRig(d2.Sorceress, fv, svc, "input.buy")
	if err := d.Talk(context.Background(), task.NPCKashya, "reward"); err != nil || len(fv.talks) != 0 || len(svc.opened) != 1 {
		t.Fatalf("caps missing: %v talks %d clicks %v", err, len(fv.talks), svc.opened)
	}
	svc = &verbServices{}
	d, _, tune := verbRig(d2.Paladin, fv, svc)
	tune.Quests.TalkVerb = 0
	if err := d.Talk(context.Background(), task.NPCCharsi, "imbue:best"); err != nil || len(fv.talks) != 0 || svc.imbues != 1 {
		t.Fatalf("knob 0: %v talks %d imbues %d", err, len(fv.talks), svc.imbues)
	}
	svc = &verbServices{}
	d, p, _ := verbRig(d2.Sorceress, fv, svc)
	p.Act = 0
	_ = d.Talk(context.Background(), task.NPCWarriv, "go east")
	if len(fv.talks) != 0 || len(svc.opened) != 1 {
		t.Fatalf("travel row: talks %d clicks %v", len(fv.talks), svc.opened)
	}
}

func TestServicePick(t *testing.T) {
	for _, c := range []struct {
		npc, pick, kind string
		item            uint32
		ok              bool
	}{
		{task.NPCCharsi, "imbue:best", "imbue", 0, true},
		{task.NPCCharsi, "imbue:12", "imbue", 12, true},
		{task.NPCCharsi, "imbue", "", 0, false}, // the plain talk (the Malus hand-in)
		{task.NPCCharsi, "imbue:x", "", 0, false},
		{task.NPCLarzuk, "sockets", "sockets", 0, true},
		{task.NPCLarzuk, "sockets:9", "sockets", 9, true},
		{task.NPCAkara, "imbue:best", "", 0, false},
	} {
		k, it, ok := servicePick(c.npc, c.pick)
		if k != c.kind || it != c.item || ok != c.ok {
			t.Errorf("%s %q: %q %d %v", c.npc, c.pick, k, it, ok)
		}
	}
	if got := stripColor("ÿc4Den\xffc1 x"); got != "Den x" {
		t.Errorf("stripColor: %q", got)
	}
}
