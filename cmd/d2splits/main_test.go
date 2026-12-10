package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/splits/snap"
)

func writeRun(t *testing.T, dir, id string, seed int, tags string, smithMin int) string {
	log := `{"msg":"minute"}` + "\n" + fmt.Sprintf(`{"msg":"split","id":"den","diff":0,"min":10,"dmin":10,"clvl":4}`+"\n"+`{"msg":"split","id":"smith","diff":0,"min":%d,"dmin":%d,"clvl":9}`+"\n", smithMin, smithMin-10)
	os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s_Paladin_%d.bot.log", id, seed)), []byte(log), 0o644)
	p := filepath.Join(dir, "results.json")
	os.WriteFile(p, []byte(fmt.Sprintf(`{"version":"didle.scenario-result/1","results":[{"id":%q,"class":"Paladin","seed":%d,"status":"GREEN","tags":[%s]}]}`, id, seed, tags)), 0o644)
	return p
}

func TestCompareCLI(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	pa := writeRun(t, a, "x", 1, `"EARNED"`, 100)
	pb := writeRun(t, b, "x", 1, `"CHEATED"`, 70)
	var out bytes.Buffer
	if err := run([]string{"compare", "-baseline", "base", "base=" + pa, "new=" + pb}, &out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "label CHEATED (mechanics only)") || !strings.Contains(s, "-30") || !strings.Contains(s, "[baseline]") {
		t.Fatalf("%s", s)
	}
	if err := run([]string{"compare", "-baseline", "nope", "base=" + pa}, &out); err == nil {
		t.Fatal("unknown baseline accepted")
	}
}

func TestSnapshotLagFromLog(t *testing.T) {
	log := filepath.Join(t.TempDir(), "x.bot.log")
	os.WriteFile(log, []byte(`{"msg":"split","id":"den","diff":0,"saved":true,"min":10,"clvl":4}`+"\n"+
		`{"msg":"split","id":"smith","diff":0,"saved":false,"min":30,"clvl":9}`+"\n"), 0o644)
	m := snap.Meta{Split: "den", LagMin: 12}
	if err := fromSplitLog(&m, log, 0); err != nil || m.LagMin != 0 || m.Clvl != 4 || m.GameMin != 10 {
		t.Fatalf("saved split: %+v %v", m, err)
	}
	m = snap.Meta{Split: "smith", LagMin: 12}
	if err := fromSplitLog(&m, log, 0); err != nil || m.LagMin != 12 || m.Clvl != 0 {
		t.Fatalf("unsaved split must keep its lag: %+v %v", m, err)
	}
	if err := fromSplitLog(&snap.Meta{Split: "cain"}, log, 0); err == nil {
		t.Fatal("missing split accepted")
	}
}

func TestCompareBareBotLog(t *testing.T) {
	a := t.TempDir()
	writeRun(t, a, "x", 7, `"EARNED"`, 100)
	var out bytes.Buffer
	if err := run([]string{"compare", "-label", "SETUP-EQUIPPED", "held=" + filepath.Join(a, "x_Paladin_7.bot.log")}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "SETUP-EQUIPPED") || !strings.Contains(out.String(), "100") {
		t.Fatalf("%s", out.String())
	}
}
