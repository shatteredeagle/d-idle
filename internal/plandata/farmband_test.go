package plandata

import (
	"strings"
	"testing"
)

func TestFarmBandShipped(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range f.Classes() {
		bs, err := f.Bands("normal", class)
		if err != nil || len(bs) == 0 {
			t.Fatalf("%s: %v %d bands", class, err, len(bs))
		}
	}
}

// Table over clvl 12 to 30 for the default Sorceress and the Paladin: every level is held by some band, the caster
// leaves the five weak Act 1 fields at 13 for the Catacombs (the measured fix), and Tal Rasha needs the Summoner.
func TestFarmBandPickTwoClasses(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"sorceress", "paladin"} {
		for l := 12; l <= 26; l++ {
			b, ok, err := f.Pick("normal", class, l, nil, false)
			if err != nil || !ok {
				t.Fatalf("%s clvl %d: ok=%v err=%v", class, l, ok, err)
			}
			if l < b.MinLevel || l > b.MaxLevel {
				t.Fatalf("%s clvl %d: band %s holds %d..%d", class, l, b.ID, b.MinLevel, b.MaxLevel)
			}
		}
	}
	for l := 13; l <= 17; l++ {
		b, _, _ := f.Pick("normal", "sorceress", l, nil, false)
		if b.ID != "catacombs" {
			t.Errorf("sorceress clvl %d: band %s, want catacombs", l, b.ID)
		}
	}
	if b, _, _ := f.Pick("normal", "paladin", 13, nil, false); b.ID != "catacombs" {
		t.Errorf("paladin clvl 13: %s", b.ID)
	}
	b, _, _ := f.Pick("normal", "sorceress", 26, nil, false)
	if b.ID == "tal_rasha_tombs" {
		t.Error("tal rasha picked without summoner_done")
	}
	b, _, _ = f.Pick("normal", "sorceress", 26, map[string]bool{"summoner_done": true}, false)
	if b.ID != "tal_rasha_tombs" {
		t.Errorf("with the summoner done at 26: %s", b.ID)
	}
	if b, _, _ := f.Pick("normal", "sorceress", 8, nil, true); !b.LowGold {
		t.Errorf("low gold at 8: %s, want the gold errand", b.ID)
	}
	if b, _, _ := f.Pick("normal", "sorceress", 8, nil, false); b.LowGold {
		t.Error("gold errand picked with gold in hand")
	}
}

func TestFarmBandErrorsNameTheInput(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Pick("normal", "witch", 20, nil, false); err == nil || !strings.Contains(err.Error(), "witch") {
		t.Errorf("unknown class: %v", err)
	}
	if _, _, err := f.Pick("hell", "sorceress", 20, nil, false); err == nil || !strings.Contains(err.Error(), "hell") {
		t.Errorf("unknown difficulty: %v", err)
	}
}

func TestFarmBandValidator(t *testing.T) {
	good := `{"schema":"farmband/1","families":{"a":["x"]},"difficulties":{"normal":{"a":{"bands":[{"id":"b","areas":[2],"minLevel":1,"maxLevel":4,"tag":"V","why":"w"}]}}}}`
	if _, err := ParseFarmBand([]byte(good), nil); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]string{
		"schema":      strings.Replace(good, "farmband/1", "farmband/2", 1),
		"levels":      strings.Replace(good, `"maxLevel":4`, `"maxLevel":0`, 1),
		"tag":         strings.Replace(good, `"tag":"V"`, `"tag":"R"`, 1),
		"family":      strings.Replace(good, `"normal":{"a"`, `"normal":{"zz"`, 1),
		"area":        strings.Replace(good, `[2]`, `[9999]`, 1),
		"unknown key": strings.Replace(good, `"why":"w"`, `"why":"w","x":1`, 1),
	} {
		if _, err := ParseFarmBand([]byte(mut), func(id int) bool { return id < 1000 }); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
