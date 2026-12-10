package plandata

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Card gateown: data/gates/owners.json names one owner per gate number. The test keeps the registry honest: every
// named file exists, contains its key, and ids are unique and consecutive.
func TestGateOwnersRegistry(t *testing.T) {
	b, err := os.ReadFile("../../data/gates/owners.json")
	if err != nil {
		t.Fatal(err)
	}
	var reg struct {
		Gates []struct {
			ID      int
			Owner   struct{ File, Key string }
			Status  string
			Display []struct{ File, Key string }
		}
	}
	if err := json.Unmarshal(b, &reg); err != nil {
		t.Fatal(err)
	}
	if len(reg.Gates) == 0 {
		t.Fatal("no gates")
	}
	has := func(file, key string) bool {
		src, err := os.ReadFile("../../" + file)
		return err == nil && strings.Contains(string(src), key)
	}
	for i, g := range reg.Gates {
		if g.ID != i+1 {
			t.Errorf("gate %d: id %d out of order", i+1, g.ID)
		}
		switch g.Status {
		case "open", "pinned", "display", "units", "closed":
		default:
			t.Errorf("gate %d: unknown status %q", g.ID, g.Status)
		}
		if !has(g.Owner.File, g.Owner.Key) {
			t.Errorf("gate %d: owner %s has no %q", g.ID, g.Owner.File, g.Owner.Key)
		}
		for _, d := range g.Display {
			if !has(d.File, d.Key) {
				t.Errorf("gate %d: display %s has no %q", g.ID, d.File, d.Key)
			}
		}
	}
}
