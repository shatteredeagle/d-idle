package data

import (
	"strings"
	"testing"
)

// The rows below are copied from the extracted monstats and monlvl tables (L-DM columns), so the expected points are
// the arithmetic of the game's own data: percent x DM / 100, truncated.
func dmgDB() *DB {
	db := &DB{MonLevels: make([]*MonLevel, 76)}
	for lv, dm := range map[int][3]int{8: {6, 8, 11}, 12: {8, 11, 15}, 39: {25, 33, 46}, 69: {43, 57, 80}, 75: {46, 61, 85}} {
		db.MonLevels[lv] = &MonLevel{Level: lv, DM: dm}
	}
	return db
}

func TestMonsterHitGolden(t *testing.T) {
	andy := &Monster{Key: "andariel", Elem: [3]MonElem{{Type: "pois", Pct: 100, Min: 33, Max: 33}}}
	andy.A1Max = [3]int{238, 220, 220}
	mage := &Monster{Key: "skmage_cold1", Ranged: true, Elem: [3]MonElem{{Type: "cold", Pct: 100, Min: 60, Max: 110}}}
	pet := &Monster{Key: "pet", NoRatio: true}
	pet.A1Max = [3]int{30, 30, 30}
	db := dmgDB()
	cases := []struct {
		m    *Monster
		d    Difficulty
		lvl  int
		want MonHit
	}{
		{andy, Normal, 12, MonHit{19, 2}}, // 238 x 8 / 100 = 19.04; the doc's 6..19 range top
		{andy, Hell, 75, MonHit{187, 28}}, // 220 x 85 / 100
		{mage, Normal, 8, MonHit{0, 6}},
		{mage, Hell, 69, MonHit{0, 88}},
		{pet, Hell, 75, MonHit{30, 0}}, // NoRatio keeps points
	}
	for _, c := range cases {
		got, err := db.MonsterHit(c.m, c.d, c.lvl)
		if err != nil || got != c.want {
			t.Errorf("%s d%d lvl %d: got %+v, %v; want %+v", c.m.Key, c.d, c.lvl, got, err, c.want)
		}
	}
	if h, _ := db.MonsterHit(andy, Normal, 200); h.Phys != 238*46/100 {
		t.Errorf("a level past the table clamps to the last row: %+v", h)
	}
}

func TestMonsterHitErrorsNameTheCause(t *testing.T) {
	db := dmgDB()
	m := &Monster{Key: "fallen1"}
	if _, err := db.MonsterHit(nil, Normal, 1); err == nil {
		t.Error("nil monster must be an error")
	}
	if _, err := db.MonsterHit(m, Difficulty(3), 12); err == nil || !strings.Contains(err.Error(), "fallen1") {
		t.Errorf("unknown difficulty: %v", err)
	}
	if _, err := (&DB{}).MonsterHit(m, Normal, 12); err == nil || !strings.Contains(err.Error(), "monlvl") {
		t.Errorf("no monlvl table: %v", err)
	}
	if _, err := db.MonsterHit(m, Normal, 5); err == nil || !strings.Contains(err.Error(), "level 5") {
		t.Errorf("hole in the table: %v", err)
	}
}
