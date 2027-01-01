package combat

import (
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// byte-identical: with the default row, the fighter's tuning after the profile's safety rule is the same with and
// without the band step, for every class profile in the data (the Sorceress and the Paladin among them).
func TestBandTuneDefaultRowChangesNothing(t *testing.T) {
	f := &Fighter{e: &env.Env{}}
	seen := map[string]bool{}
	for i := range Profiles() {
		p := &Profiles()[i]
		seen[p.Class] = true
		before := (&SafetyRule{}).apply(env.DefaultCombatTuning())
		if p.Safety != nil {
			before = p.Safety.apply(env.DefaultCombatTuning())
		}
		for _, diff := range []d2.Difficulty{d2.Normal, d2.Nightmare, d2.Hell} {
			for _, lvl := range []int{1, 8, 16, 40, 99} {
				if got := f.bandTune(before, lvl, diff); got != before {
					t.Fatalf("%s clvl %d %v: tune changed %+v -> %+v", p.Class, lvl, diff, before, got)
				}
			}
		}
	}
	if !seen["sorceress"] || !seen["paladin"] {
		t.Fatalf("need the sorceress and paladin profiles, saw %v", seen)
	}
}

func TestBandTuneNonDefaultRowApplies(t *testing.T) {
	tb, err := ParseBandTable([]byte(`{"rows":[
		{"name":"d","minLevel":1,"maxLevel":99,"difficulty":"any"},
		{"name":"low","minLevel":1,"maxLevel":10,"difficulty":"normal","drinkLifePct":70,"chickenPct":30}]}`))
	if err != nil {
		t.Fatal(err)
	}
	old := bandHealth
	bandHealth = tb
	defer func() { bandHealth = old }()
	f := &Fighter{e: &env.Env{}}
	base := env.DefaultCombatTuning()
	got := f.bandTune(base, 5, d2.Normal)
	want := base
	want.DrinkLifePct, want.ChickenPct = 70, 30
	if got != want {
		t.Fatalf("banded %+v want %+v", got, want)
	}
	if f.bandTune(base, 12, d2.Normal) != base || f.bandTune(base, 5, d2.Hell) != base {
		t.Fatal("a level or difficulty outside the band must keep the knobs")
	}
}

func TestBandTuneUnknownKeepsTuneAndNamesError(t *testing.T) {
	var buf strings.Builder
	f := &Fighter{e: &env.Env{Log: newBufLogger(&buf)}}
	base := env.DefaultCombatTuning()
	if got := f.bandTune(base, 0, d2.Normal); got != base {
		t.Fatal("unknown clvl changed the tune")
	}
	f.bandTune(base, 0, d2.Normal) // logged once only
	if n := strings.Count(buf.String(), "bandhealth: unknown clvl 0"); n != 1 {
		t.Fatalf("want one named log line, got %d in %q", n, buf.String())
	}
}

func newBufLogger(w *strings.Builder) *slog.Logger {
	return slog.New(slog.NewTextHandler(w, nil))
}
