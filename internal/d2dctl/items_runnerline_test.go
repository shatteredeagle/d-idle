package d2dctl

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The scenario-runner d2d line prints one more tooltip line on the starting Short Staff / Wand (upstream 571b627a2, blunt-weapon
// hover). The fixtures are raw "items" replies of fresh heroes of each line (V: recorded from a headless d2d, one reply per
// class; how: testdata/items_runnerline/README.txt). Only display code reads Tooltip (V: grep of every Item.Tooltip and
// ItemExtra.Tooltip reader: d2dsrc/tooltips.go copies it to ItemExtra, cmd/d2bot/itemtipwire.go to status.Item.Tip for the UI);
// decisions read the header attributes, which must not change.
const undeadLine = "+50% Damage to Undead"

func loadRunnerItems(t *testing.T, kind, class string) []Item {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "items_runnerline", kind+"-"+class+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if n := len(lines) - 1; n < 0 || lines[n] != "ok" {
		t.Fatalf("%s-%s: no status line ok", kind, class)
	}
	items, bad := ParseItems(lines[:len(lines)-1])
	if len(bad) != 0 {
		t.Fatalf("%s-%s: unparsed lines %q", kind, class, bad)
	}
	return items
}

func TestItemsRunnerLineReply(t *testing.T) {
	for _, class := range []string{"sorc", "pal", "necro"} {
		t.Run(class, func(t *testing.T) {
			old, nw := loadRunnerItems(t, "shipped", class), loadRunnerItems(t, "candidate", class)
			if len(old) == 0 || len(old) != len(nw) {
				t.Fatalf("item count shipped %d candidate %d", len(old), len(nw))
			}
			extra := 0
			for i := range old {
				a, b := old[i], nw[i]
				if a.Code != b.Code || !reflect.DeepEqual(a.Attrs, b.Attrs) {
					t.Errorf("item %d header differs: %q vs %q", i, a.Raw, b.Raw)
				}
				for _, k := range []string{"loc", "slot", "q", "panel", "id", "size", "at"} {
					if a.Attrs[k] == "" || a.Attrs[k] != b.Attrs[k] {
						t.Errorf("item %d attr %s: %q vs %q", i, k, a.Attrs[k], b.Attrs[k])
					}
				}
				if reflect.DeepEqual(a.Tooltip, b.Tooltip) {
					continue
				}
				extra++
				if a.Code != "sst" && a.Code != "wnd" {
					t.Errorf("tooltip of %s differs, only the staff or wand may", a.Code)
				}
				var rest []string
				for _, l := range b.Tooltip {
					if l != undeadLine {
						rest = append(rest, l)
					}
				}
				if len(b.Tooltip) != len(a.Tooltip)+1 || !reflect.DeepEqual(rest, a.Tooltip) {
					t.Errorf("item %d: tooltip differs beyond one %q line: %q vs %q", i, undeadLine, a.Tooltip, b.Tooltip)
				}
			}
			want := 1
			if class == "pal" {
				want = 0
			}
			if extra != want {
				t.Errorf("%d items changed their tooltip, want %d", extra, want)
			}
		})
	}
}

func TestItemsRunnerLinePaladinByteIdentical(t *testing.T) {
	a, _ := os.ReadFile(filepath.Join("testdata", "items_runnerline", "shipped-pal.txt"))
	b, _ := os.ReadFile(filepath.Join("testdata", "items_runnerline", "candidate-pal.txt"))
	if len(a) == 0 || string(a) != string(b) {
		t.Error("paladin replies differ")
	}
}
