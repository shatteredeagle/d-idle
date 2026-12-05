package scenario

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// ReadRegister returns the seed register at base (data/seeds/heldout.json) merged with the per-branch files next to it in
// heldout.d/*.json, so two branches that register seeds touch different files (a shared heldout.json made the merge queue
// refuse the second one as a non-additive conflict). Each file is an object of top-level register keys. The base wins when a key
// appears twice (data/seeds/check.py rejects that), and `results` lists are concatenated. A missing base is an empty register;
// a malformed extra file is skipped here and reported by data/seeds/check.py.
func ReadRegister(base string) []byte {
	merged := map[string]json.RawMessage{}
	b, _ := os.ReadFile(base)
	if json.Unmarshal(b, &merged) != nil {
		merged = map[string]json.RawMessage{}
	}
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(base), "heldout.d", "*.json"))
	if len(files) == 0 {
		return b
	}
	sort.Strings(files)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		var part map[string]json.RawMessage
		if err != nil || json.Unmarshal(raw, &part) != nil {
			continue
		}
		for k, v := range part {
			cur, have := merged[k]
			if !have {
				merged[k] = v
				continue
			}
			var a, c []json.RawMessage
			if k == "results" && json.Unmarshal(cur, &a) == nil && json.Unmarshal(v, &c) == nil {
				merged[k], _ = json.Marshal(append(a, c...))
			}
		}
	}
	out, _ := json.Marshal(merged)
	return out
}
