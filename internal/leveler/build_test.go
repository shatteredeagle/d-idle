package leveler

import (
	"io/fs"
	"strings"
	"testing"

	"d2lod-bot/internal/plandata"
)

func TestParseBuildNeedsClass(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		raw := `{"build":"no_class_` + class + `","rows":[{"clvl":2,"strength":1}]}`
		_, err := ParseBuild([]byte(raw))
		if err == nil || !strings.Contains(err.Error(), "no_class_"+class) {
			t.Errorf("%s-shaped file without class: err %v, want an error naming the build", class, err)
		}
		withClass := `{"build":"ok","class":"` + class + `","rows":[{"clvl":2,"strength":1}]}`
		if b, err := ParseBuild([]byte(withClass)); err != nil || b.Class != class {
			t.Errorf("%s: %v %+v", class, err, b)
		}
	}
}

func TestEveryBuildFileHasClass(t *testing.T) {
	n := 0
	fs.WalkDir(plandata.FS, ".", func(p string, d fs.DirEntry, _ error) error {
		if d.IsDir() || !strings.HasPrefix(d.Name(), "build-") || !strings.HasSuffix(p, ".json") || d.Name() == "build-catalog.json" {
			return nil
		}
		raw, err := fs.ReadFile(plandata.FS, p)
		if err != nil {
			t.Error(err)
			return nil
		}
		n++
		if _, err := ParseBuild(raw); err != nil {
			t.Errorf("%s: %v", p, err)
		}
		return nil
	})
	if n == 0 {
		t.Skip("no build files in plandata.FS")
	}
}
