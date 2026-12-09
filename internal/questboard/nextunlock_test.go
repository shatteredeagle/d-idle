package questboard

import "testing"

// nextViews is every quest Done except the overrides (chunk state and readiness word per quest id).
func nextViews(t *testing.T, b *Board, over map[string]ChunkView) []QuestView {
	t.Helper()
	var out []QuestView
	for _, q := range b.Quests() {
		v := QuestView{ID: q.ID, Title: q.Title, State: Done}
		if o, ok := over[q.ID]; ok {
			v.State = o.State
			for _, c := range q.Chunks {
				c2 := o
				c2.ID = c.ID
				v.Chunks = append(v.Chunks, c2)
			}
		}
		out = append(out, v)
	}
	return out
}

func TestNextUnlock(t *testing.T) {
	b, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	tooHard := ChunkView{State: Available, Reason: ReadyTooHard}
	locked := ChunkView{State: Locked}
	busy := ChunkView{State: InProgress}
	cases := []struct {
		name, class string
		level       int
		over        map[string]ChunkView
		want        string
		kind        string
	}{
		{"level, melee floor", "Paladin", 5, map[string]ChunkView{"sisters_burial_grounds": tooHard}, "Next: Sisters' Burial Grounds at level 7", NextLevel},
		{"level, caster floor", "Sorceress", 5, map[string]ChunkView{"sisters_burial_grounds": tooHard}, "Next: Sisters' Burial Grounds at level 8", NextLevel},
		{"nearest level first", "Paladin", 5, map[string]ChunkView{"search_for_cain": tooHard, "sisters_burial_grounds": tooHard}, "Next: Sisters' Burial Grounds at level 7", NextLevel},
		{"prerequisite quest", "Paladin", 26, map[string]ChunkView{"khalims_will": busy, "guardian": locked}, "Next: The Guardian, finish Khalim's Will first", NextQuest},
		{"prerequisite quest, caster", "Sorceress", 26, map[string]ChunkView{"khalims_will": busy, "guardian": locked}, "Next: The Guardian, finish Khalim's Will first", NextQuest},
		{"act", "Paladin", 20, map[string]ChunkView{"act1_done": locked, "radament": locked, "tainted_sun": locked}, "Next: Radament's Lair needs Act 2", NextAct},
		{"act, caster", "Sorceress", 20, map[string]ChunkView{"act1_done": locked, "radament": locked, "tainted_sun": locked}, "Next: Radament's Lair needs Act 2", NextAct},
		{"a level beats a prerequisite", "Paladin", 10, map[string]ChunkView{"search_for_cain": tooHard, "guardian": locked, "khalims_will": busy}, "Next: The Search for Cain at level 11", NextLevel},
		{"a level beats an act", "Sorceress", 10, map[string]ChunkView{"search_for_cain": tooHard, "act1_done": locked, "radament": locked}, "Next: The Search for Cain at level 13", NextLevel},
		{"all done", "Paladin", 30, nil, "All quests done for this difficulty", NextAllDone},
	}
	for _, c := range cases {
		n := NextUnlock(b, nextViews(t, b, c.over), c.class, c.level)
		if n == nil || n.Text != c.want || n.Kind != c.kind {
			t.Errorf("%s: got %+v, want %q (%s)", c.name, n, c.want, c.kind)
		}
	}
	// the same answer for the same input, and nothing on a hero that is not known
	if n := NextUnlock(b, nextViews(t, b, map[string]ChunkView{"sisters_burial_grounds": tooHard}), "Paladin", 0); n == nil || n.Kind != NextLevel {
		t.Errorf("unknown level: %+v", n)
	}
}
