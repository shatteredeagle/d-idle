package decide

import "testing"

// Owner rule 2026-12-05: softcore and hardcore decide identically; only the consequences of death differ. Hardcore
// creation is refused today (charsel HardcoreBuilt = false), so this is latent; the test keeps it from creeping back.
// Walk the whole rule-file universe (every context of every point, both hc values): same risk class, same streak
// length N, same untrained default. Also built from observations of two classes: the hc flag never reaches the key.
func TestHardcoreDecidesLikeSoftcore(t *testing.T) {
	cat := mustCat(t)
	n := 0
	for _, p := range cat.Points {
		ctxs, err := cat.Contexts(p.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range ctxs {
			if c.Fields["hc"] != "normal" {
				continue
			}
			hard := Context{Point: c.Point, Fields: map[string]string{}}
			for k, v := range c.Fields {
				hard.Fields[k] = v
			}
			hard.Fields["hc"] = "hardcore"
			hard.Key = makeKey(hard.Point, hard.Fields)
			rs, err1 := cat.RiskClass(c)
			rh, err2 := cat.RiskClass(hard)
			ds, err3 := cat.Default(c)
			dh, err4 := cat.Default(hard)
			if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
				t.Fatalf("%s: %v %v %v %v", c.Key, err1, err2, err3, err4)
			}
			if rs != rh || ds != dh {
				t.Errorf("%s: softcore %s/%s, hardcore %s/%s", c.Key, rs, ds, rh, dh)
			}
			n++
		}
	}
	if n == 0 {
		t.Fatal("empty universe")
	}
	t.Logf("%d contexts compared", n)
}

func TestHardcoreFlagNeverReachesTheKey(t *testing.T) {
	cat := mustCat(t)
	for _, class := range []string{"sorceress", "paladin"} {
		soft := baseObs(cat, class)
		hard := soft.with(map[string]string{"hc": "hardcore"}, nil)
		a, err := cat.Build("t0.retreat.drink", soft, 1, nil)
		if err != nil {
			t.Fatal(err)
		}
		b, err := cat.Build("t0.retreat.drink", hard, 1, nil)
		if err != nil {
			t.Fatal(err)
		}
		if a.Key != b.Key {
			t.Errorf("%s: %s != %s", class, a.Key, b.Key)
		}
	}
}
