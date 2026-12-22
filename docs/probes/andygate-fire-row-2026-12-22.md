# Why the Fire Ball Sorceress row makes zero Andariel decisions (andygate, 2026-12-22)

> status: offline reading of one finished arm log plus code; nothing ran. Card: task-75348 (andygate).

Tags: V = read in the arm log or the code at the cited line, S = secondary doc, U = unverified.

## 1. Answer

The Fire Ball row is stopped by TWO different conditions, in two clvl phases. Neither is the Andariel act gate (that reads "met").

| Phase | Hero | Blocking condition | Tag |
|---|---|---|---|
| A. clvl 6 to 16 (max life 45 to 99) | the quest starts (40 starts of `sisters_to_the_slaughter/andariel`), then parks every time | road floor: `underground_passage` wants caster max life 100 (`internal/plandata/admission.json:9`, read at `internal/bot/earlyroute.go:107-108` and `internal/admit/admit.go:153-154`). The step `quest.sisters_to_slaughter/to-catacombs` is refused `route_closed`, 3 tries, "too weak for Go to Catacombs level 4", parked | V |
| B. clvl 17 to 22 (max life 100 to 165) | no more starts | readiness is `risky`, auto-start takes `safe` only (`internal/questboard/auto.go:329-331`, `internal/bot/actgate.go:129-131`), plus a kit that never fills: 0 to 3 healing potions against 4 (readiness) and 1 (gate), mana potions 0 to 1 against 2, 26 deaths | V (log), U (why the kit never fills) |

So the zero is "Andariel never reached", not "reached and not decided": no `boss run` or `boss decision` line exists in the arm log (V, grep of 1.49 M lines; `internal/boss/run.go:166` writes it only once the fight starts).

## 2. Evidence (arm SXQD6111, row `level.fresh-andariel-sorc-b`, build `sololeveling_sorceress_leveling`, 3972 `minute` lines)

- Gate is not the blocker (V): `act gate met over the margin wall: the boss may start` 154 times (`internal/bot/actgate.go:143`), `route guard: andariel floor=11`. `quests.andarielGateLevel 0` in the row; the data row is level 1 (`internal/plandata/actgates.json`, sorceress).
- Max life by clvl (V, `minute` rows, all games): 10 -> 49, 12 -> 55, 14 -> 73-77, 16 -> 93-99, 17 -> 100-110, 20 -> 133-143, 22 -> 157-165. The Fire table spends stat points on strength and energy first (the `leveling` rows, `internal/plandata/build-sololeveling_sorceress_leveling.json`), vitality 0 at clvl 2 to 8.
- Phase A (V): every `action=start quest=sisters_to_the_slaughter` (40) was at clvl 6 to 14 with max life 45 to 77; each was followed by `route guard (life 100 needed for the underground_passage road (max life NN))` (about 750 refusals in the log) and `quest board: parked ... gave up after N tries ... too weak for Go to Catacombs level 4`.
- Control, the Nova row (build `sololeveling_sorceress_start`, old arm 6115 of 2026-12-11 `~/.cache/andyrecert/sum`): max life 95-101 at clvl 8, 130-136 at clvl 13. Its 12 starts at clvl 6 to 16 passed the same road row (V, `minute` rows). Nova starts Andariel runs because its life clears the floor; the board, gate and taps are identical. Different pin and date, so the comparison is mechanism, not a paired result (U for effect size).
- Phase B (V): from clvl 17 the board says `not safe enough to start by itself` (readiness word risky) and `not ready: N healing potions < 4`, `0 mana potions < 2 (caster)`, `route guard (no town portal)`. 44 `kitgate-trip` lines "mana potions 0/1 no mana potion, gold 2480" with 741 mana restocks in total: the kit is bought and burnt faster than it holds. Hero died 26 times, gold 2849 at the end (V `sx-after-floor-SXQD6111.txt`).

## 3. What is not claimed

- That lowering the floor makes the Fire hero KILL Andariel: a 60-life hero may die in the Catacombs (admission.json says the floor came from RK6186, waived heroes with 138 max life died there, S `internal/admit/admit.go:151-153`). The card only removes the stop; the live box measures the first decision.
- Phase B is a separate problem (potion economy of a 26-death hero) and not in the card.

## 4. Smallest fix (card task-75348)

Data only: `internal/plandata/admission.json` `underground_passage` `minMaxLife.caster` 100 -> 0 (the key stays for melee 180), plus a two-class test. Alternatives, rejected as larger: the `sorceress_leveling_vitfirst` build as default (changes the SoloLeveling-faithful table, `internal/plandata/sorcvit_test.go`); knob `route.roadFloorsOff 1` (all roads, treatment arm `level.fresh-andariel-sorc-b-nofloor` already exists, S). Owner rule 2026-12-08: follow SoloLeveling unless a measured failure of our own proves a gate wrong; the floor row is `evidence: 1` "single incident" and the 1412-refusal stall of seed 2722 is the failure (S, scenario note of `-nofloor`).

## 5. Live checklist (not run)

`level.fresh-andariel-sorc-b`, two fresh seeds registered before the run, `writes after start: 0`; pass = a `boss decision boss=andariel` or boss run line before clvl 17 and no `route guard (life 100 needed` line. Fail leaves phase B as the next card.
