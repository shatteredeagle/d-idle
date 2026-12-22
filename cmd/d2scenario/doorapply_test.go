package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
)

// door-apply is what the batch driver runs: its output must be exactly DoorVariants.Apply on the row it was given.
func TestDoorApplyMatchesApply(t *testing.T) {
	const vf = "../../data/doorbench/variants.json"
	f, err := scenario.LoadFile("../../tools/provingground/scenarios/doorbench.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := scenario.LoadDoorVariants(vf)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range f.Scenarios {
		row.Pre.FromSave = "doorbench-test-key"
		in, _ := json.Marshal(row)
		for _, name := range v.Names() {
			var out bytes.Buffer
			err := cmdDoorApply([]string{"-variants", vf, name}, bytes.NewReader(in), &out)
			want, werr := v.Apply(row, name)
			if (err == nil) != (werr == nil) {
				t.Fatalf("%s %s: cmd err %v, Apply err %v", row.ID, name, err, werr)
			}
			if err != nil {
				if !strings.Contains(err.Error(), "blocked") && !strings.Contains(err.Error(), "only for") {
					t.Errorf("%s %s: %v", row.ID, name, err)
				}
				continue
			}
			var got scenario.Scenario
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			a, _ := json.Marshal(got)
			b, _ := json.Marshal(want)
			if !bytes.Equal(a, b) {
				t.Errorf("%s %s: door-apply differs from Apply", row.ID, name)
			}
		}
	}
	if err := cmdDoorApply([]string{"-variants", vf}, strings.NewReader("{}"), &bytes.Buffer{}); err == nil {
		t.Error("no variant named must fail")
	}
}
