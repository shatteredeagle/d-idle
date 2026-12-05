package tracedetect

import (
	"os"
	"strings"
	"testing"
)

func run(t *testing.T, name string) Report {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := Analyze(f, Default())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func counts(r Report) map[string]int {
	m := map[string]int{}
	for _, v := range r.Verdicts {
		m[v.Detector] = v.Count
	}
	return m
}

func TestPositive(t *testing.T) {
	r := run(t, "positive.txt")
	c := counts(r)
	want := map[string]int{
		DPotions: 3, // 2 in a fight that stayed above 70%, 1 guard drink at 88%; the 30% drink is fine
		DBoss:    1, // 9.5 s idle at dist 2
		DNothing: 2, // a failed cast and an attack with no hostile
		DLoot:    4, // pack full item + 3 skipped for no room
		DNested:  2, // late tick, refused nested fight
		DPinned:  1, // the same idle, 9.5 s with a hostile adjacent
		DPhase:   3, // traveling, fighting, in_town
	}
	for d, n := range want {
		if c[d] != n {
			t.Errorf("%s = %d, want %d\n%+v", d, c[d], n, r.Findings)
		}
	}
	if len(r.Phases) == 0 || r.Phases[0].State != "traveling" || r.Phases[0].Secs != 40 {
		t.Errorf("phases %+v", r.Phases)
	}
}

func TestClean(t *testing.T) {
	r := run(t, "clean.txt")
	for d, n := range counts(r) {
		if n != 0 && d != DPhase {
			t.Errorf("%s = %d on a clean log: %+v", d, n, r.Findings)
		}
	}
}

// The Neo case: fights nested in a retreat walk, 0 attacks for 12 s, the records all land at once.
func TestNeo(t *testing.T) {
	r := run(t, "neo.txt")
	c := counts(r)
	if c[DNested] != 1 {
		t.Errorf("nested = %d, want 1: %+v", c[DNested], r.Findings)
	}
	if c[DPinned] < 2 {
		t.Errorf("pinned = %d, want the 12 s idle and the 0-attack fight records: %+v", c[DPinned], r.Findings)
	}
}

func TestJSONLine(t *testing.T) {
	e, ok := ParseLine([]byte(`{"time":"2026-11-02T02:40:19.5-05:00","level":"INFO","msg":"loot: pack full, item left on the ground","item":"x","id":83}`))
	if !ok || e.KV["item"] != "x" {
		t.Fatalf("%v %+v", ok, e)
	}
	r, _ := Analyze(strings.NewReader(`{"time":"2026-11-02T02:40:19.5-05:00","level":"INFO","msg":"loot: pack full, item left on the ground","item":"x"}`), Default())
	if counts(r)[DLoot] != 1 {
		t.Errorf("%+v", r)
	}
}

// A real excerpt of a lab Sorceress run: a crowd of 23, fights started inside the retreat walk (the Neo shape).
func TestRealSorceressExcerpt(t *testing.T) {
	c := counts(run(t, "real-sorc.txt"))
	if c[DNested] < 1 {
		t.Errorf("nested = %d, want the fights started inside a fight", c[DNested])
	}
	if c[DPotions] != 0 {
		t.Errorf("potions = %d: the drink at 63%% life is not a waste", c[DPotions])
	}
}

func TestDrinkAtHighLife(t *testing.T) {
	r, _ := Analyze(strings.NewReader(`time=2026-12-05T10:00:00.000-05:00 level=INFO msg=journal ev=engage code=preempted_by fight=1 hostiles=2 hp=92 act=drink-life
time=2026-12-05T10:00:01.000-05:00 level=INFO msg=journal ev=engage code=preempted_by fight=1 hostiles=2 hp=40 act=drink-life
`), Default())
	if c := counts(r); c[DPotions] != 1 {
		t.Errorf("potions = %d, want 1", c[DPotions])
	}
}

// The pack-full line and the pickup summary of the same drop count once.
func TestLootCountedOnce(t *testing.T) {
	r, _ := Analyze(strings.NewReader(`time=2026-12-05T10:00:00.000-05:00 level=INFO msg="loot: pack full, item left on the ground" item=x
time=2026-12-05T10:00:00.500-05:00 level=INFO msg="loot: 1 seen, picked 0, skipped 1 (1x no room), gold +0"
`), Default())
	if c := counts(r); c[DLoot] != 1 {
		t.Errorf("loot = %d, want 1", c[DLoot])
	}
}

// The Neo 10 hour "Returning to town" (card stalls, 2026-12-05): the owner stopped the bot at 23:25 (state line, final
// status, child ended), the next process started at 09:29. A stay ends with its process; it must not run across the gap.
func TestStayEndsWithTheProcess(t *testing.T) {
	r := run(t, "neo-stop.txt")
	for _, p := range r.Phases {
		if p.MaxSecs > 600 {
			t.Fatalf("state %s: a stay of %.0f s across a process restart", p.State, p.MaxSecs)
		}
	}
}

// Depth 2 is the nestfight design (an approach walk may yield into one fight); depth 3 is a finding.
func TestNestDepthAllowed(t *testing.T) {
	line := func(sec int, phase string, f int) string {
		return "time=2026-12-05T16:00:" + string(rune('0'+sec/10)) + string(rune('0'+sec%10)) + ".000-05:00 level=INFO msg=journal ev=fight phase=" + phase + " fight=" + string(rune('0'+f)) + " dur=1000\n"
	}
	two := line(1, "start", 1) + line(2, "start", 2) + line(3, "end", 2) + line(4, "end", 1)
	three := line(1, "start", 1) + line(2, "start", 2) + line(3, "start", 3) + line(4, "end", 3) + line(5, "end", 2) + line(6, "end", 1)
	if r, _ := Analyze(strings.NewReader(two), Default()); counts(r)[DNested] != 0 {
		t.Errorf("depth 2 flagged: %+v", r.Findings)
	}
	if r, _ := Analyze(strings.NewReader(three), Default()); counts(r)[DNested] != 1 {
		t.Errorf("depth 3 not flagged: %+v", r.Findings)
	}
}
