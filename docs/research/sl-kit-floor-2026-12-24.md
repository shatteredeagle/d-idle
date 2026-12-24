# Kit self-heal road floor vs SoloLeveling (card slkitfloor, TASK-75727)

> status: read-only research, 2026-12-24. No code changed. Tags: V = read in code or source this session (file:line), S = a cited doc, U = unread or inferred.

## Question
Necromancer arm SXN26708 logged 135 `route guard: kit self-heal: N healing potions < 3 for 5 game minutes, the road floor is now 2` lines, 414 step refusals, 143 held-back auto-starts and 14 `too_weak` holds on Catacombs L2/L3, Jail L2 and Tower Cellar (task description, S). Is the kit self-heal floor a surviving floor that should be OFF, a SoloLeveling behaviour, or a safety rule to keep?

## 1. What SoloLeveling does with a low potion kit (V, `~/d2d-lab/priorart/SoloLeveling` at e938a70)
- The only potion-driven trip trigger is `Misc.townCheck` (`libs/SoloLeveling/Functions/MiscOverrides.js:297-363`): when a town portal tome exists, clvl above 2 and gold above 500, it asks for a trip if the belt holds no healing potion at all (`needhp`, lines 312-326) or no mana potion in a mana column (328-343), or keys are needed (348). A count of 1 or more never triggers.
- The trip is `Town.visitTown` (`TownChicken.js:103-114`, `TownOverrides.js:1416-1450`): town chores, then portal back to the same spot and keep going. No area is skipped, no quest is deferred, no level is farmed first.
- A second trigger is the life chicken `Config.TownHP` 35 percent when a tome exists (`config/Necromancer.SoloLeveling.js:99`, V).
- Belt refill target: `MinColumn` is belt size minus 1, so a refill happens at the next town visit when a column is short by 2 or more (`TownOverrides.js:678-735`, `config/Necromancer.SoloLeveling.js:113-116`, V). That is a refill rule inside a visit, not an entry gate.
- No script checks potions, level or life before entering Catacombs, Jail or Tower Cellar. Andariel's script has no level or kit check; its only town trip is antidotes when poison resist is under 75 (audit section 1 row 11, S; `docs/research/sololeveling-alignment-audit-2026-12-23.md` S10 line 179, S: "no area level or life test outside farm predicates").
- So SL's answer to a low kit is: go to town when the belt has no healing potion, return, continue. It never holds back, never trains first.

## 2. What our code does
- `internal/bot/kitrelax.go:22-52` (V): `relaxKit` starts a clock when `w.Potions < task.KitHealingFloor(w)`, and after `route.kitRelaxMin` (5 game minutes, `internal/env/tuning_route.go:56`, V) sets `KitPlan.Relax = 1` and logs line 49 once per episode. It never relaxes a floor of 1.
- `task.KitHealingFloor` (`internal/task/route.go:369-374`, V) = plan healing minimum minus slack minus relax, floor 1. It is read only in `kitWhyAt` (`route.go:278`, V) and in the log.
- Crucially `kitWhyAt` returns `beltTriggerWhy` BEFORE it reads the plan when `w.BeltTrigger` is set (`route.go:273-275`, V). `beltTriggerWhy` (`route.go:300-308`, V) refuses only for `Potions < 1` with `env.BeltTriggerReady` (clvl, gold, tome), which is SL's trigger.
- `town.beltTrigger` defaults to 1 since 2026-12-17 (`internal/env/tuning_town.go:83`, git `20de5b56a6`; `docs/knobs.md:224`, V). Its own description says the road and tower kit counts, kit floor tiers and kit band minimum "stop holding or rerouting the hero".
- `relaxKit` is not gated by `BeltTrigger` (`kitrelax.go:26-52`, called from `routeguard.go:707`, V). With the default on, the guard that reads the floor is bypassed, yet the clock and the log line still run on the unused count floor.
- Admission: the `kitFloor` row (`admission.json:32-38`) is skipped when `BeltTrigger` (`internal/admit/admit.go:199`, V). The `act1_cathedral_catacombs` row (`admission.json:21`, V) carries `minLevel` 11 and `kit healing 1`; the level part is off by default since 2026-12-23 (`route.roadFloorsOff` 1, `tuning_route.go:56`, git `f54a0f493e`, V). The row's own `evidence_ref` says the level 11 floor "was not found in the SoloPlay source" (V, row text).
- `route.catacombsMinHealing` is a dark-launch knob, default 0 (`docs/knobs.md:503`, V), so it is not the source.
- Other `too_weak` sources exist: any refusal text containing "clvl", "level" or "too weak" maps to `too_weak` (`internal/bot/outcome.go:80-83`, V), and a chore report with unwearable gear sets `too_weak` holds (`outcome.go:279`, V). The word "level" also appears in kit and floor messages, so the label is not proof of a level floor (U which guard produced the 14).

