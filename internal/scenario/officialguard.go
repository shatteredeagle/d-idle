package scenario

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// RepoState is what the runner learns from git about the tree an official row is run from.
type RepoState struct {
	Root   string   // repo top level
	Head   string   // HEAD commit
	Dirty  []string // `git status --porcelain` lines (tracked changes and untracked files)
	OnMain bool     // HEAD is an ancestor of origin/main
	Note   string   // why OnMain could not be established, when it could not
}

// OfficialGuard lists why an official row may not be judged as OFFICIAL from dir: a scenario directory outside the repo, a
// dirty tree, a commit that is not on origin/main (finding 3). An empty answer means every guard holds.
func OfficialGuard(dir string, st RepoState) []string {
	var out []string
	if st.Root == "" {
		return []string{"not inside a git repository: an official row runs from a committed tree"}
	}
	if !within(st.Root, dir) {
		out = append(out, fmt.Sprintf("scenario dir %s is outside the repo %s (scratch directories cannot certify)", dir, st.Root))
	}
	if len(st.Dirty) > 0 {
		n := len(st.Dirty)
		out = append(out, fmt.Sprintf("the working tree is dirty (%d path(s), first: %s)", n, strings.TrimSpace(st.Dirty[0])))
	}
	if !st.OnMain {
		why := "HEAD " + short12(st.Head) + " is not on origin/main"
		if st.Note != "" {
			why += " (" + st.Note + ")"
		}
		out = append(out, why)
	}
	return out
}

func short12(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func within(root, dir string) bool {
	r, e1 := filepath.EvalSymlinks(root)
	d, e2 := filepath.EvalSymlinks(dir)
	if e1 != nil || e2 != nil {
		return false
	}
	rel, err := filepath.Rel(r, d)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Seed register states.
const (
	SeedHeldOut      = "held-out"
	SeedHeldOutSpent = "held-out-spent"
	SeedExploratory  = "exploratory"
	// HeldOutFrom is the first seed of the held-out range of the register (review 2026-12-04 finding 10): 1000 upward.
	HeldOutFrom = 1000
)

// SeedRegisterOf classifies a seed from the bytes of data/seeds/heldout.json: held-out when it is in the file's `seeds` list,
// in a `*_recert` block's `seeds`, or at or above HeldOutFrom; spent when a recorded result names it in per_seed;
// everything else exploratory. A nil file leaves only the range rule.
func SeedRegisterOf(heldout []byte, seed int64) string {
	spent, held := map[int64]bool{}, seed >= HeldOutFrom
	var f map[string]json.RawMessage
	if len(heldout) > 0 && json.Unmarshal(heldout, &f) == nil {
		for k, raw := range f {
			if k == "seeds" || strings.HasSuffix(k, "_recert") {
				var l []int64
				var o struct {
					Seeds   []int64           `json:"seeds"`
					PerSeed map[string]string `json:"per_seed"`
				}
				if k == "seeds" && json.Unmarshal(raw, &l) == nil {
					o.Seeds = l
				} else {
					_ = json.Unmarshal(raw, &o)
				}
				for _, s := range o.Seeds {
					held = held || s == seed
				}
				for k := range o.PerSeed {
					var n int64
					if _, err := fmt.Sscan(k, &n); err == nil {
						spent[n] = true
					}
				}
			}
		}
		var res struct {
			Results []struct {
				PerSeed map[string]string `json:"per_seed"`
			} `json:"results"`
		}
		if json.Unmarshal(heldout, &res) == nil {
			for _, r := range res.Results {
				for k := range r.PerSeed {
					var n int64
					if _, err := fmt.Sscan(k, &n); err == nil {
						spent[n] = true
					}
				}
			}
		}
	}
	switch {
	case held && spent[seed]:
		return SeedHeldOutSpent
	case held:
		return SeedHeldOut
	}
	return SeedExploratory
}

// OfficialLabel is the label of an official result: OFFICIAL needs every guard and a fresh held-out seed; with every guard
// and an exploratory seed it is the mandatory DRYRUN of the exact row; a guard failure under the override is EXPLORATORY.
func OfficialLabel(problems []string, override bool, register string) (label, why string, err error) {
	if len(problems) > 0 {
		if !override {
			return "", "", fmt.Errorf("official row refused: %s (use -exploratory-override for an EXPLORATORY run, never a certification)", strings.Join(problems, "; "))
		}
		return LabelExploratory, strings.Join(problems, "; "), nil
	}
	switch register {
	case SeedHeldOut:
		return LabelOfficial, "", nil
	case SeedHeldOutSpent:
		if !override {
			return "", "", fmt.Errorf("official row refused: the held-out seed is already spent (one attempt per code version)")
		}
		return LabelExploratory, "the held-out seed is already spent", nil
	}
	return LabelDryRun, "an exploratory seed: the dry run of the exact official row", nil
}

// ReadHeldOut reads the seed register under root: data/seeds/heldout.json merged with data/seeds/heldout.d/*.json (ReadRegister).
func ReadHeldOut(root string) []byte {
	return ReadRegister(filepath.Join(root, "data", "seeds", "heldout.json"))
}
