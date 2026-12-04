package bot

import (
	"strings"
	"sync"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/questboard"
)

// applyActGates caps the readiness word of every act boss quest the board starts by itself (autoStart ready) at risky while the
// hero is short of its act gate row (plandata actgates.json: level, potions, body armour, resist). It only lowers a word: a
// player's Start tap is never held by it (docs/questboard.md), the board's own auto-start takes safe words only. A missing row
// (an unknown archetype, another difficulty) fails closed with a reason that names it. Callers hold rt.mu.
func (rt *boardRT) applyActGates(s *d2.Snapshot) {
	if rt.ready == nil || s == nil || s.Player == nil {
		return
	}
	diff := strings.ToLower(difficultyName(s.Player.Difficulty))
	for _, q := range rt.board.Quests() {
		if q.AutoStart != "ready" {
			continue
		}
		var short []questboard.Reason
		fam, err := rt.board.Families.Family(rt.class)
		var row plandata.ActGate
		if err == nil {
			row, err = plandata.ActGateFor(strings.ToLower(q.Boss), diff, fam, rt.class)
		}
		if err != nil {
			short = []questboard.Reason{{Code: "gate_row", Text: "have no act gate row for this boss yet"}}
			if why := err.Error(); why != rt.gateErr {
				rt.gateErr = why
				rt.r.e.Log.Warn("act gate row missing: the board will not start the boss by itself", "quest", q.ID, "err", why)
			}
		} else {
			for _, g := range row.Short(rt.actHero(s, q.Boss)) {
				short = append(short, questboard.Reason{Code: g.Code, Text: g.Text})
			}
		}
		rt.logGate(q.ID, short)
		if len(short) == 0 {
			continue
		}
		for _, c := range q.Chunks {
			k := questboard.ChunkKey(q.ID, c.ID)
			if rt.ready[k] != questboard.ReadySafe {
				continue
			}
			rt.ready[k] = questboard.ReadyRisky
			if rt.explain == nil {
				rt.explain = map[string]questboard.Readiness{}
			}
			rd := rt.explain[k]
			rd.Word = questboard.ReadySafe
			rt.explain[k] = rd.WithShort(short)
		}
	}
}

// logGate writes one log line whenever the set of unmet gate items of a boss quest changes (torso, potions, resist, level),
// including back to met, so a gate that stays unmet for hours says which item holds it. Callers hold rt.mu.
func (rt *boardRT) logGate(quest string, short []questboard.Reason) {
	codes := make([]string, 0, len(short))
	texts := make([]string, 0, len(short))
	for _, r := range short {
		codes = append(codes, r.Code)
		texts = append(texts, r.Code+": "+r.Text)
	}
	key := strings.Join(codes, ",")
	rt.r.inv.noteGateEval(quest, key == "", rt.r.e.Clock.Now())
	if rt.gateSeen == nil {
		rt.gateSeen = map[string]string{}
	}
	if old, seen := rt.gateSeen[quest]; seen && old == key || !seen && key == "" {
		return
	}
	rt.gateSeen[quest] = key
	if key == "" {
		rt.r.e.Log.Info("act gate met: the board may start the boss", "quest", quest)
		return
	}
	rt.r.e.Log.Info("act gate unmet: the board holds the boss back", "quest", quest, "short", strings.Join(texts, "; "))
}

// actHero reads the hero as the act gate needs it, from the world the board just built (belt and pack potions, merc).
func (rt *boardRT) actHero(s *d2.Snapshot, bossName string) plandata.ActHero {
	p := s.Player
	return plandata.ActHero{
		Level: p.Level, MercAlive: rt.w.HasMerc, Potions: rt.w.Potions, Torso: s.Inventory.Equipped(d2.BodyTorso) != nil,
		LowestResist: min(p.Resist.Fire, p.Resist.Cold, p.Resist.Lightning, p.Resist.Poison), ResistKnown: true,
		RetreatOn: boss.RetreatOn(bossName, boss.Hero{Class: strings.ToLower(p.Class.String()), Melee: MeleeTank(p.Class)}, rt.r.e.Tune.Boss.Retreat != 0),
	}
}

// autoInput is what the auto-start controller reads each tick: the pause and fight state and the hero state that the retry
// rule of a boss quest compares between attempts (level, body armour, a living merc).
func (r *Runner) autoInput(snap *d2.Snapshot) questboard.AutoInput {
	in := questboard.AutoInput{Paused: r.PlayerPauseView().State != PauseRunning, Calm: r.safeToPause(snap)}
	if snap != nil && snap.Player != nil {
		in.Level = snap.Player.Level
		in.Torso = snap.Inventory.Equipped(d2.BodyTorso) != nil
		in.Merc = d2.FindMerc(snap).Alive
	}
	return in
}

var (
	famOnce sync.Once
	fams    questboard.Families
	famErr  error
)

// andarielKitFrom is the level the Andariel kit is shopped from (two levels below it): the class floor, or with the quest
// board on the act gate level of the board's own start when that is higher, so the hero does not carry the boss purse and
// shuttle to town from the first day it passes the floor.
func (r *Runner) andarielKitFrom(class d2.Class) int {
	low := r.andarielLow(class)
	if !r.questBoardOn() {
		return low
	}
	famOnce.Do(func() {
		var b *questboard.Board
		if b, famErr = questboard.Load(); famErr == nil {
			fams = b.Families
		}
	})
	if famErr != nil {
		return low
	}
	name := strings.ToLower(class.String())
	fam, err := fams.Family(name)
	if err != nil {
		return low
	}
	g, err := plandata.ActGateFor(plandata.GateAndariel, "normal", fam, name)
	if err != nil {
		return low
	}
	return max(low, min(g.Level, g.LevelMerc))
}
