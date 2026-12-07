package talk

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/task"
	"d2lod-bot/internal/town"
)

// The quest talk by the fork's quest verbs (owner decision 2026-12-07, docs/design/quest-verbs-and-ui-text-2026-12-07.md
// card Q3/Q4): quest talk opens the NPC's talk (a greeting is heard as it opens: the Den given, the Den paid), quest hear
// takes a Talk topic, quest close shuts the talk, quest service asks Charsi's imbue or Larzuk's sockets on a chosen item.
// The same client messages as the clicks; nothing is written and nothing is claimed that the tap did not ask for: one
// talk per call, one greeting per talk (E6), a topic only when the step needs one.
//
// Used when the connected d2d lists input.quest-talk and the knob quests.talkVerb is 1. The click dialogue stays the
// fallback: any failure before the talk opened that is not a game rule (an older build, a joined game, the NPC not in
// the snapshot, a talk that never opened) clicks instead. After the talk opened, or on a rule refusal (no menu, the
// service does not take the item), the step fails with the reason and the quest board's own attempts and park apply.

// Poll and waits of the verb talk (game clock). The walk is the engine's own (0x13 follows a walking NPC, V read).
const (
	verbOpenWait   = 20 * time.Second
	verbMenuWait   = 5 * time.Second
	verbCloseWait  = 3 * time.Second
	verbPoll       = 250 * time.Millisecond
	verbHookSettle = 300 * time.Millisecond // the 0x2f -1 goes the next frame, then the talk-closed hooks (fork test)
)

// errNotOpened marks a verb failure before any talk opened: the click dialogue may try instead.
var errNotOpened = errors.New("the talk did not open")

// noClickCodes are rule refusals that a click would meet as well.
var noClickCodes = map[string]bool{"nomenu": true, "dead": true}

// VerbServices is the item-service side the verb path needs from the town (*town.Town implements it).
type VerbServices interface {
	ImbueVerb(ctx context.Context, w town.ImbueWant, apply town.ServiceVerb) (town.ServiceReport, error)
	SocketVerb(ctx context.Context, w town.SocketWant, apply town.ServiceVerb) (town.ServiceReport, error)
}

var _ VerbServices = (*town.Town)(nil)

// questVerbs returns the quest verbs when the verb path is on: knob quests.talkVerb, the build's caps, a controller
// that has them.
func (d Adapter) questVerbs() (input.QuestVerbs, bool) {
	if d.E == nil || d.E.In == nil {
		return nil, false
	}
	if d.E.Tune != nil && d.E.Tune.Quests.TalkVerb == 0 {
		return nil, false
	}
	if !d.E.Planner.HasCap(input.CapQuestTalk) {
		return nil, false
	}
	return input.AsQuestVerbs(d.E.In)
}

// verbTalk is one verb talk run; opened says a talk opened (from then on the click path is not tried).
type verbTalk struct {
	d      Adapter
	v      input.QuestVerbs
	opened bool
}

// mayClick reports whether a failed verb run may fall back to the click dialogue.
func (r *verbTalk) mayClick(err error) bool {
	if err == nil || r.opened {
		return false
	}
	if input.IsRuleRefusal(err) && noClickCodes[input.RefusalCode(err)] {
		return false
	}
	return true
}

// verbPath says whether the (npc, pick) talk is one the verbs express: the item services and the plain Talk paths
// (a greeting or a quest topic). Travel rows (Go East, Sail East, Travel to Harrogath) are menu rows, not quest
// messages: they stay clicks.
func verbPath(npc, pick string) bool {
	if _, _, ok := servicePick(npc, pick); ok {
		return true
	}
	path, ok := Paths[[2]string{npc, pick}]
	if pick == "" {
		path, ok = []string{"Talk"}, true
	}
	return ok && len(path) > 0 && path[0] == "Talk"
}

// servicePick parses an item-service pick: Charsi "imbue", "imbue:best" or "imbue:<item id>" (the player's choice),
// Larzuk "sockets" or "sockets:<item id>". item 0 lets the town choose.
func servicePick(npc, pick string) (kind string, item uint32, ok bool) {
	k, arg, _ := strings.Cut(pick, ":")
	switch {
	case npc == task.NPCCharsi && k == "imbue" && arg != "":
	case npc == task.NPCLarzuk && k == "sockets":
	default:
		return "", 0, false
	}
	if arg != "" && arg != "best" {
		n, err := strconv.ParseUint(arg, 10, 32)
		if err != nil {
			return "", 0, false
		}
		item = uint32(n)
	}
	return k, item, true
}

