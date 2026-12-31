package itemreq_test

import (
	"testing"

	"d2lod-bot/internal/d2dmerc"
	"d2lod-bot/internal/itemreq"
)

// The zero Item carries no stats, and Stats converts field for field to the stat type FillScore reads.
func TestItemStatsZeroAndConvert(t *testing.T) {
	if (itemreq.Item{Code: "cap", Identified: true}).Stats != nil {
		t.Fatal("zero Item must carry no stats")
	}
	in := []itemreq.Stat{{ID: 0, Value: 5}, {ID: 19, Param: 1, Value: 40}}
	for i, s := range in {
		if got := d2dmerc.Stat(s); got != (d2dmerc.Stat{ID: s.ID, Param: s.Param, Value: s.Value}) {
			t.Fatalf("stat %d converts to %+v", i, got)
		}
	}
}
