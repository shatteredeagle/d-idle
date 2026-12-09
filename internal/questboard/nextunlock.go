package questboard

import (
	"fmt"
	"sort"
)

// Kinds of NextView.
const (
	NextLevel   = "level"   // a quest waits for the hero to reach a level (the class's recommended floor, data)
	NextReady   = "ready"   // too hard at or above its floor: gear or readiness, no level to name
	NextQuest   = "quest"   // a prerequisite quest is not done
	NextAct     = "act"     // the quest belongs to an act the hero has not reached
	NextAllDone = "allDone" // nothing is left in this difficulty
	NextUnknown = "unknown" // the hero state is not known (no hero loaded), so nothing can be said
)

// NextView says why no quest is on offer: what the nearest locked quest waits for. It is display only; nothing in the bot
// reads it. Text is the sentence the page shows after "No quest available".
type NextView struct {
	Kind       string `json:"kind"`
	Quest      string `json:"quest,omitempty"`
	QuestTitle string `json:"questTitle,omitempty"`
	Level      int    `json:"level,omitempty"` // NextLevel: the level to reach
	Act        int    `json:"act,omitempty"`   // NextAct: the act to reach
	Needs      string `json:"needs,omitempty"` // NextQuest: id of the prerequisite quest
	NeedsTitle string `json:"needsTitle,omitempty"`
	Text       string `json:"text"`
}

// NextUnlock names the nearest quest that is not on offer yet, from the derived views, the hero's class and level
// (level 0 means unknown). It is pure. Order: by the level to reach, then a prerequisite quest, then an act; ties by act
// and the data order. nil when something is on offer or running (the caller asks only when nothing is).
func NextUnlock(b *Board, views []QuestView, class string, level int) *NextView {
	byID := map[string]QuestView{}
	for _, v := range views {
		byID[v.ID] = v
	}
	type cand struct {
		rank, key, act, ord int
		n                   NextView
	}
	var cs []cand
	open := false
	for i, q := range b.Quests() {
		v := byID[q.ID]
		if v.State == Done || v.State == Skipped || q.Kind == "unlock" { // an act hop is no quest of the player's
			continue
		}
		open = true
		for _, cv := range v.Chunks {
			switch {
			case cv.State == Available && cv.Reason == ReadyTooHard:
				fl, ok, err := b.Floor(q, class)
				if err == nil && ok && fl > level {
					cs = append(cs, cand{0, fl, q.Act, i, NextView{Kind: NextLevel, Quest: q.ID, QuestTitle: q.Title, Level: fl,
						Text: fmt.Sprintf("Next: %s at level %d", q.Title, fl)}})
				} else {
					cs = append(cs, cand{1, 0, q.Act, i, NextView{Kind: NextReady, Quest: q.ID, QuestTitle: q.Title,
						Text: fmt.Sprintf("Next: %s once the hero is ready for it", q.Title)}})
				}
			case cv.State == Locked:
				if n, rank, ok := lockedNext(b, q, cv, byID); ok {
					cs = append(cs, cand{rank, 0, q.Act, i, n})
				}
			}
		}
	}
	if len(cs) == 0 {
		if !open {
			return &NextView{Kind: NextAllDone, Text: "All quests done for this difficulty"}
		}
		return nil
	}
	sort.SliceStable(cs, func(i, j int) bool {
		a, c := cs[i], cs[j]
		if a.rank != c.rank {
			return a.rank < c.rank
		}
		if a.key != c.key {
			return a.key < c.key
		}
		if a.act != c.act {
			return a.act < c.act
		}
		return a.ord < c.ord
	})
	n := cs[0].n
	if n.Kind == NextLevel && level == 0 {
		n.Text += " (the hero's level is not known yet)"
	}
	return &n
}

// lockedNext words a locked chunk by the first prerequisite that is not done, followed down to a quest that is not itself
// locked. A prerequisite that waits only for a level is already a candidate of its own, so this chunk adds nothing.
func lockedNext(b *Board, q Quest, cv ChunkView, byID map[string]QuestView) (NextView, int, bool) {
	var c Chunk
	for _, x := range q.Chunks {
		if x.ID == cv.ID {
			c = x
		}
	}
	root, ok := unmet(b, q, c, byID, map[string]bool{})
	if !ok {
		return NextView{}, 0, false
	}
	rq, err := b.Quest(root)
	if err != nil {
		return NextView{}, 0, false
	}
	switch rv := byID[root]; {
	case rq.Kind == "unlock":
		return NextView{Kind: NextAct, Quest: q.ID, QuestTitle: q.Title, Act: q.Act, Needs: root, NeedsTitle: rq.Title,
			Text: fmt.Sprintf("Next: %s needs Act %d", q.Title, q.Act)}, 3, true
	case rv.State == Available && len(rv.Chunks) > 0 && rv.Chunks[0].Reason == ReadyTooHard:
		return NextView{}, 0, false
	}
	return NextView{Kind: NextQuest, Quest: q.ID, QuestTitle: q.Title, Needs: root, NeedsTitle: rq.Title,
		Text: fmt.Sprintf("Next: %s, finish %s first", q.Title, rq.Title)}, 2, true
}

// unmet returns the deepest quest whose prerequisites are done but which is not done itself, behind chunk c of q.
func unmet(b *Board, q Quest, c Chunk, byID map[string]QuestView, seen map[string]bool) (string, bool) {
	ids := append(append(append([]string{}, q.RequiresCleared...), q.Requires...), c.Requires...)
	for _, id := range ids {
		if byID[id].State == Done || seen[id] {
			continue
		}
		seen[id] = true
		p, err := b.Quest(id)
		if err != nil {
			return "", false
		}
		if p.Kind == "unlock" { // an act hop reads as the act, not as the boss behind it
			return id, true
		}
		for _, pc := range p.Chunks {
			if r, ok := unmet(b, p, pc, byID, seen); ok {
				return r, true
			}
		}
		return id, true
	}
	return "", false
}
