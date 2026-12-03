package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmdActs(t *testing.T) {
	d := t.TempDir()
	res := `{"version":"didle.scenario-result/1","results":[{"version":"didle.scenario-result/1","id":"row.x","class":"Sorceress","seed":5,"status":"RED","budget_min":2,"virtual_min":2}]}`
	log := `{"time":"2026-12-02T08:00:00Z","msg":"minute","area":2,"clvl":1,"kills":1,"gold":5}` + "\n" +
		`{"time":"2026-12-02T08:00:01Z","msg":"combat kill","monster":"Andariel"}` + "\n" +
		`{"time":"2026-12-02T08:00:02Z","msg":"minute","area":40,"clvl":2,"kills":3,"gold":9}` + "\n"
	rp := filepath.Join(d, "results.json")
	os.WriteFile(rp, []byte(res), 0o644)
	os.WriteFile(filepath.Join(d, "row.x_Sorceress_5.bot.log"), []byte(log), 0o644)
	var out bytes.Buffer
	if err := cmdActs([]string{rp}, &out); err != nil {
		t.Fatal(err)
	}
	if s := out.String(); !strings.Contains(s, "yes@1") || !strings.Contains(s, "Duriel") || !strings.Contains(s, "2 act segment(s)") {
		t.Fatalf("output:\n%s", s)
	}
	out.Reset()
	if err := cmdActs([]string{"-json", rp}, &out); err != nil || !strings.Contains(out.String(), `"boss_killed":true`) {
		t.Fatalf("%v %s", err, out.String())
	}
}
