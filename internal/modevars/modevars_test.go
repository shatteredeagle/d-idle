package modevars

import (
	"os"
	"strings"
	"sync"
	"testing"

	"d2lod-bot/internal/env"
	"d2lod-bot/internal/resource"
)

var regOnce sync.Once

// registerResourceKnobs mirrors cmd/d2bot: the resource knobs exist only after registration.
func registerResourceKnobs() { regOnce.Do(func() { env.RegisterKnobs(resource.Knobs) }) }

var classes = []string{"sorceress", "barbarian"}

const good = `{"mode":"hardcore","knobs":{"combat.chickenPct":{"value":45,"tag":"S","source":"x"}},
"classes":{"barbarian":{"combat.crowdPortalPct":{"value":60,"tag":"U","source":"y"}}}}`

func TestShippedFileLoads(t *testing.T) {
	registerResourceKnobs()
	o, err := Load("../../data/modevars/hardcore.json", "hardcore", classes)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Knobs) == 0 {
		t.Fatal("no rows")
	}
	for k, r := range o.Knobs {
		if r.Tag == "V" {
			t.Errorf("%s: nothing is verified yet", k)
		}
		if !strings.Contains(r.Source, "UNVERIFIED") {
			t.Errorf("%s: source must say UNVERIFIED", k)
		}
	}
	if _, err := os.Stat("../../data/modevars/hardcore.json"); err != nil {
		t.Fatal(err)
	}
}

func TestValuesTwoClasses(t *testing.T) {
	o, err := Parse([]byte(good), "hardcore", classes)
	if err != nil {
		t.Fatal(err)
	}
	s, b := o.Values("sorceress"), o.Values("barbarian")
	if s["combat.chickenPct"] != 45 || b["combat.chickenPct"] != 45 {
		t.Error("shared row missing")
	}
	if _, ok := s["combat.crowdPortalPct"]; ok {
		t.Error("barbarian row leaked to sorceress")
	}
	if b["combat.crowdPortalPct"] != 60 {
		t.Error("class row missing")
	}
}

func TestErrorsNameTheOffender(t *testing.T) {
	cases := map[string]string{
		`{"mode":"hardcore","knobs":{"combat.nope":{"value":1,"tag":"S","source":"x"}}}`:          "combat.nope",
		`{"mode":"hardcore","knobs":{"combat.chickenPct":{"value":99,"tag":"S","source":"x"}}}`:   "outside range",
		`{"mode":"hardcore","knobs":{"combat.chickenPct":{"value":40,"tag":"Q","source":"x"}}}`:   `tag "Q"`,
		`{"mode":"hardcore","knobs":{"combat.chickenPct":{"value":40,"tag":"S","source":""}}}`:    "no source",
		`{"mode":"hardcore","classes":{"wizard":{}}}`:                                             "wizard",
		`{"mode":"softcore","knobs":{}}`:                                                          "softcore",
		`{"mode":"hardcore","knobz":{}}`:                                                          "knobz",
		`{"mode":"hardcore","classes":{"barbarian":{"zz.q":{"value":1,"tag":"S","source":"x"}}}}`: "zz.q",
	}
	for in, want := range cases {
		_, err := Parse([]byte(in), "hardcore", classes)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err %v, want %q", in, err, want)
		}
	}
}
