package scenario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A from_save scenario read from a file gets the default difficulty "normal" (applyDefaults), which is no setup write:
// before card paladinlate every such file failed validation with "setup writes (difficulty)". Another difficulty is
// still a write. Two classes.
func TestFromSaveFileWithDefaultDifficultyLoads(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		for _, c := range []struct{ diff, wantErr string }{{"", ""}, {`"difficulty": "normal", `, ""}, {`"difficulty": "nightmare", `, "difficulty"}} {
			body := `{"version": "` + Version + `", "scenarios": [{"id": "fromsave.file", "title": "t", "kind": "e2e", "tier": "nightly",
 "covers": ["combat.fight"], "matrix": {"classes": ["` + class + `"], "seeds": [11]},
 "pre": {` + c.diff + `"hero_profile": "banked", "from_save": "pal-x"}, "budget": {"virtual_min": 10},
 "provenance": "a played save", "assert": [{"kind": "no_writes"}]}]}`
			p := filepath.Join(t.TempDir(), "s.json")
			if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := LoadFile(p)
			if c.wantErr == "" && err != nil {
				t.Errorf("%s %q: %v", class, c.diff, err)
			}
			if c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
				t.Errorf("%s %q: err %v, want one naming %s", class, c.diff, err, c.wantErr)
			}
		}
	}
}
