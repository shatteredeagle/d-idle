# Admission differential, 2026-11-28 (card admissiondiff)

> status: current. Offline only: no game, no soak, no live run. Tags: V = run today in this worktree, U = not verified.

Question (ledger-proof-review-2026-11-28.md section 3.13): can the pure function `admit.MayEnter` / `admit.MayLeaveTown` (`bot.admission` 1) be proven equal to the old judges it replaces by an exhaustive offline differential instead of a soak?

## Method (V)

Test: `internal/bot/admission_differential_test.go`, `TestAdmissionDifferentialExhaustive` (skipped under `-short`, about 25 s).

- Old side: `Runner.rowsEnterWhy` (earlyRouteWhy, povertyAreaWhy, kitFloorWhy, leanEntryWhy in the old order) and `Runner.questWalkCheck`, on a real `Runner` over the bot's fake world, so the inputs go through the real `resInput`, `fieldsOfAct`, `areaMLvl`.
- New side: `admit.MayEnter(r.admitView(s), area, purpose)` and `admit.MayLeaveTown`. Compared on the words, as `admitNote` does (equal words = agree), and for the quest-walk exit also on `kitOnly`.
- Inputs: three builds (Paladin = melee, Sorceress and Necromancer = caster), Normal and Nightmare, 15 levels around every threshold of `internal/plandata/admission.json` (1 to 30), max life 60 / 130 / 220, life percent 59 / 60 / 100 (the lean line is 60), healing potions 0 to 5 in belt or pack, portal yes/no, gold buckets, the hero standing in town, a field, a road or another act, 52 target areas (every road area, the Den, towns, fields, no-row areas), and three modes: plain (Level purpose), the owner's try anyway, a corpse run (CorpseRun purpose). About 1.94 million judged cases per build, 5.8 million in all; about 0.43 million per build are refused by both sides with identical words.
- The portal verdict is debounced over virtual time (`tpDebounce`); the sweep resets it each state and asserts the rig reports the portal and the potion count it set (a first sweep without the reset silently ran with a latched portal and hid every no-portal state: fixed, V).
- Mutation check (V): changing the lean line `<` to `<=` in `internal/admit/admit.go` makes the test fail with 5031 new-only cases per build (reverted).

## Result (V)

| class | cases per build | verdict |
|---|---|---|
| enter, any cell (new-only, old-only, words) | 0 | none: the function and the old judges give the same words on every input |
| leave, quest-walk row (words and kitOnly) | 0 | none |
| leave, lean exit line (function refuses, quest-walk open, old judge has none) | 189 | INTENDED: `admitLeave` logs it and never acts on it (`nv.Refused = false` for any row but quest-walk); it is the shadow-only line of `admission.go` |

No BUG found. Disagreements that would act: none.

## What the differential does not cover (U)

- Providers that are not rows and are asked before the function: the route guard, Barracks, tower (`areaGuardWhy`, `routeguard.go:180`), the Den floor (`denFloor`, `View.Knobs` is never filled by `admitView`, so the knob row stays with the old gate on both sides), the boss floors and the gear gate. They are unchanged by the knob; their areas still appear in the target list but never reach `admitEnter` in production.
- Real game states that the fake world cannot produce (corpse position, merc, hostiles). The inputs of both sides are the same `resInput` snapshot, so this does not create a difference between them.
- A wrong rule that both sides share (a floor that is too low): equality proves the swap, not the numbers. Those stay with the margin model (P10).
- `admission shadow` lines on the real sandboxes (`cmd/d2shadow`): not counted here; the proof does not need them.
