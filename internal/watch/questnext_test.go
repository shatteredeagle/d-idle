package watch

import (
	"encoding/json"
	"testing"

	"d2lod-bot/internal/questboard"
)

// The empty state of the quest board: no quest on offer, and why the next one is not (View.next, a pure function of the quest data and
// the hero). Goldens for both classes, since the level to reach differs by class family: testdata/quests/next-*. The page renders them
// in testdata/questui/quest_ui.mjs.
func TestQuestsNextGoldens(t *testing.T) {
	b, err := questboard.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ class, name string }{{"Paladin", "paladin"}, {"Sorceress", "sorceress"}} {
		// level: every quest done but one the hero is too weak for
		lv := func() int { return 3 }
		r := newQuestRigLevel(t, c.class, 3, nil, lv)
		for _, q := range b.Quests() {
			if q.ID != "sisters_burial_grounds" {
				r.f.DoneQuest[q.ID] = questboard.TierMemory
			}
		}
		golden(t, "quests/next-level-"+c.name, r.get())
		// all done
		r = newQuestRigLevel(t, c.class, 30, nil, func() int { return 30 })
		for _, q := range b.Quests() {
			r.f.DoneQuest[q.ID] = questboard.TierMemory
		}
		golden(t, "quests/next-alldone-"+c.name, r.get())
		// prerequisite and act: shapes the fake world cannot hold still (a quest under way, an act hop that waits)
		for name, over := range map[string]map[string]questboard.ChunkView{
			"prereq": {"khalims_will": {State: questboard.InProgress}, "guardian": {State: questboard.Locked}},
			"act":    {"act1_done": {State: questboard.Locked}, "radament": {State: questboard.Locked}, "tainted_sun": {State: questboard.Locked}},
		} {
			var vs []questboard.QuestView
			for _, q := range b.Quests() {
				v := questboard.QuestView{ID: q.ID, Title: q.Title, State: questboard.Done}
				if o, ok := over[q.ID]; ok {
					v.State = o.State
					for _, ch := range q.Chunks {
						o.ID = ch.ID
						v.Chunks = append(v.Chunks, o)
					}
				}
				vs = append(vs, v)
			}
			out, _ := json.MarshalIndent(questboard.View{Schema: questboard.SchemaQuests, Enabled: true, Offers: []questboard.OfferView{},
				Next: questboard.NextUnlock(b, vs, c.class, 26)}, "", "  ")
			golden(t, "quests/next-"+name+"-"+c.name, string(out))
		}
	}
}
