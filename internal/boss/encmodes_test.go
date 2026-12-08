package boss

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func ip(v int) *int { return &v }

// Rows without modes are untouched in every mode: zero diff over the shipped data.
func TestForModeNoBlockIsIdentity(t *testing.T) {
	if _, err := Encounters(); err != nil {
		t.Fatal(err)
	}
	if len(encAll) == 0 {
		t.Fatal("no rows")
	}
	for _, e := range encAll {
		if e.Modes != nil {
			t.Errorf("%s/%s: shipped row carries a modes block; hardcore values are not filled yet", e.Boss, e.Class)
		}
		for _, m := range []string{"", "softcore", "hardcore"} {
			got, err := e.ForMode(m)
			if err != nil || !reflect.DeepEqual(got, e) {
				t.Errorf("%s/%s mode %q: changed or error %v", e.Boss, e.Class, m, err)
			}
		}
	}
}

// The merge works the same on an unscoped row and on a class row (two builds).
func TestForModeHardcoreMerge(t *testing.T) {
	if _, err := Encounters(); err != nil {
		t.Fatal(err)
	}
	var unscoped, scoped *Encounter
	for i := range encAll {
		e := &encAll[i]
		if !e.Enabled {
			continue
		}
		if e.Class == "" && e.Style == "" && unscoped == nil {
			unscoped = e
		}
		if e.Class != "" && scoped == nil {
			scoped = e
		}
	}
	if unscoped == nil || scoped == nil {
		t.Fatal("need an unscoped and a class row")
	}
	for _, base := range []Encounter{*unscoped, *scoped} {
		e := base
		e.Modes = &EncModes{Hardcore: &EncOverride{ChickenPct: ip(base.ChickenPct + 1), Source: "U test only, not shipped"}}
		hc, err := e.ForMode("hardcore")
		if err != nil || hc.ChickenPct != base.ChickenPct+1 || hc.RetreatPct != base.RetreatPct {
			t.Errorf("%s/%s: %+v err %v", base.Boss, base.Class, hc.ChickenPct, err)
		}
		if sc, _ := e.ForMode("softcore"); sc.ChickenPct != base.ChickenPct {
			t.Errorf("%s/%s: softcore changed", base.Boss, base.Class)
		}
		// the merged row is validated: a chicken line above the retreat line is an error
		e.Modes.Hardcore.ChickenPct = ip(base.RetreatPct)
		if _, err := e.ForMode("hardcore"); err == nil || !strings.Contains(err.Error(), "chickenPct") {
			t.Errorf("%s: bad merge accepted: %v", base.Boss, err)
		}
		e.Modes.Hardcore = &EncOverride{ChickenPct: ip(20)}
		if _, err := e.ForMode("hardcore"); err == nil || !strings.Contains(err.Error(), "source") {
			t.Errorf("%s: no source accepted: %v", base.Boss, err)
		}
		if _, err := e.ForMode("nightmare"); err == nil || !strings.Contains(err.Error(), "nightmare") {
			t.Errorf("unknown mode: %v", err)
		}
	}
}

func TestEncModesStrictJSON(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`{"hardcore":{"chickenPct":20,"source":"U x"}}`, ""},
		{`{"softcore":{"chickenPct":20,"source":"U x"}}`, "softcore"},
		{`{"hardcore":{"chickenPcts":20,"source":"U x"}}`, "chickenPcts"},
	} {
		var m EncModes
		err := json.Unmarshal([]byte(c.in), &m)
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.in, err)
		}
	}
}
