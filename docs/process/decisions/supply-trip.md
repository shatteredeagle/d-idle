# Decision: supply trip (go to town for supplies)

> status: proposed (card dtdecpages). Not in force; Numbers are the review's Phase 2b targets (section 7). Map M2. Index: [README](README.md). This page also owns the shared facts of Phase 2a (one healing count, one wealth, one has-portal, one home-reach table), which the survival, mercenary and gear pages read.

## Owner function

- **Target:** one pure trip verdict `(facts, policy) -> go | no, reason (enum), emergency`, called by the guard tick, the chore step, `rest`, the board restock and the task-layer chores insert. The three wrappers (`tripState`, `needChores`, rest) keep only what is theirs (boss run, no-portal step).
- **Today (U, M2):** 13 independent implementations of "short of supplies, go to town" (P1..P7, P15..P18, P22 in the map), evaluated by three wrappers that disagree under the default configuration. The default `town.beltTrigger 1` (owner go 2026-12-17: trip only on an empty belt and gold above 500 and a tome) is read by 9 sites; the three paths that start most trips ignore it (`resource.TownTripTrigger`, `choresDue` healing below `resupplyPotions`, `RecoveryKitTrip`). `choresDue` is `internal/bot/goal.go:538` (V, found by grep).

## Data place

- **Target:** one supply policy row per class: the count that triggers, the kit that is bought, the gold that makes a visit worth it; the shop buys to the same row so the reason agrees with the purchase. Healing count, gold basis, has-portal and home-reach become one function or table each.
- **Today (U):** 20 stored healing-count numbers and 19 gold thresholds across knobs, constants and JSON; 13 layers for the one value "how short must I be to trip from the field".

## Paths and threshold sites today

| What | Count | Tag | Re-count command |
|---|---|---|---|
| Independent trip implementations | 13 | U (M2 3) | none (structural; the map's path table P1..P22) |
| `Town.ToTown` call sites in `internal/bot` (settled rule, S site `to_town_calls_bot` of `tools/ci/decisionbudget.py`: regex `\bTown\.ToTown\b`, `internal/bot/*.go`, non-test files, `//` comments stripped) | 29 | V | `python3 tools/ci/decisionbudget.py` (reading in `tools/ci/decision-budget.json`) = 29, equal to the map. A raw `git grep -n 'Town\.ToTown' -- 'internal/bot/*.go' ':!*_test.go' \| wc -l` gives 35 because it also counts 6 comment-only mentions (earlyroute.go:143, goal.go:2264, kitgate.go:216, pausetown.go:7, playeraction.go:123, routeguard.go:444); the difference is comments, not tests or other packages. The settled rule is the one the budget counts |
| Reason producers in `choresDue` + `needChores` | 12 + 2 | U (M2 1) | `sed -n '538,674p' internal/bot/goal.go` (read, no count command yet) |
| Healing-potion definitions | 9 | U | none |
| Gold-basis definitions | 6 | U | none |
| Latch, back-off and cap mechanisms | 13 | U | none |
| Home-reach and safe-without-kit area sets | 8 | U | none |
| Trip starters outside the `choresDue` chain | 6 | U | none |
| Retired knob files in this area | 13 of 56 | 56 total V | `ls internal/env \| grep -c '^retired_'` = 56 |
| Knobs in the area | `town.*` 68, `resource.*` 80, `bot.*` 117 | V | README group command |
| Knob/data groups dead at default | 6 | U | P-dead first |

Measured symptom (one arm, 22.5 virtual hours, U): 479 town entries, 43 percent of finished trips spent 0 gold, 80 recovery cycles, 42 poverty flips, 26 town-loop guard firings.

## Proof kind

**P-dead** for the listed dead stock (`ChoreTrip` rows with no reader, `resource.tripBudget`, `tripWindowMin`, `tripGoldFloor`, `minFieldBeltPct`, `tripWorthIt`, `poorKit`). **P-golden** over logged hero states for where the 9 healing and 6 gold definitions differ (each difference is a decision for the architecture owner), then **P-replay** on a new `trip input` record per change of verdict. The behaviour part (`beltTrigger` either removed or made the rule, owner question 5) is **P-arms**: town entries per game minute, game minutes in town by emitter, zero-spend share, belt at the decision.

## Numbers

| counter | today | target | tag |
|---|---|---|---|
| Trip implementations | 13 | 1 | U |
| Healing-potion definitions | 9 | 1 (`supply.CountOf`) | U |
| Gold bases | 6 | 1 (one wealth function) | U |
| Trip latches | 13 | at most 4 | U |
| Home-reach area sets | 8 | 1 (one table read by decision and executor) | U |
| Finished trips that spent 0 gold | 43 percent (one arm) | at most 15 percent | U |
| Town entries per game minute | 0.31 Barbarian, 0.34 Sorceress | at most 0.23 | U |
| Recovery cycles per 22.5 virtual hours | 80 | at most 20 | U |

## Disagreements between map and recount

- `Town.ToTown` in `internal/bot`: none; 29 by the settled rule (map 29). A raw grep reads 35 only because it counts 6 comment lines.
- Everything else is U from the map; no other count re-run here.
