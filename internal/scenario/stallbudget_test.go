package scenario

import "testing"

func TestBudgetValidateStall(t *testing.T) {
	for _, c := range []struct {
		b  Budget
		ok bool
	}{
		{Budget{}, true},
		{Budget{StallLines: 300}, true},
		{Budget{StallLines: 300, StallSignals: "xp,kills"}, true},
		{Budget{StallLines: -1}, false},
		{Budget{StallSignals: "xp"}, false},
		{Budget{StallLines: 300, StallSignals: "quest"}, false},
	} {
		if err := c.b.validateStall("t"); (err == nil) != c.ok {
			t.Errorf("%+v: %v", c.b, err)
		}
	}
	if l := (Budget{StallSignals: "xp,gold"}).StallSignalList(); len(l) != 2 || l[1] != "gold" {
		t.Fatalf("%v", l)
	}
}
