// Package cuberecipes is the recipe book of the vault's Horadric Cube (card vaultrecipes; docs/design/vault-tabs-2026-11-28.md
// sections 10 and 12.1). The recipes are the game's own cubemain table as the bot loaded it (data.DB.Cube): nothing of
// the table is copied into the repo. This package groups them, gives each a stable id, remembers per hero which ones the
// hero has worked out in the cube, and answers the book's view: an undiscovered recipe shows its name and output but
// "???" for its ingredients (the data flag hide_name hides the name too), and the earned Can make now filter says which
// recipes the vault and the cube could make from what is held.
package cuberecipes

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Config is data/vault/recipebook.json.
type Config struct {
	// HideName hides the recipe's name and output too (an undiscovered row then shows only the mark). false is the
	// product today: the name and output show, the ingredients do not.
	HideName   bool     `json:"hide_name"`
	LockedMark string   `json:"locked_mark"`
	Unlock     Unlock   `json:"unlock"`
	Groups     []string `json:"groups"`
	Rules      []Rule   `json:"rules"`
}

// Unlock is the earned Can make now filter: the ladder row Unlock.ID opens on the seen event Unlock.Seen, which the bot
// sends when the hero has discovered Unlock.After recipes.
type Unlock struct {
	ID      string `json:"id"`
	Seen    string `json:"seen"`
	After   int    `json:"after"`
	Caption string `json:"caption"`
	How     string `json:"how"`
}

// Rule puts a recipe in a group when any of its conditions holds; the first matching rule wins, no match is Other.
type Rule struct {
	Group   string   `json:"group"`
	OutType string   `json:"out_type,omitempty"` // the output's base is of this item type (or a descendant)
	DescHas []string `json:"desc_has,omitempty"` // lower-case substrings of the description
	OutHas  []string `json:"out_has,omitempty"`  // lower-case substrings of the output column
}

// Other is the group of a recipe no rule claims.
const Other = "Other"

// Parse reads and checks the table.
func Parse(b []byte) (*Config, error) {
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("cuberecipes: recipebook.json: %w", err)
	}
	if c.LockedMark == "" {
		c.LockedMark = "???"
	}
	if c.Unlock.ID == "" || c.Unlock.Seen == "" || c.Unlock.After < 1 {
		return nil, fmt.Errorf("cuberecipes: recipebook.json: unlock needs id, seen and after >= 1")
	}
	known := map[string]bool{}
	for _, g := range c.Groups {
		known[g] = true
	}
	if !known[Other] {
		c.Groups = append(c.Groups, Other)
		known[Other] = true
	}
	for i, r := range c.Rules {
		if !known[r.Group] {
			return nil, fmt.Errorf("cuberecipes: recipebook.json: rule %d names unknown group %q", i, r.Group)
		}
		for j := range r.DescHas {
			c.Rules[i].DescHas[j] = strings.ToLower(r.DescHas[j])
		}
		for j := range r.OutHas {
			c.Rules[i].OutHas[j] = strings.ToLower(r.OutHas[j])
		}
	}
	return &c, nil
}
