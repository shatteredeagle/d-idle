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

func TestDoorApplyAtBlock(t *testing.T) {
	const vf, sf = "../../data/doorbench/variants.json", "../../data/seeds/heldout.d/doorbench.json"
	f, err := scenario.LoadFile("../../tools/provingground/scenarios/doorbench.json")
	if err != nil {
		t.Fatal(err)
	}
	row := f.Scenarios[0]
	row.Pre.FromSave = "doorbench-test-key"
	in, _ := json.Marshal(row)
	var out bytes.Buffer
	if err := cmdDoorApply([]string{"-variants", vf, "-seeds", sf, "noop-a@slot2"}, bytes.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	var got scenario.Scenario
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Variant != "noop-a@slot2" || !strings.HasSuffix(got.ID, "noop-a_at_slot2") {
		t.Errorf("row %q variant %q err %v", got.ID, got.Variant, err)
	}
	err = cmdDoorApply([]string{"-variants", vf, "-seeds", sf, "noop-a@slot9"}, bytes.NewReader(in), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "slot9") {
		t.Errorf("unregistered block: %v", err)
	}
}
