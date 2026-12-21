package boss

import "testing"

// Opts.PreAntidotes (knob boss.preAntidotes): 0 keeps the script's one drink under PreAntidoteBelow, N drinks N in a row
// before the first attack (the stacking probe of card antidotestack), -1 drinks none. Reactive hazard drinks are not counted.
func TestPreAntidoteCount(t *testing.T) {
	for _, c := range []struct{ knob, kit, want int }{{0, 8, 8}, {0, 3, 3}, {-1, 8, 0}, {2, 8, 2}, {6, 8, 6}, {6, 3, 3}} {
		f := newFake()
		f.level, f.area, f.antidotes = 30, AreaCatacombs4, c.kit
		b := f.addBoss(Mon{Class: ClassAndariel, Name: "Andariel", Pos: Pt{200, 100}, UniqueNo: -1}, AreaCatacombs4, 60)
		b.dmg = 0
		f.lootN = 1
		if _, err := run(t, NameAndariel, f, Opts{PreAntidotes: c.knob}); err != nil {
			t.Fatalf("knob %d: %v %v", c.knob, err, f.log)
		}
		if got := f.did("antidote"); got != c.want {
			t.Errorf("knob %d kit %d: %d antidotes, want %d: %v", c.knob, c.kit, got, c.want, f.log)
		}
	}
}
