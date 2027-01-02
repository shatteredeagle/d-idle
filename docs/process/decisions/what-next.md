# Decision: what to do next (goals, quest board, routes, gates, boss start)

> status: proposed (card dtdecpages). Not in force; Numbers are the review's Phase 2d targets (section 7). Map M6. Index: [README](README.md). Rank 1 by measured waste (review 4.1), but it depends on the survival and supply pages, so it runs last in Phase 2.

## Owner function

- **Target:** one boss-start verdict `(quest, facts) -> start | not now (typed reason)` that reads one row. A refusal is returned to the caller as a value; the travel path stops writing bans for guard refusals.
- **Today (U, M6):** "what next" is 7 stacked mechanisms: goal manager, 17 pre-goal gates in `step()` (`internal/bot/loop.go`), 23 hooks in `runGoal()` (`internal/bot/goal.go`), 4 kind branches, 13 area-choice stages fed by 14 exclusion sources, the quest board (3 start paths, 11 readiness engines, 34 reason codes), 3 route choosers. The boss start has 6 layers that can refuse; the Andariel level alone is 12 numbers in 12 places (1, 10, 11, 13, 14, 15, 18, 21) and 9 healing-potion floors.

## Data place

- **Target:** the `internal/plandata/actgates.json` row per class; everything else reads it. Park, release, resume and retry go into the `resume.json` table.
- **Today (U):** `runs.json`, `boss_levels.go` (7 identical rows), `env.DefaultAndarielMinLevel*`, the boss script `MinLevel`, the `BossGate` floor and route-floor mix-in, the admission road row, the quest `legacyFloor`, and the knobs `boss.andarielMinLevel`, `boss.andarielMinLevelMerc`, `quests.andarielGateLevel` (all default 0, pinned in 77 arm rows).

## Paths and threshold sites today

| What | Count | Tag | Re-count command |
|---|---|---|---|
| Pre-goal gates / runGoal hooks / area-choice stages | 17 / 23 / 13 | U (M6 1) | none |
| `boardLegacy()` call sites (non-test, `internal/questboard`) | 23 (settled rule, S site `board_legacy_calls`: `\bboardLegacy\(\)` over `internal/**` and `cmd/**`, non-test, comments stripped) | V | `python3 tools/ci/decisionbudget.py` = 23. Two other measures are not the page number: my first grep restricted to `internal/questboard` gives 18 (package only; the rest of the 23 is in other packages), and the map's 20 is its own file-by-file tally (`exec` 8, `exec_sm` 5, `spendcap` 3, `desk_reason` 2, `desk` 1, `try` 1; the map located them in `internal/bot`, which is wrong) |
| Functions with no non-test caller | `Plan.DifficultyFor` (`internal/bot/plan.go:717`), `task.ReadyForNext` (`internal/task/hell.go:48`) | V | `git grep -n 'DifficultyFor(\|ReadyForNext(' -- '*.go' ':!*_test.go'` shows only the two definitions (map: 2, equal) |
| Lines naming the Andariel level knobs or defaults (measure: source lines matching the regex, not places; the map's 12 counts distinct places that hold a level number) | 49 | V | `git grep -n 'andarielMinLevel\|AndarielMinLevel' -- '*.go' ':!*_test.go' \| wc -l` = 49; the map's 12 places are semantic sites, not lines |
| Knobs in scope | quests 16, route 19 (U), campaign 15 (U), boss 18; `bot.*` 117 | V for quests, boss, bot | README group command (map: 68 in scope excluding `bot`) |
| Retired knob files / dark-launch ledger rows | 56 / 88 | V | README commands (map: 56, 88) |
| Readiness engines / refuse layers / route choosers | 11 (1 display-only) / 6 / 3 | U | none |
| Measured per arm: act-gate flips, Andariel chunk parks, `gate` area skips | 279, 15, 1,148 | U (one arm) | scanner of the review (R4), not in this repo |

## Proof kind

Legacy arm deletion (`boardLegacy()` with `repairLocked` and the `!Options.SM` constructors, `Plan.DifficultyFor`, `task.ReadyForNext`, display-only `internal/readiness`, `boss.andarielHold`, the `NextTarget` label): **P-dead** with `SM: true` forced. Merging the level numbers and potion floors: a start-gate golden over class x level 1..30 x potions 0..6 x portals 0..2 x merc alive or dead, then **P-diff** against the single function with listed differences. Behaviour: **P-arms** on accept/park per arm, act-gate flips, `gate` skips and "farming anyway" lines. The second quest driver (`taskStep`, `quests.board 0`): a census of which gates still set 0 first (U).

## Numbers

| counter | today | target | tag |
|---|---|---|---|
| Andariel level places | 12 | 1 | U |
| Healing-potion floors for the boss start | 9 | 2 (start row and door row) | U |
| Layers that can refuse the boss start | 6 | 1 | U |
| `boardLegacy()` call sites | 23 (settled rule; map 20 by its own tally) | 0 | V |
| `gate` ban writes per arm | 1,148 | 0 | U |
| Act-gate flips per arm | 279 | at most 20 | U |
| Andariel chunk parks per arm | 15 | at most 4 | U |
| Dark-launch ledger rows of retired knobs (25 of 88) | 25 | 0 | U |

## Disagreements between map and recount

- `boardLegacy()`: one settled number, 23 (budget); 18 is the questboard-only subset and 20 the map's tally (see the table).
- Everything else is U or a different measure as noted.
