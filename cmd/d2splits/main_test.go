package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
