package snap

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"d2lod-bot/internal/scenario"
)

//go:embed throwaway.json
var throwawayJSON []byte

type allowed struct {
	Characters []string `json:"characters"`
	Instances  []string `json:"instances"`
	// Prefixes are hero-name prefixes of runner-named throwaways (the Proving Ground names its heroes Pg<scenario>...).
	Prefixes []string `json:"prefixes"`
	// LabTarget is the instance word for a lab directory (a Proving Ground slot or a scratch dir), never a live instance.
	LabTarget string `json:"lab_target"`
}

func allow() allowed {
	var a allowed
	_ = json.Unmarshal(throwawayJSON, &a)
	return a
}

func has(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

// CheckRestore refuses anything but a throwaway hero on a hidden instance, naming the rule that failed. existing are the
// hero names already saved in the target folder (they would be overwritten).
func CheckRestore(m Manifest, instance string, existing []string) error {
	a := allow()
	lab := a.LabTarget != "" && instance == a.LabTarget
	if !lab && !has(a.Instances, instance) {
		return fmt.Errorf("restore: instance %q is not a hidden instance (%s) or the lab target %q", instance, strings.Join(a.Instances, ", "), a.LabTarget)
	}
	for _, h := range append([]string{m.Hero}, existing...) {
		if has(a.Characters, h) {
			continue
		}
		// a lab directory takes a runner-named hero (Pg...); a live instance never does
		if lab && hasPrefix(a.Prefixes, h) {
			continue
		}
		return fmt.Errorf("restore: %q is not a throwaway test character (%s): a snapshot is never restored over a real hero", h, strings.Join(a.Characters, ", "))
	}
	return nil
}

func hasPrefix(list []string, s string) bool {
	for _, p := range list {
		if p != "" && strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// Restore stages snapshot key of root into destDir (the instance's d2d save folder) through the corpus loader, which
// verifies every hash first, and appends one provenance line to the test-characters log at logPath ("" skips the log).
// The run that starts from it must declare `pre.from_save: <key>` with PG_HERO_CORPUS=root: the label is inherited
// (a CHEATED source stays CHEATED) and the result records save_run.
func Restore(root, key, instance, destDir, logPath string, now time.Time) (Manifest, error) {
	b, err := os.ReadFile(filepath.Join(root, key, "manifest.json"))
	if err != nil {
		return Manifest{}, fmt.Errorf("restore: no snapshot %q under %s: %w", key, root, err)
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil || m.Version != ManifestVersion {
		return Manifest{}, fmt.Errorf("restore: %s/manifest.json is not a %s manifest", key, ManifestVersion)
	}
	var existing []string
	if ents, err := os.ReadDir(destDir); err == nil {
		for _, e := range ents {
			if n, ok := strings.CutSuffix(e.Name(), ".d2s"); ok {
				existing = append(existing, n)
			}
		}
	}
	if err := CheckRestore(m, instance, existing); err != nil {
		return Manifest{}, err
	}
	if _, err := scenario.StageHeroSet(root, key, destDir); err != nil {
		return Manifest{}, err
	}
	if logPath != "" {
		est := now.In(time.FixedZone("EST", -5*3600)).Format("2006-01-02")
		line := fmt.Sprintf("| %s | %s | %s | splits restore (resumedFrom %s/%s) | `d2splits restore %s %s` on hidden instance %s | 0 gameplay writes (a save copy; label %s inherited from the source run, a CHEATED source stays CHEATED: mechanics only) | the instance save folder, snapshot under the cold dir |\n",
			est, m.Hero, m.Class, m.Run, m.Split, key, instance, instance, m.Label)
		f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return m, fmt.Errorf("restore: saves staged but the test-characters log %s could not be appended: %w", logPath, err)
		}
		defer f.Close()
		if _, err := f.WriteString(line); err != nil {
			return m, err
		}
	}
	return m, nil
}
