package danger

import (
	"math"
	"strings"
	"testing"

	"d2lod-bot/internal/data"
)

// Rows copied from the extracted monstats.tsv / monlvl.tsv (V read): Andariel (level 12 Normal, Hell on area level 75),
// skeleton1 (physical only), clawviper3 (A1 plus El1 fire 100 percent 50 to 91, level 18).
func elemRows() (*data.DB, map[string]*data.Monster) {
	ml := make([]*data.MonLevel, 76)
	set := func(l int, dm [3]int) { ml[l] = &data.MonLevel{Level: l, DM: dm, HP: [3]int{100, 100, 100}} }
	set(12, [3]int{8, 11, 15})
	set(18, [3]int{12, 16, 22})
	set(75, [3]int{46, 61, 85})
	andy := &data.Monster{Key: "andariel", Elem: [3]data.MonElem{{Type: "pois", Pct: 100, Min: 33, Max: 33}}}
	andy.A1Min, andy.A1Max = [3]int{76, 180, 180}, [3]int{238, 220, 220}
	skel := &data.Monster{Key: "skeleton1"}
	skel.A1Min, skel.A1Max = [3]int{34, 40, 40}, [3]int{101, 100, 100}
	skel.A2Min, skel.A2Max = [3]int{34, 40, 40}, [3]int{101, 105, 105}
	viper := &data.Monster{Key: "clawviper3", Elem: [3]data.MonElem{{Type: "fire", Pct: 100, Min: 50, Max: 91}}}
	viper.A1Min, viper.A1Max = [3]int{51, 60, 60}, [3]int{92, 80, 80}
	viper.A2Min, viper.A2Max = [3]int{59, 60, 60}, [3]int{101, 105, 105}
	return &data.DB{MonLevels: ml}, map[string]*data.Monster{"andariel": andy, "skeleton1": skel, "clawviper3": viper}
}

func TestElemDMPctGolden(t *testing.T) {
	db, ms := elemRows()
	cases := []struct {
		key     string
		mlvl, d int
		off, on float64
	}{
		// Andariel Normal: phys (76+238)/2 = 157 percent x 8 = 12.56; poison 33 percent x 8 = 2.64 (measured 17 to 23 per hit)
		{"andariel", 12, 0, 12.56 + 33, 12.56 + 2.64},
		// Andariel Hell at monster level 75: 200 x 85 / 100 = 170, poison 28.05
		{"andariel", 75, 2, 170 + 33, 170 + 28.05},
		// physical only: the switch changes nothing
		{"skeleton1", 12, 0, 67.0 * 8 / 100, 67.0 * 8 / 100},
		{"skeleton1", 75, 2, 71.0 * 85 / 100, 71.0 * 85 / 100},
		// elemental with an attack: A1 71 and A2 80 percent, mean 75.5 x 12 = 9.06; fire 70.5 x 12 = 8.46; points 70.5
		{"clawviper3", 18, 0, 75.5*12/100 + 70.5, 75.5*12/100 + 70.5*12/100},
	}
	for _, c := range cases {
		for _, on := range []bool{false, true} {
			_, _, _, got, err := stats(db, ms[c.key], c.mlvl, c.d, Params{ElemDMPct: on})
			if err != nil {
				t.Fatal(err)
			}
			want := c.off
			if on {
				want = c.on
			}
			if math.Abs(got-want) > 0.01 {
				t.Errorf("%s d%d elemDMPct=%v: dmg %.3f want %.3f", c.key, c.d, on, got, want)
			}
		}
	}
	// the physical term alone is the 37 percent shortfall the doc names; with the corrected poison it is 15.2 vs 20
	_, _, _, on, _ := stats(db, ms["andariel"], 12, 0, Params{ElemDMPct: true})
	if on < 20*0.7 {
		t.Errorf("andariel with poison %.2f is not within 30 percent of 20", on)
	}
}

func TestElemDMPctNoRatioKeepsPoints(t *testing.T) {
	db, ms := elemRows()
	m := *ms["clawviper3"]
	m.NoRatio = true
	_, _, _, on, err := stats(db, &m, 18, 0, Params{ElemDMPct: true})
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, off, _ := stats(db, &m, 18, 0, Params{})
	if on != off {
		t.Errorf("NoRatio row: %.2f with the switch, %.2f without", on, off)
	}
}

func TestElemDMPctErrorNamesCause(t *testing.T) {
	db, ms := elemRows()
	_, _, _, _, err := stats(db, ms["andariel"], 200, 2, Params{ElemDMPct: true})
	if err == nil || !strings.Contains(err.Error(), `"andariel"`) || !strings.Contains(err.Error(), "monlvl") || !strings.Contains(err.Error(), DiffNames[2]) {
		t.Fatalf("error does not name monster, difficulty and table: %v", err)
	}
	// off: the old reading never errors
	if _, _, _, _, err := stats(db, ms["andariel"], 200, 2, Params{}); err != nil {
		t.Fatal(err)
	}
}

// Zero-diff: the shipped parameters leave the table as it was.
func TestElemDMPctDefaultOff(t *testing.T) {
	if DefaultParams().ElemDMPct {
		t.Fatal("ElemDMPct must default to false")
	}
}

// A monster with no physical attack column keeps its elemental pair (Skeleton Mage: fire 4 to 12 at Normal, V read
// decomp45); a melee monster is unchanged. A second monster shape (physical plus elemental) is covered above.
func TestElemOnlyAttackKeepsDamage(t *testing.T) {
	db, ms := elemRows()
	mage := &data.Monster{Key: "skmage_fire1", Elem: [3]data.MonElem{{Type: "fire", Pct: 100, Min: 4, Max: 12}}}
	_, _, th, dmg, err := stats(db, mage, 12, 0, Params{})
	if err != nil {
		t.Fatal(err)
	}
	if dmg != 8 || th != 0 {
		t.Errorf("elem-only dmg %.2f th %.2f, want 8 and 0", dmg, th)
	}
	_, _, _, on, _ := stats(db, mage, 12, 0, Params{ElemDMPct: true})
	if math.Abs(on-8.0*8/100) > 0.01 {
		t.Errorf("elem-only percent dmg %.3f", on)
	}
	_, _, _, sk, _ := stats(db, ms["skeleton1"], 12, 0, Params{})
	if math.Abs(sk-67.0*8/100) > 0.01 {
		t.Errorf("melee changed: %.3f", sk)
	}
}
