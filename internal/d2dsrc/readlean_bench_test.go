package d2dsrc

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl/fake"
)

// fightReplies is a fight-sized read (card readlean): 122 monsters (champions, uniques, enchants, dead), 30 ground
// items and an 80-item dump, on top of the late-game head. The rows repeat a few shapes, so bytes per unit are a lower
// bound for real uniques with long names.
func fightReplies(t testing.TB) map[string]string {
	r := lateReplies(t)
	var mons, ground []string
	for i := 0; i < 122; i++ {
		name := []string{"fallen1", "fallens1", "zombie1", "skeleton2"}[i%4]
		boss, mods, mode := "-", "-", []string{"NU", "A1", "WL", "DE"}[i%4]
		switch {
		case i%17 == 0:
			boss, mods = "champion", "7,26"
		case i%29 == 0:
			boss, mods = "unique", "7,26,9,5"
		case i%11 == 0:
			boss = "minion"
		}
		mons = append(mons, fmt.Sprintf("%s\t%d.10\t%d.70\t%d\t%d\t%d/%d\t%s\t%s\t%s\tlvl%d\tFallen %d\t#%d\tA1:3",
			name, 12+i%40, 20+i%30, 700+i, 400+i, 1+i%9, 9, mode, boss, mods, 1+i%30, i, 100+i))
	}
	for i := 0; i < 30; i++ {
		ground = append(ground, fmt.Sprintf("gld\t%d Gold\t%d\t331\t#%d\t%d.9\t11.5", 100+i, 371+i, 1+i, 40+i%9))
	}
	var sb strings.Builder
	sb.WriteString(`{"v":1,"items":[`)
	locs := []string{"inventory", "inventory", "inventory", "stash", "belt", "cube"}
	codes := []string{"wnd", "hp1", "tsc", "cap", "jav", "gld", "zzz"}
	for i := 0; i < 80; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"id":%d,"code":%q,"loc":%q,"slot":%d,"x":%d,"y":%d,"w":1,"h":2,"quality":%d,"ilvl":%d,"sockets":%d,"qty":1,"dur":[20,20],"unique":%d,"set":%d,"flags":{"identified":%t,"ethereal":%t,"socketed":false,"runeword":false},"name":"Item number %d"}`,
			9+i, codes[i%len(codes)], locs[i%len(locs)], i%4, i%10, i%4, 1+i%7, 1+i%60, i%3-1, i%5, i%4, i%2 == 0, i%7 == 0, i)
	}
	sb.WriteString("]}")
	r["dump items"] = sb.String() + "\nok\n"
	r["monsters"] = strings.Join(mons, "\n") + "\nok\n"
	r["ground"] = strings.Join(ground, "\n") + "\nok\n"
	_ = fake.Sample
	return r
}

type readScenario struct {
	name    string
	replies func(testing.TB) map[string]string
	tables  bool
}

var readScenarios = []readScenario{
	{"sample", func(testing.TB) map[string]string { return sampleReplies() }, true},
	{"sample-notables", func(testing.TB) map[string]string { return sampleReplies() }, false},
	{"late", func(t testing.TB) map[string]string { return lateReplies(t) }, true},
	{"late-notables", func(t testing.TB) map[string]string { return lateReplies(t) }, false},
	{"fight", fightReplies, true},
	{"fight-notables", fightReplies, false},
}

// resultDigest hashes the whole Result. Report.Present is reduced to its first occurrences: a field filled by many
// rows used to be listed once per row, and Report.Has is the only reader.
func resultDigest(t testing.TB, res *Result) string {
	t.Helper()
	rep := res.Report
	seen := map[string]bool{}
	var pres []string
	for _, f := range rep.Present {
		if !seen[f] {
			seen[f] = true
			pres = append(pres, f)
		}
	}
	rep.Present = pres
	b, err := json.Marshal(struct {
		Snap   any
		Report Report
		Extras Extras
	}{res.Snap, rep, res.Extras})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func readOnce(t testing.TB, sc readScenario) *Result {
	t.Helper()
	_, c := startScript(t, sc.replies(t))
	o := Options{Logf: quiet}
	if sc.tables {
		o.Tables = fakeTables{}
	}
	res, err := New(c, o).Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// readGolden are the digests of the Result of the reader before card readlean (captured on its parent commit).
var readGolden = map[string]string{
	"sample":          "9cfbdbeff6c78656de78baa8f54d35c2a7fa9cf96b3626bb984dfb6ea4f8bdf3",
	"sample-notables": "cfa3a2a2bc42d672eb68919929012fd92f0703f5f8eed6c1c786dd35f744c9b8",
	"late":            "d846123f000775e0a2036b92b19e26e03bb9e539c45d3716571cbaba4fb695db",
	"late-notables":   "fcb993bf00d6a63bfb92c1c7e9ca8d2303dee14b73cd56efb98f862e65903bfd",
	"fight":           "1fac9410ee0c940e2abbcf578121d97c778f9d1e735adc74f6cdf8a9a1de65c9",
	"fight-notables":  "60d75839a01b913ba2d8faeae7c7fa5f4c324c3001b6b2ef8acd0651d20fbdd1",
}

func TestReadLeanEqualsOld(t *testing.T) {
	for _, sc := range readScenarios {
		t.Run(sc.name, func(t *testing.T) {
			got := resultDigest(t, readOnce(t, sc))
			if os.Getenv("READLEAN_PRINT") != "" {
				fmt.Printf("\t%q: %q,\n", sc.name, got)
				return
			}
			if got != readGolden[sc.name] {
				t.Fatalf("Result changed: digest %s, want %s", got, readGolden[sc.name])
			}
		})
	}
}

// TestReadLeanPresentOnce: every field of Report.Present is listed once.
func TestReadLeanPresentOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range readOnce(t, readScenarios[4]).Report.Present {
		if seen[f] {
			t.Errorf("Present lists %q twice", f)
		}
		seen[f] = true
	}
}

// BenchmarkReadFight is one fight-sized Source.Read (card readlean; alloc and byte targets are in the card result).
func BenchmarkReadFight(b *testing.B) {
	_, c := startScript(b, fightReplies(b))
	src := New(c, Options{Tables: fakeTables{}, Logf: quiet})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := src.Read(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
}
