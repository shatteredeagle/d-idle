package watch

import (
	"regexp"
	"strings"
	"testing"

	"d2lod-bot/internal/decide"
)

// The Policy plan card (card uipolicyplan): the plan band host and an "Open plan" link to the Plan tab, locked options with
// their price AND the balance, a buy tap that is off while the balance is short, and Boldness explained in plain words.
func TestPolicyPlanCardWords(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		cat, _ := decide.Shipped()
		tbl, _ := decide.ShippedPolicy(cat)
		st, err := decide.Open(t.TempDir(), "pol", cat, &decide.ManualClock{})
		if err != nil {
			t.Fatal(err)
		}
		sheet, err := NewPolicySheet(st, cat, tbl, func() string { return class }, func() float64 { return 1 }, NewAwayLog(func() float64 { return 1 }), nil)
		if err != nil {
			t.Fatal(err)
		}
		sheet.SetStarts(func(string) (map[string]string, error) { return nil, nil })
		r := struct{ sheet *PolicySheet }{sheet}
		r.sheet.SetUnlocker(func(id string) (bool, int64, string) {
			switch id {
			case "repair_break":
				return false, 40, "Repair the moment an item breaks."
			case "repair_hour":
				return false, 120, "Repair once an hour."
			}
			return true, 0, ""
		})
		r.sheet.SetBalance(func() (int64, bool) { return 42, true })
		v, err := r.sheet.View()
		if err != nil {
			t.Fatal(err)
		}
		if v.Tally == nil || v.Tally.Have != 42 || v.PlanHref != "/watch/points" {
			t.Fatalf("%s: tally %+v href %q", class, v.Tally, v.PlanHref)
		}
		page := string(RenderPolicy(v))
		for _, want := range []string{`id="pband"`, `<a class="pbtn" href="/watch/points">Open plan</a>`, `src="/watch/planband.js"`, "To change the plan, open it and pick another.", "How much risk the hero takes in a fight"} {
			if !strings.Contains(page, want) {
				t.Errorf("%s: the page lacks %q", class, want)
			}
		}
		text := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(page, " ")
		locks := regexp.MustCompile(`Costs (\d+) points\. You have 42(, \d+ short)?\.`).FindAllStringSubmatch(text, -1)
		n := 0
		for _, o := range v.Rows {
			for _, op := range o.Options {
				if op.Locked {
					n++
				}
			}
		}
		if n == 0 || len(locks) != n {
			t.Errorf("%s: %d locked options but %d price-and-balance lines: %s", class, n, len(locks), text)
		}
		// 40 is affordable (buy tap on), 120 is 78 short (buy tap off)
		if !strings.Contains(text, "Costs 120 points. You have 42, 78 short.") || strings.Contains(text, "Costs 40 points. You have 42, ") {
			t.Errorf("%s: shortfall words wrong: %s", class, text)
		}
		if strings.Count(page, `data-act="buy"`) != n || strings.Count(page, `data-act="buy" data-unlock="repair_hour" disabled`) != 1 || strings.Contains(page, `data-unlock="repair_break" disabled`) {
			t.Errorf("%s: buy taps: %s", class, page)
		}
		// no balance known: the price stands alone and no tap is switched off
		r.sheet.SetBalance(nil)
		v, _ = r.sheet.View()
		page = string(RenderPolicy(v))
		if v.Tally != nil || strings.Contains(page, "You have") || strings.Contains(page, " disabled aria-disabled=\"true\">Unlock") {
			t.Errorf("%s: no-balance page wrong", class)
		}
	}
}
