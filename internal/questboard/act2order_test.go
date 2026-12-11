package questboard

import "testing"

// act2Order plays the shipped board forward with every chunk Ready and each offered quest finishing at once (Derive
// only: no executor, no game). It returns the order in which quests are offered, one per round, board order first.
func act2Order(t *testing.T, drop map[string][]string) []string {
	t.Helper()
	b := mustBoard(t)
	f := facts{0: {"act1_done": done(TierSave)}}
	ready := map[string]Word{}
	for _, q := range b.Quests() {
		for _, c := range q.Chunks {
			ready[ChunkKey(q.ID, c.ID)] = ReadySafe
		}
		if q.ID != "act1_done" {
			if _, ok := f[0][q.ID]; !ok {
				f[0][q.ID] = notDone(TierSave)
			}
		}
	}
	var order []string
	for round := 0; round < 12; round++ {
		vs, err := Derive(b, Input{Diff: 0, Facts: f, Ready: ready, DropRequires: drop})
		if err != nil {
			t.Fatal(err)
		}
		next := ""
		for _, v := range vs {
			if len(v.ID) > 0 && b.isAct2(v.ID) && len(v.Offered) > 0 && !f[0][v.ID].Done {
				next = v.ID
				break
			}
		}
		if next == "" {
			break
		}
		order = append(order, next)
		f[0][next] = done(TierSave)
	}
	return order
}

func (b *Board) isAct2(id string) bool {
	qs, _ := b.Act(2)
	for _, q := range qs {
		if q.ID == id {
			return true
		}
	}
	return false
}

// act2Offered is the set of Act 2 quests offered at once when only act1_done is true (round 1 of the same play).
func act2Offered(t *testing.T, drop map[string][]string) []string {
	t.Helper()
	b := mustBoard(t)
	f := facts{0: {"act1_done": done(TierSave)}}
	ready := map[string]Word{}
	for _, q := range b.Quests() {
		for _, c := range q.Chunks {
			ready[ChunkKey(q.ID, c.ID)] = ReadySafe
		}
		if _, ok := f[0][q.ID]; !ok {
			f[0][q.ID] = notDone(TierSave)
		}
	}
	vs, err := Derive(b, Input{Diff: 0, Facts: f, Ready: ready, DropRequires: drop})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, v := range vs {
		if b.isAct2(v.ID) && len(v.Offered) > 0 {
			out = append(out, v.ID)
		}
	}
	return out
}

// Card act2off (offline step O7): the shipped board keeps the staff behind Radament; the knob
// quests.staffNeedsRadament 0 drops exactly that term, so the staff is offered beside Radament from the start.
// Seven Tombs stays behind the Summoner in both. Floors are read for a melee (Paladin) and a caster (Sorceress) family.
func TestAct2OrderDefaultVsStaffNeedsRadamentOff(t *testing.T) {
	def := act2Order(t, nil)
	off := act2Order(t, map[string][]string{"horadric_staff": {"radament"}})
	d1 := act2Offered(t, nil)
	o1 := act2Offered(t, map[string][]string{"horadric_staff": {"radament"}})
	t.Logf("default: round 1 %v, full order %v", d1, def)
	t.Logf("knob 0:  round 1 %v, full order %v", o1, off)
	has := func(o []string, id string) bool {
		for _, s := range o {
			if s == id {
				return true
			}
		}
		return false
	}
	if has(d1, "horadric_staff") {
		t.Errorf("default offers the staff before Radament: %v", d1)
	}
	if !has(o1, "horadric_staff") {
		t.Errorf("knob 0 does not offer the staff in round 1: %v", o1)
	}
	for name, o := range map[string][]string{"default": def, "knob0": off} {
		if !has(o, "seven_tombs") || !has(o, "act2_done") {
			t.Errorf("%s: chain does not reach act2_done: %v", name, o)
		}
	}
	b := mustBoard(t)
	for _, class := range []string{"paladin", "sorceress"} {
		for _, id := range []string{"radament", "tainted_sun", "horadric_staff", "arcane_sanctuary", "summoner", "seven_tombs"} {
			q, err := b.Quest(id)
			if err != nil {
				t.Fatal(err)
			}
			fl, ok, err := b.Floor(q, class)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("legacyFloor %s %s = %d (ok=%v)", class, id, fl, ok)
		}
	}
}