// talkByVerb runs the talk through the quest verbs. handled false: the caller uses the click dialogue (err says why).
func (d Adapter) talkByVerb(ctx context.Context, v input.QuestVerbs, npc, pick string) (handled bool, err error) {
	r := &verbTalk{d: d, v: v}
	began := d.E.Clock.Now()
	if kind, item, ok := servicePick(npc, pick); ok {
		vs, ok := d.T.(VerbServices)
		if !ok {
			return false, errors.New("the town has no verb services")
		}
		if kind == "imbue" {
			_, err = vs.ImbueVerb(ctx, town.ImbueWant{Item: item}, r.serve)
		} else {
			_, err = vs.SocketVerb(ctx, town.SocketWant{Item: item}, r.serve)
		}
	} else {
		err = r.talk(ctx, npc, pick)
	}
	d.E.Log.Info("npc: talk by verb", "npc", npc, "pick", pick, "opened", r.opened, "ms", d.E.Clock.Now().Sub(began).Milliseconds(), "err", err)
	if r.mayClick(err) {
		return false, err
	}
	if err != nil {
		return true, fmt.Errorf("talk to %s by verb: %w", npc, err)
	}
	return true, nil
}

// talk is a quest talk: open, hear the topic the step needs (none when a greeting played), close, check the effect.
func (r *verbTalk) talk(ctx context.Context, npc, pick string) error {
	d := r.d
	path, ok := Paths[[2]string{npc, pick}]
	if pick == "" {
		path, ok = []string{"Talk"}, true
	}
	if !ok {
		return fmt.Errorf("dialog option %q of %s is not implemented", pick, npc)
	}
	var before int
	if s, err := d.E.Snapshot(); err == nil && s.Player != nil {
		before = s.Player.SkillPoints
	}
	class, err := r.classOf(npc)
	if err != nil {
		return err
	}
	st, err := r.open(ctx, class)
	if err != nil {
		return err
	}
	greeted := false
	for _, l := range st.Lines {
		greeted = greeted || l.Greet
	}
	if !greeted {
		if err := r.hearTopic(st, npc, path); err != nil {
			_ = r.v.EndTalk()
			return err
		}
	}
	if err := r.close(ctx); err != nil {
		return err
	}
	// The Den reward is a skill point: the one claim whose effect shows in memory at once (docs/task.md L1).
	if npc == task.NPCAkara && pick == "reward" {
		deadline := d.E.Clock.Now().Add(8 * time.Second)
		for d.E.Clock.Now().Before(deadline) && ctx.Err() == nil {
			if s, serr := d.E.Snapshot(); serr == nil && s.Player != nil && s.Player.SkillPoints > before {
				akaraRespecSeen.Store(true)
				return nil
			}
			d.E.Clock.Sleep(verbPoll)
		}
		return errors.New("no skill point after talking to Akara (quest not complete)")
	}
	return nil
}

// hearTopic hears the Talk topic of a talk that played no greeting. One topic: that one. Several: the one whose title
// (read from the player's own tables at run time, compared and dropped) is the path's last row; a plain "Talk" path
// with several topics names none and fails rather than guess. No topic: a plain Talk path is done (the talk itself was
// the step, as the click path's); a path that names a topic fails.
func (r *verbTalk) hearTopic(st input.QuestTalk, npc string, path []string) error {
	topics := st.Topics()
	want := ""
	if len(path) > 1 {
		want = path[len(path)-1]
	}
	switch {
	case len(topics) == 0 && want == "":
		return nil
	case len(topics) == 0:
		return fmt.Errorf("%s offers no quest topic (%s)", npc, want)
	case len(topics) == 1:
		return r.v.Hear(topics[0].String)
	case want == "":
		return fmt.Errorf("%s offers %d quest topics and the step names none", npc, len(topics))
	}
	ids := make([]int, len(topics))
	for i, t := range topics {
		ids[i] = t.Title
	}
	texts, err := r.v.Texts(ids...)
	if err != nil {
		return err
	}
	for _, t := range topics {
		if strings.EqualFold(strings.TrimSpace(stripColor(texts[t.Title])), want) {
			return r.v.Hear(t.String)
		}
	}
	return fmt.Errorf("%s offers %d quest topics, none is %s", npc, len(topics), want)
}

// stripColor drops the game's colour codes: 0xFF 'c' and the colour letter, raw or as UTF-8 (U+00FF 'c').
func stripColor(s string) string {
	for _, mark := range []string{"\u00ffc", "\xffc"} {
		for {
			i := strings.Index(s, mark)
			if i < 0 || i+len(mark) >= len(s) {
				break
			}
			s = s[:i] + s[i+len(mark)+1:]
		}
	}
	return s
}

