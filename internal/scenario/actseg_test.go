package scenario

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

type fakeMin struct{ area, clvl, kills, deaths, potUsed, gold int }

// fakeLog builds a bot log: one minute line per entry, extra lines (kills, merc deaths, purchases) after the entry index.
func fakeLog(mins []fakeMin, extra map[int][]string) string {
	var b strings.Builder
	for i, m := range mins {
		fmt.Fprintf(&b, `{"time":"2026-12-02T08:00:%02d.0Z","level":"INFO","msg":"minute","area":%d,"clvl":%d,"kills":%d,"deaths":%d,"potionsUsed":%d,"gold":%d,"stashGold":0}`+"\n", i, m.area, m.clvl, m.kills, m.deaths, m.potUsed, m.gold)
		for _, e := range extra[i] {
			b.WriteString(e + "\n")
		}
	}
	return b.String()
}

func killLine(mon string) string {
	return fmt.Sprintf(`{"time":"2026-12-02T08:00:00.0Z","level":"INFO","msg":"combat kill","monster":%q,"boss":true,"class":156}`, mon)
}

const mercDied = `{"time":"2026-12-02T08:00:00.0Z","level":"INFO","msg":"merc: died"}`

func bought(item string) string {
	return fmt.Sprintf(`{"time":"2026-12-02T08:00:00.0Z","level":"INFO","msg":"shop: bought","item":%q,"price":30}`, item)
}

// Two classes: a Paladin that kills Andariel and enters act 2, and a Sorceress that runs out of time in act 1.
func TestActSegmentsTwoClasses(t *testing.T) {
	pal := fakeLog([]fakeMin{
		{2, 1, 3, 0, 0, 100}, {9, 5, 20, 0, 1, 150}, {37, 12, 90, 1, 5, 300}, {37, 13, 120, 1, 9, 350},
		{40, 14, 125, 1, 9, 360}, {41, 15, 160, 1, 12, 500},
	}, map[int][]string{1: {bought("Minor Healing Potion"), bought("Scroll of Town Portal"), mercDied}, 3: {killLine("Andariel")}, 5: {mercDied, bought("Minor Mana Potion")}})
	segs, err := ActSegments(strings.NewReader(pal), 1200)
	if err != nil || len(segs) != 2 {
		t.Fatalf("segments %+v err %v", segs, err)
	}
	a1, a2 := segs[0], segs[1]
	if a1.Act != 1 || a1.EntryMin != 1 || a1.ExitMin != 4 || a1.ClvlIn != 1 || a1.ClvlOut != 13 || a1.Deaths != 1 || a1.Kills != 120 ||
		!a1.BossKilled || a1.BossMin != 4 || a1.End != EndBossKilled || a1.MercDeaths != 1 || a1.PotionsBought != 1 || a1.PotionsUsed != 9 || a1.GoldIn != 100 || a1.GoldOut != 350 {
		t.Fatalf("act 1 %+v", a1)
	}
	if a2.Act != 2 || a2.EntryMin != 5 || a2.ExitMin != 6 || a2.Kills != 40 || a2.Deaths != 0 || a2.BossKilled || a2.End != EndRunEnded || a2.MercDeaths != 1 || a2.PotionsBought != 1 {
		t.Fatalf("act 2 %+v", a2)
	}

	sorc := fakeLog([]fakeMin{{2, 1, 3, 0, 0, 100}, {2, 8, 90, 0, 3, 90}, {3, 9, 120, 0, 3, 90}}, nil)
	segs, err = ActSegments(strings.NewReader(sorc), 3)
	if err != nil || len(segs) != 1 || segs[0].End != EndTimeCap || segs[0].BossMin != -1 || segs[0].BossKilled {
		t.Fatalf("sorc %+v err %v", segs, err)
	}
	var out bytes.Buffer
	ActRows(&out, "Sorceress", segs, 3)
	if !strings.Contains(out.String(), "time_cap") || !strings.Contains(out.String(), "summary: Sorceress") {
		t.Fatalf("rows:\n%s", out.String())
	}
}

func TestActSegmentsStalled(t *testing.T) {
	mins := []fakeMin{{2, 3, 10, 0, 0, 0}}
	for i := 0; i < 40; i++ {
		mins = append(mins, fakeMin{2, 4, 20, 0, 0, 0})
	}
	segs, err := ActSegments(strings.NewReader(fakeLog(mins, nil)), 1200)
	if err != nil || segs[0].End != EndStalled {
		t.Fatalf("%+v %v", segs, err)
	}
	if _, err := ActSegments(strings.NewReader("not a log\n"), 10); err == nil {
		t.Fatal("a file without minute lines must be an error")
	}
}

func TestBossKilledAssert(t *testing.T) {
	as := []Assert{{Kind: ABossKilled, Code: "andariel"}, {Kind: ABossKilled, Code: "Duriel"}}
	for _, a := range as {
		if err := a.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	if (Assert{Kind: ABossKilled}).Validate() == nil {
		t.Fatal("boss_killed without code must not validate")
	}
	log := fakeLog([]fakeMin{{2, 1, 0, 0, 0, 0}, {37, 20, 5, 0, 0, 0}}, map[int][]string{1: {killLine("Andariel"), killLine("Andariel's minion")}})
	lines, ok := CollectLog(as, []byte(log), 10)
	if !ok {
		t.Fatal("log not read")
	}
	rs := Evaluate(as, State{Has: []string{"log"}, LogLines: lines})
	if !rs[0].OK || rs[1].OK || rs[0].Want != "boss killed: andariel" {
		t.Fatalf("%+v", rs)
	}
}

// A boss that dies to the minions after the fight loop ended has the observer's killtime line and no `combat kill`.
func TestBossKilledAssertAcceptsObserverKill(t *testing.T) {
	as := []Assert{{Kind: ABossKilled, Code: "Andariel"}}
	log := fakeLog([]fakeMin{{2, 1, 0, 0, 0, 0}, {37, 20, 5, 0, 0, 0}}, map[int][]string{1: {`{"time":"2026-01-01T00:00:30Z","level":"INFO","msg":"killtime","monster":"Andariel","area":37}`}})
	lines, ok := CollectLog(as, []byte(log), 10)
	if !ok {
		t.Fatal("log not read")
	}
	if rs := Evaluate(as, State{Has: []string{"log"}, LogLines: lines}); !rs[0].OK {
		t.Fatalf("%+v", rs)
	}
}
