# Decision: gear and shopping (what to wear, what to buy)

> status: proposed (card dtdecpages). Not in force; Numbers are the review's Phase 2f targets (section 7). Map M5. Index: [README](README.md).

## Owner function

- **Target:** one comparator ("is A better than worn B") and one vendor-upgrade buyer. Keep the leveler's (`ChooseGearFor`, `leveler.Shop` in `internal/leveler`: budget, room-making, pair rule, failure memory); the `gearshop` chore calls it. `town.ShopUpgrades` merges into it; `loot.WearScore` and the base-damage rules move onto the comparator for town wear and pickup.
- **Today (U, M5):** 5 buy paths, 7 wear paths, 4 comparators (5 distinct formulas with 5 thresholds), 2 requirement checkers, 2 failure memories, behind one switch (`resource.gearDecisions`) and one early/late split (`resource.earlyGearMax`, default literal in 3 places). Both vendor buy paths share the 10000/20000/30000 gold reserve, duplicated in two packages: 49 of 49 `leveler.Shop` passes in 5 Barbarian arms were capped to budget 0, no purchase; the `gearshop` chore ran 0 times, was "not needed" 1,612 times.

## Data place

- **Target:** one reserve table (the town copy deleted) and an owner answer on what it measures (owner question 8, reserve on pack plus stash gold).
- **Today (U):** 22 gear and shopping knobs plus `povertyfarm.json` (`earlyShop`, `kitFloor`), `plan.json`, `weights.json` (73 builds), `dualwield.json`, `onehand2h.json`, `milestones.json`; 13 layers for one "what gets bought" answer, of which the difficulty reserve alone zeroes the result in every arm measured.

## Paths and threshold sites today

| What | Count | Tag | Re-count command |
|---|---|---|---|
| Buy paths / wear paths / comparators | 5 / 7 / 4 | U (M5 9) | none |
| `GearDecisions` sites (player/bot switch) | 20 | V | `git grep -n 'GearDecisions' -- '*.go' ':!*_test.go' \| wc -l` = 20 (map: 20 call sites, equal) |
| `BotDecidesGear` / `botGear()` call sites (settled rule, S site `bot_decides_gear_calls`: regex `\.(?:BotDecidesGear\|botGear)\(\)`, `internal/**` and `cmd/**`, non-test, comments stripped, `func` lines skipped) | 20 | V | `python3 tools/ci/decisionbudget.py` = 20, equal to the map's 20 (the bare `BotDecidesGear()` call gives 9 because `internal/town` wraps it in `botGear()`). The 13 of my first raw grep counted identifier lines of `BotDecidesGear` only (wrapper calls missing, definition included): a different measure, not used |
| Gear and shopping knobs | 22 | U | none (list in M5 9) |
| Reserve and floor numbers on the buy side | 6 literals (3 rows x 2 copies) plus about 10 others | U | none |

## Proof kind

Dead stock (`bot.povertyTier` with `ChorePlan.GearTier`: 5 writers, 0 readers; `items.oneHand2h`; `resource.PlanBuys`, `PricesAt`, `DefaultPrices`, `PrefTier`; `bot.gearMinGold`, `gearBudgetPct`, `gearReserve` and the `earlyShop` block while the reserve is unreachable): **P-dead** from the logs already read (0 buys). Comparator merge: a **P-diff** over item pairs from stored inventories and vendor stocks, listing where the two scores disagree (U whether the logs carry enough stock detail; if not, add the stock to the existing `gear shop` line first).

## Numbers

| counter | today | target | tag |
|---|---|---|---|
| Gear buy paths | 5 | 3 (upgrade, rebuy, ammo) | U |
| Comparators | 4 | 1 plus the ammo rule | U |
| Gear knobs | 22 | about 15 | U |
| `BotDecidesGear` / `botGear()` call sites | 20 (settled rule) | 3 entry points | V today |
| Vendor passes that bought nothing (5 arms) | 49 of 49 | recorded | U |

## Disagreements between map and recount

- None: the map's 20 equals the settled rule. The `GearDecisions` grep (20 lines) is a separate measure (the knob `resource.gearDecisions` family) that happens to equal it.
- Everything else is U.
