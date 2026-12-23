package gearscore

import "testing"

func load(t *testing.T) *Weights {
	t.Helper()
	w, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	return w
}

var heroes = map[string]Hero{
	"Sorceress": {Class: "Sorceress", Level: 30, Str: 40, Dex: 40},
	"Paladin":   {Class: "Paladin", Level: 30, Str: 90, Dex: 60},
}

func eachClass(t *testing.T, f func(t *testing.T, w *Weights, h Hero)) {
	w := load(t)
	for n, h := range heroes {
		t.Run(n, func(t *testing.T) { f(t, w, h) })
	}
}

func TestResistOverCapAddsNothing(t *testing.T) {
	eachClass(t, func(t *testing.T, w *Weights, h Hero) {
		h.Resist = [4]int{75, 0, 0, 0} // fire already at the cap
		ring := Item{Slot: "ring", Resist: [4]int{30, 0, 0, 0}}
		r, err := w.Score(ring, h, nil)
		if err != nil || r.Score != 0 {
			t.Fatalf("capped resist: score %v err %v, want 0", r.Score, err)
		}
		ring.Resist = [4]int{0, 30, 0, 0}
		if r, _ = w.Score(ring, h, nil); r.Score <= 0 {
			t.Fatalf("uncapped cold resist should score, got %v", r.Score)
		}
	})
}

func TestResistCapPartial(t *testing.T) {
	eachClass(t, func(t *testing.T, w *Weights, h Hero) {
		h.Resist = [4]int{60, 0, 0, 0}
		a, _ := w.Score(Item{Slot: "ring", Resist: [4]int{15, 0, 0, 0}}, h, nil)
		b, _ := w.Score(Item{Slot: "ring", Resist: [4]int{40, 0, 0, 0}}, h, nil)
		if a.Score != b.Score || a.Score == 0 {
			t.Fatalf("only 15 points are useful: %v vs %v", a.Score, b.Score)
		}
	})
}

func TestReplacingLosesItsResist(t *testing.T) {
	eachClass(t, func(t *testing.T, w *Weights, h Hero) {
		old := Item{Slot: "ring", Resist: [4]int{40, 0, 0, 0}}
		h.Resist = [4]int{75, 0, 0, 0} // the old ring takes fire to the cap
		// A ring with fire 30 is worth nothing on top of the old one, but replacing it is a net loss of 10 fire.
		gain, err := w.Gain(Item{Slot: "ring", Resist: [4]int{30, 0, 0, 0}}, h, old)
		if err != nil || gain >= 0 {
			t.Fatalf("gain %v err %v, want a loss", gain, err)
		}
		// A ring with the same fire and life wins.
		gain, _ = w.Gain(Item{Slot: "ring", Life: 20, Resist: [4]int{40, 0, 0, 0}}, h, old)
		if gain <= 0 {
			t.Fatalf("gain %v, want positive", gain)
		}
	})
}

func TestBeltColumnsDominate(t *testing.T) {
	eachClass(t, func(t *testing.T, w *Weights, h Hero) {
		b12 := Item{Slot: "belt", BeltColumns: 3, Defense: 40}
		b16 := Item{Slot: "belt", BeltColumns: 4}
		x, _ := w.Score(b12, h, nil)
		y, _ := w.Score(b16, h, nil)
		if y.Score <= x.Score {
			t.Fatalf("16 slot belt %v should beat 12 slot %v", y.Score, x.Score)
		}
	})
}

func TestUnmetRequirementScoresZero(t *testing.T) {
	eachClass(t, func(t *testing.T, w *Weights, h Hero) {
		for _, it := range []Item{
			{Slot: "body", Defense: 400, ReqStr: 500},
			{Slot: "body", Defense: 400, ReqDex: 500},
			{Slot: "body", Defense: 400, ReqLvl: 99},
		} {
			r, err := w.Score(it, h, nil)
			if err != nil || r.Score != 0 || len(r.Notes) == 0 {
				t.Fatalf("%+v: %+v %v", it, r, err)
			}
		}
	})
}

func TestSocketsScoredExceptOnRunewords(t *testing.T) {
	eachClass(t, func(t *testing.T, w *Weights, h Hero) {
		plain, _ := w.Score(Item{Slot: "body", Life: 10, Sockets: 4}, h, nil)
		rw, _ := w.Score(Item{Slot: "body", Life: 10, Sockets: 4, Runeword: true}, h, nil)
		if plain.Score != rw.Score+40 || len(rw.Notes) != 1 {
			t.Fatalf("plain %+v runeword %+v: want +10 per socket on the plain base only", plain, rw)
		}
	})
}

func TestRolesDifferAndErrors(t *testing.T) {
	w := load(t)
	axe := Item{Slot: "weapon", AvgDamage: 40}
	s, _ := w.Score(axe, heroes["Sorceress"], nil)
	p, _ := w.Score(axe, heroes["Paladin"], nil)
	if p.Score <= s.Score {
		t.Fatalf("damage is worth more to the melee role: %v vs %v", p.Score, s.Score)
	}
	if _, err := w.Score(axe, Hero{Class: "Gnome"}, nil); err == nil {
		t.Fatal("unknown class must error")
	}
	if _, err := w.Score(Item{Slot: "tail"}, heroes["Paladin"], nil); err == nil {
		t.Fatal("unknown slot must error")
	}
}

func TestDifficultyRaisesRawCap(t *testing.T) {
	w := load(t)
	h := heroes["Paladin"]
	h.Difficulty = 1 // Nightmare: raw 75 still shows 35
	h.Resist = [4]int{75, 0, 0, 0}
	r, _ := w.Score(Item{Slot: "ring", Resist: [4]int{20, 0, 0, 0}}, h, nil)
	if r.Score == 0 {
		t.Fatal("below the Nightmare cap the points count")
	}
}
