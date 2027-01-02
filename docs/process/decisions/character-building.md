# Decision: character building (stat and skill points, which table)

> status: proposed (card dtdecpages). Not in force; Numbers are the review's Phase 2g targets (section 7). Map M7. Index: [README](README.md). Lowest measured waste (rank 7, review 4.1): 27 of 194 runs with the fighter and the desk on different tables, one double spend fixed on 2027-01-01 (TASK-76290).

## Owner function

- **Target:** one "the hero's table" answer that reads the desk's stored plan, then the catalogue's class default. The `SelectBuild`/`ResolveBuild` callers use it. One spend executor (the desk, `points.Desk`), one legality rule (`skilltree.CanAdd`, equal to the game on 2,169 cases in M7).
- **Today (U, M7):** two executors (`leveler.Leveler.Do` through `bot.pointsStep`, and `points.Desk.AutoAllocOnce` on a 3 s ticker) gated by `(resource.pointsDecisions || desk.Autopilot()) && !desk.OwnsPoints()` in `cmd/d2bot/pointswire.go`. Only the desk reads the hero's locked plan; 10 other sites recompute from the skills owned. The two defaults disagree for 4 of 7 classes.

## Data place

- **Target:** `build-catalog.json` for defaults; the five code registries go.
- **Today (U):** 5 default registries plus the catalogue (7 `classDefault`), 73 build files (3,287 rows, 7 classes), 3 encodings of the auto-spend switch, 16 `Store.Settings` fields, 10 knobs around points and respec.

## Paths and threshold sites today

| What | Count | Tag | Re-count command |
|---|---|---|---|
| Table-choice sites | 11 | U (M7 7) | none |
| `SelectBuild` + `ResolveBuild` call sites | 12 (6 + 6) | V | `git grep -n 'SelectBuild(\|ResolveBuild(' -- '*.go' ':!*_test.go' \| grep -v 'func ' \| wc -l` = 12 (map: 6 + 6, equal) |
| `OwnsPoints` sites | 3 | V | `git grep -n 'OwnsPoints' -- '*.go' ':!*_test.go' \| wc -l` = 3 (lines incl. definition) |
| Spend executors / spend primitives | 2 / 5 | U | none |
| Game-rule copies of "clvl >= reqlevel, reqskill has a point" | 8 plus the helper `plandata.SkillCapClvl` | U | none |
| Default registries | 5 plus catalogue | U | none |

## Proof kind

Dead stock (`leveler/unlocks.go` 344 lines not wired, `Options.ActiveTable`, `Store.ClearBuild`, `EffectiveRows`, the `endgame_for` and `default_for_class` branches with 0 of 73 files, `buffDue` with modes 0 and 1 of `combat.deliveryUpkeep`, `combat.Playable`): **P-dead**. Merging the executors and the table choice: **P-diff** for every table and every level, the plan from both executors on the same hero. Owner-gated first: respec mechanism (plan switch or data-driven steps, not both) and whether the click backend is still used (U).

## Numbers

| counter | today | target | tag |
|---|---|---|---|
| Table-choice sites | 11 | 1 | U |
| Spend executors | 2 | 1 | U |
| Game-rule copies | 8 | 1 plus the helper | U |
| Default registries | 6 (5 plus catalogue) | 1 | U |
| Runs with fighter and desk on different tables | 27 of 194 | 0 | U |

## Disagreements between map and recount

None found; the two V recounts equal the map. Everything else is U.
