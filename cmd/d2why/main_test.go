package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const excerpt = "../../internal/journal/testdata/degraded.jsonl"

func TestRunReport(t *testing.T) {
	var out, errw bytes.Buffer
	if code := run([]string{excerpt}, &out, &errw); code != 0 {
		t.Fatalf("exit %d: %s", code, errw.String())
	}
	if !strings.Contains(out.String(), "DEGRADED") || !strings.Contains(out.String(), "HELD-BACK TIMELINE") {
		t.Fatalf("report:\n%s", out.String())
	}
}

// The board data connects the boss name to the quest id the gate lines carry.
func TestRunWhyUsesBoardAliases(t *testing.T) {
	var out, errw bytes.Buffer
	if code := run([]string{"-why", "Andariel", excerpt}, &out, &errw); code != 0 {
		t.Fatalf("exit %d: %s", code, errw.String())
	}
	if !strings.Contains(out.String(), "WHY NOT Andariel") || !strings.Contains(out.String(), "park") {
		t.Fatalf("answer:\n%s", out.String())
	}
	if got := aliases("andariel"); len(got) == 0 {
		t.Fatal("no alias for a boss of the board")
	}
}

func TestRunJSONAndUsage(t *testing.T) {
	var out, errw bytes.Buffer
	if code := run([]string{"-json", excerpt}, &out, &errw); code != 0 {
		t.Fatalf("exit %d", code)
	}
	var v map[string]any
	if err := json.Unmarshal(out.Bytes(), &v); err != nil || v["Model"] == nil {
		t.Fatalf("json: %v", err)
	}
	if code := run(nil, &out, &errw); code != 2 {
		t.Fatalf("no file: exit %d", code)
	}
	if code := run([]string{"/nonexistent/x.log"}, &out, &errw); code != 1 {
		t.Fatalf("missing file: exit %d", code)
	}
}

// -attempts prints the same text as the journal golden, for a Paladin log and a Sorceress log.
func TestRunAttempts(t *testing.T) {
	for _, n := range []string{"attempts-paladin", "attempts-sorceress"} {
		var out, errw bytes.Buffer
		if code := run([]string{"-attempts", "../../internal/journal/testdata/" + n + ".jsonl"}, &out, &errw); code != 0 {
			t.Fatalf("exit %d: %s", code, errw.String())
		}
		want, err := os.ReadFile("../../internal/journal/testdata/" + n + ".attempts.golden")
		if err != nil {
			t.Fatal(err)
		}
		if out.String() != string(want) {
			t.Errorf("%s:\n%s", n, out.String())
		}
	}
}

func TestDetectMode(t *testing.T) {
	var out, errw bytes.Buffer
	if code := run([]string{"-detect", "../../internal/tracedetect/testdata/neo.log"}, &out, &errw); code != 0 {
		t.Fatalf("exit %d: %s", code, errw.String())
	}
	if !strings.Contains(out.String(), "nested_or_late") || !strings.Contains(out.String(), "nested fights") {
		t.Errorf("no nested verdict:\n%s", out.String())
	}
	out.Reset()
	if code := run([]string{"-detect", "-json", "../../internal/tracedetect/testdata/clean.log"}, &out, &errw); code != 0 || !strings.Contains(out.String(), `"verdicts"`) {
		t.Errorf("json mode: exit %d\n%s", code, out.String())
	}
}
