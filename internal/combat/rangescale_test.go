package combat

import (
	"testing"

	"d2lod-bot/internal/delivery"
)

// Card slotwhen: a level-scaled reach is data (skillMeta.RangeByLevel), not a skill name in makeSpec.
func TestRangeByLevelFormula(t *testing.T) {
	// Kolbot's Static Field reach, floor((lvl+4)*2/3), as it was before the data row.
	old := func(l int) int { return (l + 4) * 2 / 3 }
	sf := skillMeta{RangeByLevel: &delivery.RangeScale{Base: 4, Mul: 2, Div: 3}}
	for l := 1; l <= 30; l++ {
		if got := sf.rangeAt(l); got != old(l) {
			t.Errorf("Static Field level %d: range %d, want %d", l, got, old(l))
		}
	}
	// a second build's row (a Paladin style aura-reach, 1 per 2 levels from 6) uses the same field.
	pal := skillMeta{Range: 3, RangeByLevel: &delivery.RangeScale{Base: 6, Mul: 1, Div: 2}}
	if got := pal.rangeAt(10); got != 8 {
		t.Errorf("scaled row level 10: %d, want 8", got)
	}
	if got := (skillMeta{Range: 7}).rangeAt(10); got != 7 {
		t.Errorf("plain row keeps its range, got %d", got)
	}
}

func TestMakeSpecStaticFieldRange(t *testing.T) {
	cat := testCatalog()
	for _, l := range []int{1, 6, 12, 20} {
		sp, ok := makeSpec(cat, "Static Field", l)
		if !ok {
			t.Fatal("Static Field unknown")
		}
		if want := (l + 4) * 2 / 3; sp.Range != want {
			t.Errorf("level %d: Range %d, want %d", l, sp.Range, want)
		}
	}
}