// serve is the town's ServiceVerb: open the NPC's talk until its menu shows (a greeting first takes a talk of its
// own: close it and talk again, as the fork's test does), ask the service on item, close.
func (r *verbTalk) serve(ctx context.Context, npc int, item uint32) error {
	st, err := r.open(ctx, npc)
	if err != nil {
		return err
	}
	if st.Phase != "menu" {
		if err := r.close(ctx); err != nil {
			return err
		}
		if st, err = r.open(ctx, npc); err != nil {
			return err
		}
	}
	if st.Phase != "menu" {
		st, err = r.wait(ctx, verbMenuWait, func(q input.QuestTalk) bool { return q.Phase == "menu" })
		if err != nil {
			_ = r.v.EndTalk()
			return err
		}
	}
	if err := r.v.Serve(item); err != nil {
		_ = r.v.EndTalk()
		return err
	}
	return r.close(ctx)
}

// classOf is the NPC's monstats class in the hero's act.
func (r *verbTalk) classOf(npc string) (int, error) {
	act := 0
	if s, err := r.d.E.Snapshot(); err == nil && s.Player != nil {
		act = s.Player.Act + 1
	}
	class, ok := ClassIn(npc, act)
	if !ok {
		return 0, fmt.Errorf("no NPC class known for %s", npc)
	}
	return class, nil
}

// open sends quest talk to the nearest living NPC of the class and waits for the talk to open. A busy refusal (another
// talk open) closes that talk and asks once more.
func (r *verbTalk) open(ctx context.Context, class int) (input.QuestTalk, error) {
	s, err := r.d.E.Snapshot()
	if err != nil {
		return input.QuestTalk{}, err
	}
	u, ok := nearestNPC(s, class)
	if !ok {
		return input.QuestTalk{}, fmt.Errorf("%w: no NPC of class %d in the snapshot", errNotOpened, class)
	}
	idx, err := r.v.TalkTo(u.ID)
	if err != nil && input.RefusalCode(err) == "busy" {
		_ = r.v.EndTalk()
		r.d.E.Clock.Sleep(verbHookSettle)
		idx, err = r.v.TalkTo(u.ID)
	}
	if err != nil {
		return input.QuestTalk{}, err
	}
	st, err := r.wait(ctx, verbOpenWait, func(q input.QuestTalk) bool { return q.Talk == idx })
	if err != nil {
		_ = r.v.EndTalk() // the walk may still arrive: never leave a talk to open behind
		return st, fmt.Errorf("%w: %v", errNotOpened, err)
	}
	r.opened = true
	return st, nil
}

// close shuts the talk and waits until it reads closed, then lets the talk-closed hooks run.
func (r *verbTalk) close(ctx context.Context) error {
	if err := r.v.EndTalk(); err != nil {
		return err
	}
	if _, err := r.wait(ctx, verbCloseWait, func(q input.QuestTalk) bool { return !q.Open() }); err != nil {
		return err
	}
	r.d.E.Clock.Sleep(verbHookSettle)
	return nil
}

// wait polls the talk state on the game clock until ok holds.
func (r *verbTalk) wait(ctx context.Context, max time.Duration, ok func(input.QuestTalk) bool) (input.QuestTalk, error) {
	clk := r.d.E.Clock
	deadline := clk.Now().Add(max)
	for {
		st, err := r.v.TalkState()
		if err != nil {
			return st, err
		}
		if ok(st) {
			return st, nil
		}
		if ctx.Err() != nil {
			return st, ctx.Err()
		}
		if !clk.Now().Before(deadline) {
			return st, fmt.Errorf("timed out after %v (talk %d, phase %s)", max, st.Talk, st.Phase)
		}
		clk.Sleep(verbPoll)
	}
}

// nearestNPC is the nearest living monster-table unit of the class.
func nearestNPC(s *d2.Snapshot, class int) (d2.Unit, bool) {
	var best d2.Unit
	bd, found := 1<<62, false
	for i := range s.Monsters {
		m := &s.Monsters[i]
		if m.Class != class || !m.Alive() {
			continue
		}
		d := 0
		if s.Player != nil {
			dx, dy := m.X-s.Player.X, m.Y-s.Player.Y
			d = dx*dx + dy*dy
		}
		if d < bd {
			best, bd, found = *m, d, true
		}
	}
	return best, found
}
