package boss

import "testing"

// Card bosscure: the antidote counts are encounter-row data, read for any enabled row and any hero class.
func TestCureForRows(t *testing.T) {
	for _, h := range []Hero{{Class: "paladin", Melee: true}, {Class: "sorceress"}, {Class: "necromancer"}, {Class: "amazon"}} {
		pre, carry, ok := CureFor(NameAndariel, h)
		if !ok || pre != 8 || carry != 8 {
			t.Errorf("%s: pre %d carry %d ok %v, want 8, 8, true", h.Class, pre, carry, ok)
		}
	}
	if _, _, ok := CureFor(NameDuriel, Hero{Class: "paladin"}); ok {
		t.Error("a disabled stub row must not name a cure")
	}
	if _, _, ok := CureFor("Nobody", Hero{Class: "paladin"}); ok {
		t.Error("unknown boss named a cure")
	}
}

// A row asking for 3 drinks on arrival is honoured with the knob at 0; the knob still wins over the row.
func TestPreAntidoteFromRow(t *testing.T) {
	if _, err := Encounters(); err != nil {
		t.Fatal(err)
	}
	saved := encAll
	defer func() { encAll = saved }()
	encAll = append(append([]Encounter{}, saved...), Encounter{Boss: NameAndariel, Class: "rowtest", Enabled: true, PreAntidotes: 3, CarryAntidotes: 5})
	for _, c := range []struct{ knob, want int }{{0, 3}, {2, 2}, {-1, 0}} {
		f := newFake()
		f.level, f.area, f.antidotes, f.class = 30, AreaCatacombs4, 8, "rowtest"
		b := f.addBoss(Mon{Class: ClassAndariel, Name: "Andariel", Pos: Pt{200, 100}, UniqueNo: -1}, AreaCatacombs4, 60)
		b.dmg = 0
		f.lootN = 1
		if _, err := run(t, NameAndariel, f, Opts{PreAntidotes: c.knob}); err != nil {
			t.Fatalf("knob %d: %v %v", c.knob, err, f.log)
		}
		if got := f.did("antidote"); got != c.want {
			t.Errorf("knob %d: %d antidotes, want %d", c.knob, got, c.want)
		}
	}
}

// Card slantidote8: the shipped row drinks all 8 before the pull (knob 0), for a melee and a caster build.
func TestPreAntidoteEightShipped(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		f := newFake()
		f.level, f.area, f.antidotes, f.class = 30, AreaCatacombs4, 12, class
		b := f.addBoss(Mon{Class: ClassAndariel, Name: "Andariel", Pos: Pt{200, 100}, UniqueNo: -1}, AreaCatacombs4, 60)
		b.dmg = 0
		f.lootN = 1
		if _, err := run(t, NameAndariel, f, Opts{}); err != nil {
			t.Fatalf("%s: %v %v", class, err, f.log)
		}
		if got := f.did("antidote"); got != 8 {
			t.Errorf("%s: %d antidotes drunk, want 8", class, got)
		}
	}
}
