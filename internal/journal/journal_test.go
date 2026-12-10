package journal

import (
	"bytes"
	"flag"
	"os"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func reduceFile(t *testing.T, path string) *Model {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return reduceText(string(b))
}

func reduceText(s string) *Model {
	m := NewModel()
	for _, ln := range strings.Split(s, "\n") {
		if l, ok := Parse([]byte(ln)); ok {
			m.Feed(l)
		}
	}
	return m
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	p := "testdata/" + name + ".golden"
	if *update {
		if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != got {
		t.Fatalf("%s differs (go test ./internal/journal -update to rewrite):\n%s", name, got)
	}
}

func TestReportGolden(t *testing.T) {
	for _, n := range []string{"journal", "degraded"} {
		m := reduceFile(t, "testdata/"+n+".jsonl")
		var b bytes.Buffer
		m.Render(&b, Options{})
		golden(t, n+".report", b.String())
	}
}

func TestWhyNotGolden(t *testing.T) {
	m := reduceFile(t, "testdata/degraded.jsonl")
	var b bytes.Buffer
	RenderAnswer(&b, m.WhyNot("Andariel", []string{"sisters_to_the_slaughter"}))
	golden(t, "degraded.whynot", b.String())
}

func TestDegradedSaysSo(t *testing.T) {
	var b bytes.Buffer
	reduceFile(t, "testdata/degraded.jsonl").Render(&b, Options{})
	if !strings.Contains(b.String(), "DEGRADED") {
		t.Fatal("a log without journal lines must say it is degraded")
	}
	b.Reset()
	reduceFile(t, "testdata/journal.jsonl").Render(&b, Options{})
	if strings.Contains(b.String(), "DEGRADED") {
		t.Fatal("a journal log is not degraded")
	}
}

// A live tail feeds a log in pieces; the result must equal the one-shot reduction.
func TestIncrementalEqualsWhole(t *testing.T) {
	b, _ := os.ReadFile("testdata/journal.jsonl")
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	whole := reduceText(string(b))
	part := NewModel()
	for _, ln := range lines {
		if l, ok := Parse([]byte(ln)); ok {
			part.Feed(l)
		}
		var sink bytes.Buffer
		part.Render(&sink, Options{}) // rendering mid-stream must not disturb the model
	}
	var a, c bytes.Buffer
	whole.Render(&a, Options{})
	part.Render(&c, Options{})
	if a.String() != c.String() {
		t.Fatalf("incremental differs:\n%s\n---\n%s", a.String(), c.String())
	}
}

// Two bosses on two different quests: the answers follow the data in the log, nothing names a class or boss.
func TestWhyNotTwoBosses(t *testing.T) {
	log := func(boss, quest string) string {
		return strings.Join([]string{
			`{"msg":"tick","vtMs":1000,"area":"A","chain":"level"}`,
			`{"msg":"act gate unmet: the board holds the boss back","vtMs":2000,"quest":"` + quest + `","short":"gate_level: are 2 under the level 24"}`,
			`{"msg":"tick","vtMs":3000,"area":"A","chain":"level"}`,
		}, "\n")
	}
	for _, c := range []struct{ boss, quest string }{{"Andariel", "sisters_to_the_slaughter"}, {"Duriel", "the_tal_rashas_tomb"}} {
		a := reduceText(log(c.boss, c.quest)).WhyNot(c.boss, []string{c.quest})
		if !strings.Contains(a.Verdict, "act gate holds it back") || !strings.Contains(a.Verdict, "gate_level") {
			t.Errorf("%s: verdict %q", c.boss, a.Verdict)
		}
	}
	// no gate line at all: the answer is "never evaluated", and says the log may predate the lines
	a := reduceText(`{"msg":"tick","vtMs":1000,"area":"A","chain":"level"}`).WhyNot("Duriel", nil)
	if !strings.Contains(a.Verdict, "never evaluated") || !a.Degraded {
		t.Errorf("no gate lines: %+v", a)
	}
}

func TestWhyNotKilledByBossRun(t *testing.T) {
	m := reduceText(`{"msg":"boss run","vtMs":1000,"boss":"Andariel","killed":true,"elapsed":"2m"}` + "\n" +
		`{"msg":"combat kill","vtMs":1100,"monster":"Andariel","boss":true}`)
	if a := m.WhyNot("Andariel", nil); !strings.Contains(a.Verdict, "boss run killed it") {
		t.Fatalf("%+v", a)
	}
	if an := m.Anomalies(); len(an) != 0 {
		t.Fatalf("a boss killed by its run is no anomaly: %v", an)
	}
}

func TestParseRejectsNoise(t *testing.T) {
	for _, s := range []string{"", "plain text", `{"no":"msg"}`, `{broken`} {
		if _, ok := Parse([]byte(s)); ok {
			t.Errorf("%q parsed", s)
		}
	}
	l, ok := Parse([]byte(`{"time":"2026-12-03T03:50:00.000Z","msg":"journal","ev":"decision","vtMs":5,"p.x":"1"}`))
	if !ok || l.VT != 5 || l.Get("p.x") != "1" || l.Msg != Msg {
		t.Fatalf("%+v", l)
	}
}

func TestParamKVSorted(t *testing.T) {
	kv := ParamKV(map[string]string{"b": "2", "a": "1"})
	if len(kv) != 4 || kv[0] != "p.a" || kv[2] != "p.b" {
		t.Fatalf("%v", kv)
	}
}

// Two heroes: the Paladin log carries the class fields and `journal ev=attempt` lines, the Sorceress log is old (boss run lines
// without class fields, a kill line labelled path=leveler), so its classes are derived.
func TestAttemptsGolden(t *testing.T) {
	for _, n := range []string{"attempts-paladin", "attempts-sorceress"} {
		m := reduceFile(t, "testdata/"+n+".jsonl")
		var b bytes.Buffer
		m.RenderAttempts(&b)
		golden(t, n+".attempts", b.String())
	}
}

func TestLevelerKillIsLabelled(t *testing.T) {
	m := reduceFile(t, "testdata/attempts-sorceress.jsonl")
	if got := m.LevelerKills()["andariel"]; got != 1 {
		t.Fatalf("leveler kills = %d", got)
	}
	var b bytes.Buffer
	for _, a := range m.Anomalies() {
		b.WriteString(a + "\n")
	}
	if !strings.Contains(b.String(), "LEVELER-KILL") || strings.Contains(b.String(), "outside its chunk") {
		t.Errorf("anomalies: %s", b.String())
	}
	if a := m.WhyNot("Andariel", nil); !strings.Contains(a.Verdict, "path=leveler") {
		t.Errorf("verdict: %s", a.Verdict)
	}
	p := reduceFile(t, "testdata/attempts-paladin.jsonl")
	if len(p.LevelerKills()) != 0 || strings.Contains(strings.Join(p.Anomalies(), ""), "LEVELER") {
		t.Error("a path=board kill is not a leveler kill")
	}
	if a := p.WhyNot("Andariel", nil); !strings.Contains(a.Verdict, "boss run killed it") {
		t.Errorf("verdict: %s", a.Verdict)
	}
}