## 3. Difference
| | SoloLeveling | Ours, beltTrigger 1 (default) | Ours, beltTrigger 0 |
|---|---|---|---|
| Trip trigger | belt has zero healing potions, gold over 500, clvl over 2 | same (V) | potions below plan floor (about 3 to 6) |
| Area entry with a thin kit | never held | not held, except 0 potions with money (V) | held until the floor is met, relaxed by 1 after 5 minutes |
| Self-heal | none | log line and clock run but nothing reads the result (V reading, U not observed live) | active |

## 4. Reading the arm (U)
I did not have the arm's config or logs here. Two explanations fit the 135 lines, and the log alone cannot separate them:
1. The arm ran `town.beltTrigger 0` (an old-gates or comparison arm), so the floor is live and relaxed once per episode. Then the floor is a surviving count gate, not SL.
2. The arm ran defaults. Then the 135 lines are cosmetic: `relaxKit` logs on a floor `kitWhyAt` does not read, and the 414 refusals and 14 `too_weak` come from other guards (admission legacy rows, geargate, quest holds). Removing the self-heal would change nothing about the stall.
Check: the arm's tuning dump for `town.beltTrigger`, and whether any refusal text in the arm says `healing potions < N` (that text exists only on the count path, `route.go:282`, V) instead of `no healing potion`.

## 5. Is it a safety rule to keep?
- S: the owner's 2026-12-11 deathrules decision (death is inevitable; a floor the hero cannot hold for 5 minutes costs more than the potion, `docs/knobs.md:502`) made the self-heal a softener of a count floor. Its premise (a count floor exists) is what beltTrigger removed.
- S: the Catacombs entry guard (`route.catacombsMinHealing`) exists as an opt-in safety rule for the 44 of 60 baseline deaths in area 33 and is not affected by the self-heal (`knobs.md:503`, V). That is the place a Catacombs safety rule would live, if wanted.

## 6. Recommendation (NEEDS OWNER)
Choose one:
- **Align (recommended).** Treat the kit self-heal as dead weight under SoloLeveling alignment: SL has one potion trigger (empty belt, then town and back). Concretely, (a) a bot-lane card: skip `relaxKit` (and its log) when `Tune.Town.BeltTrigger > 0`, so the log stops claiming a floor that nothing enforces; (b) confirm with the arm's tuning dump which case of section 4 applied; (c) if case 1, the finding is that the arm was a count-gate arm and `town.beltTrigger 1` already is the aligned setting, no table change. Owner lane: bot (`internal/bot/kitrelax.go`; the knob `route.kitRelaxMin` can stay as the beltTrigger 0 fallback).
- **Remove.** Delete `route.kitRelaxMin` and the Relax field once `town.beltTrigger 0` is retired. Larger, bot plus core (`internal/task/route.go`, `world.go`); not needed now.
- **Keep.** Only as the beltTrigger 0 fallback; it is not an SL behaviour and not a needed safety rule at defaults.
Not a table change: `admission.json` has no kit self-heal row; the `act1_cathedral_catacombs` `kit healing 1` is the SL-style empty-belt rule and should stay. The unrelated question "should the Catacombs level 11 floor in that row exist" is already answered by `route.roadFloorsOff` (off).

Glossary suggestion (report only): "kit self-heal" (the 5-minute one-potion relax) and "belt trigger" are two names for different layers; a one-line entry would stop the mixup.
