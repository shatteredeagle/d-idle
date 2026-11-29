package combat

import (
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/delivery"
	"d2lod-bot/internal/loadout"
)

// The loadout words in play (card wordsexec, docs/loadout-words.md): the fight loop records what the word predicates
// read each tick (seeWords), and rotationFor drops the own slots whose words do not hold (narrowWords). A rotation
// without words (every profile, preset and Auto) passes unchanged, so a hero that follows its example plays as before.

const (
	// wordSeenTTL is how long the fight part of the situation stays true without a new tick: after it the hero is
	// out of the fight and every fight word is false (upkeep between fights reads only life and mana).
	wordSeenTTL = 1500 * time.Millisecond
	// wordLogEvery rate-limits the decision line per slot.
	wordLogEvery = 5 * time.Second
)

type wordState struct {
	seen   loadout.Situation // fight fields only
	seenAt time.Time
	holds  map[int]bool      // own-list slot -> its words held at the last read
	logAt  map[int]time.Time // own-list slot -> last decision line
}

// seeWords records the fight part of the word situation: the current target (nil: none), the casts at it so far and
// the hostiles of this tick.
func (f *Fighter) seeWords(tg *Target, casts int, hs []Target) {
	s := loadout.Situation{Fight: true}
	if tg != nil {
		s.Target, s.TargetDist, s.CastsOnTarget = true, tg.Dist, casts
		s.TargetChampion, s.TargetBoss, s.TargetElite = tg.Champion, tg.Boss, tg.Elite
	}
	s.Crowd = CrowdWithin(hs, crowdRadius)
	for _, h := range hs {
		if !s.NearestKnown || h.Dist < s.Nearest {
			s.Nearest, s.NearestKnown = h.Dist, true
		}
	}
	f.ld.mu.Lock()
	f.ld.words.seen, f.ld.words.seenAt = s, f.now()
	f.ld.mu.Unlock()
}

// wordSituation is the situation now: life and mana from the player, the fight part while it is fresh. The caller
// holds f.ld.mu.
func (f *Fighter) wordSituation(p *d2.Player, now time.Time) loadout.Situation {
	s := loadout.Unknown()
	if fresh := f.ld.words.seenAt; !fresh.IsZero() && now.Sub(fresh) <= wordSeenTTL {
		s = f.ld.words.seen
	}
	s.LifePct, s.ManaPct = -1, -1
	if p.MaxLife > 0 {
		s.LifePct = pct(p.Life, p.MaxLife)
	}
	if p.MaxMana > 0 {
		s.ManaPct = pct(p.Mana, p.MaxMana)
	}
	return s
}

// narrowWords drops the slots whose words do not hold and logs each switch of a slot (rate-limited per slot).
func (f *Fighter) narrowWords(p *d2.Player, r delivery.Rotation) delivery.Rotation {
	if !hasConds(r) {
		return r
	}
	now := f.now()
	f.ld.mu.Lock()
	defer f.ld.mu.Unlock()
	w := &f.ld.words
	s := f.wordSituation(p, now)
	if w.holds == nil {
		w.holds, w.logAt = map[int]bool{}, map[int]time.Time{}
	}
	for _, sl := range r.Slots {
		if len(sl.Conds) == 0 {
			continue
		}
		n, on := sl.Conds[0].Slot, loadout.Eligible(sl, s)
		if prev, ok := w.holds[n]; ok && prev == on {
			continue
		}
		w.holds[n] = on
		if now.Sub(w.logAt[n]) >= wordLogEvery {
			w.logAt[n] = now
			f.log().Info("combat loadout", "slot", n, "word", condWords(sl.Conds), "skill", sl.Skill, "holds", on)
		}
	}
	return loadout.Narrow(r, s)
}

func hasConds(r delivery.Rotation) bool {
	for _, sl := range r.Slots {
		if len(sl.Conds) > 0 {
			return true
		}
	}
	return false
}

func condWords(cs []delivery.Cond) string {
	out := ""
	for i, c := range cs {
		if i > 0 {
			out += "+"
		}
		out += c.Word
	}
	return out
}
