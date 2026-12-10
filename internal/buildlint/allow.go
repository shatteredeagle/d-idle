package buildlint

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
)

//go:embed allowlist.json
var allowRaw []byte

// Allow is one violation that exists today and is accepted until its card fixes it.
type Allow struct {
	Build  string `json:"build"`
	Rule   string `json:"rule"`
	Key    string `json:"key"`
	Reason string `json:"reason"`
	Card   string `json:"card"`
}

func (a Allow) id() string     { return a.Build + "|" + a.Rule + "|" + a.Key }
func (v Violation) id() string { return v.Build + "|" + v.Rule + "|" + v.Key }

// LoadAllow parses allowlist.json; every entry needs a reason and a card.
func LoadAllow() ([]Allow, error) { return ParseAllow(allowRaw) }

// ParseAllow parses an allowlist.
func ParseAllow(raw []byte) ([]Allow, error) {
	var d struct {
		Entries []Allow `json:"entries"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("buildlint: allowlist: %w", err)
	}
	seen := map[string]bool{}
	for _, a := range d.Entries {
		if a.Reason == "" || a.Card == "" || a.Build == "" || a.Rule == "" || a.Key == "" {
			return nil, fmt.Errorf("buildlint: allowlist entry %s needs build, rule, key, reason and card", a.id())
		}
		if seen[a.id()] {
			return nil, fmt.Errorf("buildlint: allowlist entry %s is duplicated", a.id())
		}
		seen[a.id()] = true
	}
	return d.Entries, nil
}

// Filter splits violations into the new ones (not allowed) and the allowlist entries that no longer occur (stale: remove them).
func Filter(vs []Violation, allow []Allow) (fresh []Violation, stale []Allow) {
	ok, hit := map[string]bool{}, map[string]bool{}
	for _, a := range allow {
		ok[a.id()] = true
	}
	for _, v := range vs {
		if ok[v.id()] {
			hit[v.id()] = true
			continue
		}
		fresh = append(fresh, v)
	}
	for _, a := range allow {
		if !hit[a.id()] {
			stale = append(stale, a)
		}
	}
	sort.Slice(stale, func(i, j int) bool { return stale[i].id() < stale[j].id() })
	return
}
