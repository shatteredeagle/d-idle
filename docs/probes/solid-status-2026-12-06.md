# How solid are Paladin, Sorceress and Necromancer at Andariel (status, 2026-12-06)

> status: current (card solidstatus). Tags: V = read from a probe doc or runner report named in the row, S = derived, U = not shown. Every arena cell is a CHEATED/IMPOSSIBLE setup (clvl, tier kit, potions, merc are SETUP writes before the start, `writes after start: 0` by the runner assert): per [labels-and-claims](../process/labels-and-claims.md) these rows may only be called "kit-solid <class>/T<n> (setup-equipped)" when the kit is the registered tier and the runner judged; they never support "solid (earned)" or "uncheated".

## 1. The gate (what "solid" has to mean for the first non-rc release)
- Decision 2026-12-04 (docs/decisions.md): first-release Andariel pass = 8 kills of 10 fresh held-out seeds per class, one attempt per code version, runner-judged on a committed `official.*` row at a commit on main; kit-solid (gate level, that tier, capped purse, gate potions, merc) may speak for the release; arena cells are direction only unless the hero is faithful and n >= 8 per cell. Clock in virtual minutes, plus one real-time twin per class on the shipping engine (labels-and-claims, `release_rule` in data/seeds/heldout.json).
- Gate rows (internal/plandata/actgates.json): Paladin clvl 18 (owner 2026-12-05, palgatefix), Sorceress 18, Necromancer 18 PROVISIONAL (hypothesis, not a measurement).

## 2. Measured kills per class and clvl (Clopper-Pearson 95 percent; all arena, kit-solid at best)
| class | clvl / kit | kills | source (host, tree) | note |
|---|---|---|---|---|
| Paladin | 18 / T18 | 7 of 10 (35 to 93); 14 of 18 pooled | paladin-gate-confirm-2026-12-05 (M4) | before the nav-stall work; below 8 of 10 |
| Paladin | 18 / T18 | 8 of 8 new, 7 of 8 old | andystage-2026-12-05 (M4) | one seed apart, A/A pending |
| Paladin | 18 / auto | 11 of 12 base, 11 of 12 A/A (M4); 12 of 12 new (Windows lab) | regress1-2026-12-05 | 0 deaths in 36 runs |
| Paladin | 18 / auto | 12 of 12 (M1), 10 and 12 of 12 (M4, A/A), Holy Fire table 12 and 11 of 12 | palholy-holyfire-ab-2026-12-05 | ceiling at 18 |
| Paladin | 16 / T10 | 4 of 12, A/A 2 of 12 (M4); 1 of 12 (M1) | palholy-holyfire-ab | below the gate level; Holy Fire first table 8 and 9 of 12 (off by default) |
| Sorceress | 18 / auto | 11 of 12 base (M1), 5 of 12 on main after farmsched (Windows lab, 7 never started the boss run), 12 of 12 with `leveler.farmSchedule` 0 | regress1-2026-12-05 | farmsched regression found |
| Sorceress | 18 / auto | 12 of 12 knob off; 11 of 12 after the mana-restock fix (Windows lab) | farmmana-2026-12-06 | the one miss: nav, not mana |
| Sorceress | 18 / T18 | 7 of 7 (1 void), 7 of 8 old arm (M4) | andystage; sorc-static-opener-2026-12-05 | |
| Necromancer | 18 / table B, budget 45 | 7 of 12 (M1, base), 6 of 12 (M4, new); 7 of 7 and 0 of 8 on two other tree/seed sets | regress1; necro-cell-reconcile-2026-12-05 | bimodal, seed-dependent merc death; provisional gate |
| any | earned, fresh hero | none: earned Paladin runs stopped before Andariel (earned-paladin-andariel-*), earned Sorceress killed her once in clone run 1 at clvl 18 (one exploratory seed) | earned-*-2026-12-03/04 | no earned-path rate exists |

Held-out official rows (2-of-3 smoke bar, SETUP-EQUIPPED, Windows-lab or worker host, older code): Paladin T18 2 of 3 on 101-103 and 2 of 3 on 104-106 (both misses are nav defects); Sorceress 101-103 void (clone had already killed Andariel).

## 2b. Fresh confirmation on current main (this card, V from the runner reports)
Tree: origin/main 2c5295ec7 plus the register file only. Same host for both classes: M4 Mac lab (engine sha256 1b55cc76), `ARENA_PARALLEL` 2, `d2scenario bossarena plan -class C -axis level -values 18 -gear auto -merc on -retreat on -from-town -budget 20` (casters add `-belt hp1,hp1,mp1,mp1`), runner judged (`boss_killed`, `no_writes`), one run per seed, kit read back (`worn_start_ok` true in all 24), `writes after start: 0` in all 24 ledgers. Seeds registered before any run: `data/seeds/heldout.d/solidstatus.json` (Paladin 9100-9111, Sorceress 9200-9211, A/A 9300-9311 and 9400-9411 reserved, not needed). Jobs on the M4: 20261206-100201-23600b-b6b0d8 (Paladin), 20261206-100207-236288-fd75f1 (Sorceress); results fetched to ~/.cache/solidstatus.

| class | seeds | kills of 12 | 95% CI | deaths | median kill s | merc alive | verdict |
|---|---|---|---|---|---|---|---|
| Paladin 18 / T18 | 9100-9111 | 11 | 62 to 100 | 0 | 178 | 8 of 11 | meets 8 of 10 (kit-solid, arena) |
| Sorceress 18 / T18 | 9200-9211 | 12 | 74 to 100 | 0 | 69 | 9 of 12 | meets 8 of 10 (kit-solid, arena) |

Paladin miss, seed 9109 (V bot log): the board never started the Andariel run in 20 virtual minutes; the hero stayed in Black Marsh (area 6) clearing, 159 `nav.trace stall` lines, 0 deaths, 0 boss lines. The same failure class as the two nav stalls of palgate (1403, 1404): navigation, not damage. The runner marks it void (no boss decision) and it is counted here as a non-kill. Both classes are above 10 of 12, so no A/A was run (rule of the register). The Sorceress farmsched never-start regression of regress1 is not seen (0 of 12 never started), consistent with the farmmana fix.

Verdict: kit-solid Paladin/T18 and Sorceress/T18 at clvl 18 against d2d on current main, arena evidence only. Not an `official.*` row, so not the release certificate; the open items are in section 3.

## 3. Missing against the release gate
1. No `official.*` runner row has been run at a main commit for any class at n = 10 on fresh seeds; the arena cells above are "direction" unless the faithful-hero rule is met.
2. Earned-leveling path from a fresh character to Andariel: no pass rate for either class (levelfresh probe: Sorceress reaches clvl 18 in about 1800 game minutes, clvl 17 to 18 is the slow part).
3. 8-hour soak per OS and the update path: no result found in the probes read here (U); not covered by this page.
4. Real-time twin per class on the shipping engine: not found (U).
5. Necromancer: gate row provisional; arena rate about half.
