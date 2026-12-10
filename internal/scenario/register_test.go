package scenario

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadRegisterMergesBranchFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	base := filepath.Join(dir, "heldout.json")
	write("heldout.json", `{"seeds":[1000],"results":[{"per_seed":{"1000":"killed"}}]}`)
	write("heldout.d/a.json", `{"x_recert":{"seeds":[2000],"per_seed":{"2001":"died"}},"results":[{"per_seed":{"1002":"died"}}]}`)
	write("heldout.d/b.json", `{"seeds":[9],"y":{}}`) // `seeds` of the base wins
	write("heldout.d/bad.json", `{not json`)
	b := ReadRegister(base)
	for seed, want := range map[int64]string{1000: SeedHeldOutSpent, 1002: SeedHeldOutSpent, 2000: SeedHeldOut, 2001: SeedHeldOutSpent, 5: SeedExploratory, 9: SeedExploratory} {
		if got := SeedRegisterOf(b, seed); got != want {
			t.Errorf("seed %d: %s, want %s", seed, got, want)
		}
	}
	if got := ReadRegister(filepath.Join(t.TempDir(), "none.json")); len(got) > 2 {
		t.Errorf("missing base: %s", got)
	}
}
