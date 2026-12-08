package data

import "fmt"

// MonHit is the largest single hit of a monster row in game points: Phys is the strongest of attack 1, attack 2 and
// special 1, Elem the strongest elemental slot. Zero for a column the row does not have.
type MonHit struct{ Phys, Elem int }

// Peak is the larger of the two.
func (h MonHit) Peak() int { return max(h.Phys, h.Elem) }

// MonsterHit turns the monstats damage columns of m at difficulty d into points at monster level mlvl.
//
// The columns A1MinD..S1MaxD and El1MinD..El3MaxD are PERCENTAGES of the monlvl.txt L-DM row of the monster level and
// difficulty, truncated: points = percent x DM / 100 (V run: game.exe FUN_006538a0 equals this for every row x 3
// difficulties x level 1..110, docs/research/monster-stats-trace.md Q2 and Q6, 242,220 of 242,220; the tables:
// Andariel Normal 76..238 percent of row 12 (8) is 6..19). A NoRatio row (pets, summons) keeps its numbers as points
// (V read, same function). The elemental columns use the same scaling (S: docs/research/act2-monster-fidelity-d-bosses-
// 2026-12-05.md, fire 100 to 130 percent of MonLvl damage; the poison duration term is not modelled, U). The level is
// clamped to the last monlvl row like ScaledHP. The difficulty (Normal, Nightmare, Hell) picks both the monstats
// column set and the DM column; there is no further damage bonus in this path (V read).
func (db *DB) MonsterHit(m *Monster, d Difficulty, mlvl int) (MonHit, error) {
	if m == nil {
		return MonHit{}, fmt.Errorf("data: monster hit of an unknown monster")
	}
	if d < 0 || d > 2 {
		return MonHit{}, fmt.Errorf("data: monster hit of %q at unknown difficulty %d", m.Key, d)
	}
	pts := func(v int) int { return v }
	if !m.NoRatio {
		if db == nil || len(db.MonLevels) == 0 {
			return MonHit{}, fmt.Errorf("data: monster hit of %q needs the monlvl table, none loaded", m.Key)
		}
		row := db.MonLevelRow(min(max(mlvl, 0), len(db.MonLevels)-1))
		if row == nil {
			return MonHit{}, fmt.Errorf("data: monster hit of %q: no monlvl row for level %d", m.Key, mlvl)
		}
		pts = func(v int) int { return v * row.DM[d] / 100 }
	}
	h := MonHit{Phys: pts(max(m.A1Max[d], m.A2Max[d], m.S1Max[d]))}
	for _, e := range m.Elem {
		h.Elem = max(h.Elem, pts(e.Max))
	}
	return h, nil
}
