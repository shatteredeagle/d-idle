package vaultplace

import (
	"strings"
	"testing"
)

func TestShippedTable(t *testing.T) {
	c, err := LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	tabs := c.StartTabs()
	if len(tabs) != 4 || tabs[0].Kind != KindMain || tabs[1].Cols != c.Grid.Cols || tabs[1].Rows != c.Grid.Rows {
		t.Fatalf("start tabs %+v", tabs)
	}
	if p, ok := c.PlainTabPrice(1); !ok || p <= 0 {
		t.Errorf("first plain tab price %d %v", p, ok)
	}
	if _, ok := c.PlainTabPrice(len(c.Prices.PlainTabs) + 1); ok {
		t.Error("price past the last tab")
	}
	tabs[0].Name = "changed"
	if c.StartTabs()[0].Name == "changed" {
		t.Error("StartTabs shares memory with the table")
	}
}

func TestParseRefuses(t *testing.T) {
	good := `{"v":1,"grid":{"cols":8,"rows":12},"stackDepth":5,"start":[{"id":"main","kind":"main"}],
		"rarity":{"4":"magic"},"rows":[{"id":"gems","types":["gem"],"noRarity":true}],"otherRow":"other",
		"gems":{"types":["gems"]},"currency":[{"id":"gems","accepts":["gem"],"capBy":"gemtype","caps":[30,60]}],
		"prices":{"plainTabs":[1500]}}`
	if _, err := Parse([]byte(good)); err != nil {
		t.Fatalf("minimal table refused: %v", err)
	}
	bad := map[string][2]string{
		"version":        {`"v":1`, `"v":2`},
		"grid":           {`"cols":8`, `"cols":0`},
		"depth":          {`"stackDepth":5`, `"stackDepth":0`},
		"no main":        {`"kind":"main"`, `"kind":"plain"`},
		"start kind":     {`"kind":"main"}]`, `"kind":"main"},{"id":"g","kind":"gems"}]`},
		"rarity word":    {`"magic"`, `"blue"`},
		"rarity key":     {`"4":`, `"x":`},
		"other is a row": {`"otherRow":"other"`, `"otherRow":"gems"`},
		"capBy":          {`"capBy":"gemtype"`, `"capBy":"cells"`},
		"caps fall":      {`[30,60]`, `[60,30]`},
		"price":          {`[1500]`, `[9000000]`},
	}
	for name, r := range bad {
		s := strings.Replace(good, r[0], r[1], 1)
		if s == good {
			t.Fatalf("%s: replacement did not apply", name)
		}
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
