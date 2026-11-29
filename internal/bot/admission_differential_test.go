package bot

import (
	"fmt"
	"sort"
	"testing"

	"d2lod-bot/internal/admit"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Exhaustive offline differential of admit.MayEnter / admit.MayLeaveTown against the old judges they replace (earlyRouteWhy,
// povertyAreaWhy, kitFloorWhy, leanEntryWhy in that order; questWalkCheck at the town exit), card admissiondiff,
// docs/probes/admission-differential-2026-11-28.md. The input space is the cross product of every threshold neighbourhood of
// internal/plandata/admission.json: level, max life, life percent, healing potions (belt or pack), portal, gold, difficulty, try,
// corpse run, standing area and target area. Three builds: Paladin (melee), Sorceress (caster), Necromancer (caster, other
// data floors). Any disagreement class not listed in admissionIntended fails the test.

// admissionIntended: classes that may differ, with the reason. Empty: the function and the old judges agree on every input.
var admissionIntended = map[string]string{
	// the town-exit lean line has no old judge: the function logs it and admitLeave never acts on it
	"leave lean-exit shadow-only (not acted on)": "lean life line at the town exit, shadow log only",
}

type diffClass struct {
	n       int
	example string
}

type diffGrid struct {
	diff                               d2.Difficulty
	levels, maxLives, pcts, heals, sts []int
}

func TestAdmissionDifferentialExhaustive(t *testing.T) {
	if testing.Short() {
		t.Skip("about 25 s per run; the full sweep runs in the non -short test pass")
	}
	// every area of a road, the Den, towns, the act fields and a spread of areas with no row at all (monster level decides poverty)
	targets := []int{0, 100, 120}
	for a := 1; a <= 13; a++ {
		targets = append(targets, a)
	}
	for a := 40; a <= 75; a++ {
		targets = append(targets, a)
	}
	golds := []int{0, 20, 60, 140, 5000}
	grids := []diffGrid{
		{d2.Normal, []int{1, 5, 7, 8, 9, 10, 14, 15, 16, 19, 20, 22, 24, 26, 30}, []int{60, 130, 220}, []int{59, 60, 100},
			[]int{0, 1, 2, 3, 4, 5}, []int{1, 2, 47, 73}},
		{d2.Nightmare, []int{5, 8, 20, 26}, []int{100, 220}, []int{30, 100}, []int{0, 2, 4}, []int{1, 2, 47}},
	}
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress, d2.Necromancer} {
		g := admitRig(t, class, 1, 2, 100, 0, true, 0)
		classes := map[string]*diffClass{}
		cases, agreeRefused := 0, 0
		note := func(key, ex string) {
			c := classes[key]
			if c == nil {
				c = &diffClass{example: ex}
				classes[key] = c
			}
			c.n++
		}
		for _, gr := range grids {
			for _, lvl := range gr.levels {
				for _, ml := range gr.maxLives {
					for _, pct := range gr.pcts {
						for _, heal := range gr.heals {
							for _, tp := range []bool{false, true} {
								for _, pack := range []bool{false, true} {
									if pack && heal == 0 {
										continue
									}
									for _, stand := range gr.sts {
										gold := golds[(lvl+heal+ml)%len(golds)]
										g.w.set(func(w *world) {
											w.diff, w.level, w.area, w.maxL, w.life, w.gold0 = gr.diff, lvl, stand, ml, ml*pct/100, gold
											var keep []d2.Unit
											for _, u := range w.items {
												if u.Class != 1 && u.Class != 5 {
													keep = append(keep, u)
												}
											}
											w.items = keep
											if tp {
												w.items = append(w.items, d2.Unit{ID: 799, Type: d2.TypeItem, Class: 5, Item: &d2.Item{Where: d2.ContInventory}})
											}
											where := d2.ContBelt
											if pack {
												where = d2.ContInventory
											}
											for i := 0; i < heal; i++ {
												w.items = append(w.items, d2.Unit{ID: uint32(700 + i), Type: d2.TypeItem, Class: 1, Item: &d2.Item{Where: where}})
											}
										})
										g.r.loop.tpSeen = tpDebounce{} // the portal verdict is debounced over virtual time: each state starts from its own look
										s := g.r.poll()
										if got := healingOf(g.r.resInput(s)); got != heal {
											t.Fatalf("rig healing %d, want %d (pack %v)", got, heal, pack)
										}
										if got := g.r.resInput(s).HasTP; got != tp {
											t.Fatalf("rig portal %v, want %v", got, tp)
										}
										for _, mode := range []string{"plain", "try", "corpse"} {
											task.SetTry(mode == "try")
											g.r.corpseRun.Store(mode == "corpse")
											purp := admit.Level
											if mode == "corpse" {
												purp = admit.CorpseRun
											}
											v := g.r.admitView(s)
											for _, a := range targets {
												old := g.r.rowsEnterWhy(s, a)
												nv, err := admit.MayEnter(v, a, purp)
												if err != nil {
													t.Fatal(err)
												}
												cases++
												if old != "" && old == nv.Why {
													agreeRefused++
												}
												if old == nv.Why {
													continue
												}
												cell := "words"
												if old == "" {
													cell = "new-only"
												} else if !nv.Refused {
													cell = "old-only"
												}
												note(fmt.Sprintf("enter %s row=%q", cell, nv.Row),
													fmt.Sprintf("%v diff %v lvl %d maxL %d life%% %d heal %d(pack %v) tp %v stand %d -> area %d %s: old %q new %q", class, gr.diff, lvl, ml, pct, heal, pack, tp, stand, a, mode, old, nv.Why))
											}
											if stand != 1 {
												continue
											}
											// the quest-walk kit at the town exit
											oldW, oldKit := g.r.questWalkCheck(s)
											p := admit.QuestWalk
											if mode == "corpse" {
												p = admit.CorpseRun
											}
											nv, err := admit.MayLeaveTown(v, p)
											if err != nil {
												t.Fatal(err)
											}
											cases++
											if oldW != "" && oldW == nv.Why {
												agreeRefused++
											}
											if nv.Row != "quest-walk" {
												if nv.Row != "" && oldW == "" {
													note("leave lean-exit shadow-only (not acted on)", fmt.Sprintf("%v lvl %d maxL %d life%% %d: %s", class, lvl, ml, pct, nv.Why))
												} else if nv.Row != "" {
													note("leave BUG old refuses, new lean", fmt.Sprintf("%v: old %q new %q", class, oldW, nv.Why))
												}
												nv = admit.Allow
											}
											if oldW != nv.Why || oldKit != nv.KitOnly {
												note(fmt.Sprintf("leave quest-walk row=%q", nv.Row),
													fmt.Sprintf("%v diff %v lvl %d heal %d tp %v gold %d %s: old %q/%v new %q/%v", class, gr.diff, lvl, heal, tp, gold, mode, oldW, oldKit, nv.Why, nv.KitOnly))
											}
										}
										task.SetTry(false)
										g.r.corpseRun.Store(false)
									}
								}
							}
						}
					}
				}
			}
		}
		keys := make([]string, 0, len(classes))
		for k := range classes {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		t.Logf("%v: %d cases, %d agree-and-refused, %d disagreeing classes", class, cases, agreeRefused, len(keys))
		for _, k := range keys {
			t.Logf("  CLASS %s n=%d e.g. %s", k, classes[k].n, classes[k].example)
			if _, ok := admissionIntended[k]; !ok {
				t.Errorf("%v: unexpected disagreement class %s (%d cases), e.g. %s", class, k, classes[k].n, classes[k].example)
			}
		}
		if agreeRefused == 0 {
			t.Errorf("%v: no refused/refused case: the sweep exercised no row", class)
		}
	}
}
