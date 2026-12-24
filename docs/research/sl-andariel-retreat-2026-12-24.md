# Why Sorceress, Necromancer and Barbarian loop at the Andariel door (and what SoloLeveling does instead)

> status: research (card slretreat, TASK-75731, branch agent/slretreat). Docs only: no Go, no data, no game, nothing pushed. Author line: the agent run. Target classic 1.14d offline.

Tags: V = I read the file:line or the log line in this run; S = taken from a cited doc; U = not read, or my inference. Logs are the lane-lab Act 2 R1 arms of night 2026-12-23 (pin 2493e3510a, V `ARM.txt`), streamed with `zstdcat` at nice 19, nothing expanded to disk. Arms read: Barbarian 6712, Necromancer 6708, Assassin 6720. The Sorceress arm 6704 is NOT in the cache dir (V `ls`: only SXA26716, SXB26712, SXD26724, SXN26708, SXX26720, SXX26721), so every Sorceress statement is U or from the card text.

## 1. Findings first

1. **The "20,000 retreat lines per arm" is a counting artifact, not 20,000 retreats.** `grep -i retreat` matches the field `"retreat":""` that every `combat fight.tick` line carries and the words in `combat fight start` lines (V sample lines: Barbarian log `fight.tick ... "retreat":"","lastNoCast"...`). Of 45019 Barbarian "retreat" lines, 21795 are `fight start` and 21792 are `fight.tick` (V). The real retreat events are small: `retreat n/m at X% life: back to the staging portal` notes 22 (Barbarian), 4 (Necromancer), 14 (Assassin); `boss decision kind=retreat` 24, 4, 20 (V counts). So the loop is about 50, 11 and 44 board runs, each ending short, not 20k retreats.
2. **The rule that fires is ours, not SoloLeveling's.** It is the staged retreat of the encounter row: `stageRetreat` and `retreatLine` in `internal/boss/encounter.go` with the numbers in `internal/boss/encounters.json` (section 2). SoloLeveling's Andariel script has no low-life rule at all (section 3).
3. **Most retreats fire on the no-potion line (60 percent), with an empty belt, while Andariel is at 91 to 100 percent.** Barbarian: 24 retreat decisions; 16 read `stage line 60%` and all 16 have `potions 0`; the 45 and 40 percent ones (4 + 4) carry 3 to 12 potions (V `boss decision` lines). Necromancer: all 4 read `stage line 60%`, `potions 0`, boss 91, 99, 66 percent (V). Hero life at the decision is 38 to 59 percent. So the "45 to 54 percent" in the brief is the hero holding no potions and crossing 60 (the retreat note prints the life at the moment of the trip, after the hit).
4. **The hero never damages her in the Barbarian and Necromancer arms.** Boss life at the retreat decisions: Barbarian 91 to 100 percent in every decision that has a reading (V table, section 4); Necromancer 91, 99, 66. The Assassin reached 19, 10, 8 and 27 percent in four runs (V), which is the whole difference (finding 6).
5. **A second loop breaker is the portal trip itself.** 22 of 50 Barbarian runs end `behaviour/left_route`, 21 of 50 runs mention `standing portal leads elsewhere: wanted level 37, ... leads to 33 to 36` (Cathedral levels), and 17 mention `staging portal skipped (one cast left)` or `(stager true, portal false)` (V, my counts of the run lines). That is: no Town Portal scroll or an open portal pointing at the wrong level (`ErrPortalStale`, `internal/town/trip.go:342`, V). The minute lines say why: the Barbarian arm had `tp 0` in 2947 of 4695 minute lines and `potions 0` in 896; the Necromancer `tp 0` in 2714 of 5381, `potions 0` in 1171 (V). Gold at the last minute line: Barbarian 482 with stash 0, Necromancer 1809 with stash 0 (V). The kit economy is broke at the door.
6. **The Assassin did not "win by a different rule".** It runs the unscoped (class-less) Andariel row (no `class: assassin` row exists, V `encounters.json`; its decisions read `stage line 45%/60%`, V). It killed her once in 44 board runs (`killed:true` at 03:54:51, run 44; the other `"killed":true` line is the journal copy, V). Its logs show the same loop: 20 retreat decisions, 16 holds, 43 failed runs, `left_route` and `portal skipped` endings. What differs: it deals damage (traps and kite phases `attack,kite,attack` in the phases, V), so the boss dropped under 25 percent in four runs, where the row's `noRetreatBossPct` 25 holds the retreat (`hold: no retreat: boss under 25%`, 16 lines, V). The win run: retreat 1/5 at 42 percent, back through the portal, `attack,kite,attack,kite,loot` (V run line). Verdict GREEN, Barbarian RED (V `ledger.jsonl`; the Barbarian ledger reason names Radament, the next boss it never reached).
7. **Verdict.** The retreat rule is not the cause of the loop; it is where the loop becomes visible. The causes are (a) the hero reaches the door with no potions, no TP and almost no gold, (b) the portal return lands in the wrong level or fails, (c) a Barbarian or Necromancer at clvl 20 to 22 deals nothing measurable to a 100 percent Andariel. Lowering the retreat line alone would turn the loop into deaths (Sorceress 149 deaths per the card, U: its log is absent).

## 2. Our rule (V)

| Piece | Where | Value |
|---|---|---|
| Retreat line | `internal/boss/encounter.go:134-144` `retreatLine`: row `RetreatPct`, raised to `CrowdRetreatPct` when `CrowdN` hostiles stand within `CrowdRadius`, raised to `NoPotionRetreatPct` when `v.Potions == 0` | row data |
| Fire | `encounter.go:633-690` `stageRetreat`: fires when `LifePct < line` or when the fighter yielded (`yieldLine`, `encounter.go:600-621`, `forced true`), unless boss under `NoRetreatBossPct` (25) or `retreatHeld` | |
| Trip budget | `MaxTrips` per run; then the script's own escape and chicken lines | Barbarian 5, Necromancer 4, Sorceress 3 |
| Loop guards | `retreatHeld` `encounter.go:149-160`: `MaxPreAttackRetreats` and `RetreatNeedsProgress` (card amazonretreatloop, TASK-75546) | set on the Amazon row ONLY (V `encounters.json`: Barbarian, Sorceress, Necromancer and the unscoped rows lack both fields) |
| Master switch | knob `boss.retreat` (`internal/env/tuning_boss.go:78`, V text): 0 runs only rows with `onByDefault` (today the Paladin row); 1 runs every enabled row | the arms ran with it on (the retreat notes prove it, V) |

Row numbers (V `internal/boss/encounters.json`):

| Row | retreatPct | noPotionRetreatPct | crowdRetreatPct (crowdN) | maxTrips | chickenPct | pullMinPotions | guards |
|---|---|---|---|---|---|---|---|
| Barbarian | 40 | 60 | 45 (5) | 5 | 10 | none | none |
| Sorceress | 40 | 60 | 45 (5) | 3 | 10 | 1 | none |
| Necromancer | 50 | 60 | 50 (4) | 4 | 12 | 4 | none |
| unscoped (Assassin) | 45 | 60 | 45 (5) | 5 | 10 | 1 | none |
| Amazon | 45 | 60 | 45 (5) | 5 | 10 | 1 | pre-attack 2, needs progress |

Observed line values in the logs: `stage line 60%` (no potions), `45%` (crowd or unscoped base), `40%` (Barbarian base, `forced true` from the fighter's yield, which fires first-run at 100 percent hero life as the "trip 1/5 at 100%" lines, V). Note the Barbarian row prints 45 percent for the crowd line, so its 40 base is rarely the line seen.

The retreat is entangled with the combat layer: `internal/combat/crowd.go:54` and `safety.go:386` hand the escape to the boss runner while the staging portal is open (V comments), and 526 Barbarian lines read `potion: not drinking because chose crowd-retreat first life=39..45% belt=hp=0` (V), meaning the fighter chose the retreat over a potion it did not have.

## 3. SoloLeveling at the Andariel door (V)

Sources: `~/d2d-lab/priorart/SoloLeveling/libs/SoloLeveling/Scripts/andariel.js` (55 lines, read whole) and its class configs; Kolbot-SoloPlay's `andariel.js` read for comparison (the audit's primary source, S `docs/research/sololeveling-alignment-audit-2026-12-23.md` line 45).

- The script: town chores, waypoint to Catacombs 2, precast, `moveToExit([36, 37])`, ONE cure check (`Check.Resistance().PR < 75 + me.getStat(46)`: chores, buy 8 antidotes, drink, portal back; lines 27-32), precast, walk six fixed points, `Attack.kill("Andariel")`, wait 2 s, pick, change act (andariel.js:34-52). Kolbot-SoloPlay adds `Config.MercWatch = false` and a clear of class 61 on the way (`andariel.js:45-60`).
- There is no life check, no potion check, no portal retreat and no retry loop in the script (V, the whole file). Low life is handled globally by the class config, softcore values: `Config.LifeChicken = 10` (quit the game), `Config.TownHP = 35` when a tome is held (go to town via portal), `UseHP 75` and `UseRejuvHP 40 to 50` (drink) (V `libs/config/Barbarian.SoloLeveling.js:95-103`, Sorceress `:96-104`, same pattern in Assassin, Necromancer, Paladin, Druid, Amazon). `me.playertype` is true for hardcore (U: Kolbot convention, not read here), so the 10/35/75 set is the softcore one.
- `Misc.townCheck` (`MiscOverrides.js:297-330`, V) also leaves for town to restock when the belt lacks healing potions and gold is over 500 (V first lines), then comes back; with no gold it simply keeps fighting.
- So SoloLeveling's answer at low life is: drink at 75, go to town at 35 if it has a tome, quit the game at 10, and otherwise die and rerun the whole script (S deep read: "they fail by dying and retrying"). It never holds a staging portal and never counts trips.

Difference in one line: ours is a staged, multi-trip, potion-aware retreat with a boss-life exemption; theirs is a flat fight with a town trip at 35 percent. Our numbers (45/40/60) are not derived from SoloLeveling (their only analog is `TownHP` 35 and `LifeChicken` 10; the audit row S5 and S4 already list this as a known difference, S `sololeveling-alignment-audit-2026-12-23.md:173-174`).

## 4. Evidence tables (V)

Barbarian 6712, 50 `boss run` lines, 0 kills. Class/cause counts: `left_route` 22, `misfire` 25, `void/harness` 3 (V, my count of the run lines). Retreat decisions by line and potions:

| line shown | decisions | with potions 0 | boss life readings |
|---|---|---|---|
| 60% (no potions) | 16 | 16 | 91 to 100 where read, rest -1 (no view yet) |
| 45% (crowd) | 4 | 0 (3 to 6 held) | 91 to 97 |
| 40% (yield) | 4 | 0 (4 to 12 held) | -1, hero 100 percent |

Necromancer 6708: 11 runs; 4 decisions, all `stage line 60%`, potions 0, hero 40 to 58 percent, boss 91, 99, 66 (V). Five of 11 runs end `left_route`, all five with `portal leads elsewhere` (V).

Assassin 6720: 44 runs, 1 kill; 20 retreats (15 at 60 percent with 0 potions, 5 at 45), 16 holds under 25 percent boss life; 17 runs end `left_route` (15 with `portal leads elsewhere`), many within 20 to 30 s at `restock-visit` (the door restock trip cannot return to level 37, V).

## 5. What I could not read

- The Sorceress arm 6704 (log dir absent), so the 18 runs, 149 deaths, `hazard:no-potion` phases and `boss: escaped to town` are the card's text (U). The Sorceress row's differences (maxTrips 3, `stageAt lair_door`, no hold rings) are V from `encounters.json`.
- Why the Barbarian and Necromancer deal no damage to her (gear, skill level, merc): the `boss view` lines carry no `lifePct` field in this journal mode (lean), so the 0 views counted are a format limit, not proof of no damage; the boss-life readings used above are from `boss decision` lines only. Whether they hit her at all between decisions is U.
- Why the hero is broke: what the gold went to before the door (TPs, potions, merc revives) is not studied here; the amazonboss2 study found the same pattern for the Amazon (S `docs/probes/amazonboss2-cause-2026-12-23.md` finding 5).

## 6. Ranked change list (all NEEDS OWNER)

| # | Change | Knob or table | Lane card | Why |
|---|---|---|---|---|
| 1 | Do not enter the lair with no potions or no TP: make the door gate a hard hold (go back to the leveler) instead of a restock visit that fails | `pullMinPotions` on the Barbarian row (absent), Necromancer 4, Sorceress 1; a `pullMinTP` field is new (U) | lane-bot, card to write; encounter row data plus `internal/boss` | Findings 3 and 5: all 16 Barbarian no-potion retreats and 22 `left_route` ends |
| 2 | Fix the portal return: `ErrPortalStale` (portal leads to Cathedral 33-36 while the wanted level is 37) and `portal skipped (one cast left)` end half the runs | `internal/town/trip.go:342`, `internal/bot/tripreturn.go:69`; no knob | lane-bot (or hero for the kit); needs a read of why a Cathedral portal stays open | Finding 5 |
| 3 | Copy the Amazon loop guards (`maxPreAttackRetreats` 2, `retreatNeedsProgress`) to the Barbarian, Necromancer, Sorceress and unscoped rows | `internal/boss/encounters.json` rows | lane-bot, extends TASK-75546 (its live check is still open, so the guards are unproven) | Finding 2: no guard exists on these rows. Risk: stops the loop but turns it into deaths unless 1 and 2 land |
| 4 | Gate the Act 1 boss on the hero being able to hurt her: a clvl or kit floor or a measured damage test, versus the owner rule that SoloLeveling has no gate | `quests.andarielGateLevel` (11, audit S7/O12) and the per-class `actgates.json` | owner decision first, then lane-bot | Finding 4 and 7. The audit already asks whether to drop the 11 |
| 5 | Align the low-life numbers with SoloLeveling: retreat or town at 35, drink at 75, chicken at 10; drop the 60 percent no-potion line | `retreatPct`, `noPotionRetreatPct`, `crowdRetreatPct` in the rows; combat safety bands | owner decision (audit rows S4/S5 say "N, align"); lane-bot | Section 3. Do after 1 and 2, or the hero dies at the door with no potions instead of retreating |
| 6 | Make the retreat log honest: rename or drop the `"retreat":""` field from `fight.tick` or count only `boss decision` lines in the cert summary | `internal/combat` fight.tick log field | lane-bot | Finding 1: the "20k retreats" figure misled the card and will mislead the next reader |

Glossary suggestion (not edited): "retreat line" (the life percent under which a staged boss row sends the hero back to the portal; row field `retreatPct`, raised by the crowd and no-potion lines) and "door gate" (the potion, TP and life check at the arrival point before the pull).

## 7. What this doc does not prove

Nothing here was run live; the logs are from the lab arms, the Sorceress arm is unread, and "no damage dealt" is inferred from `boss decision` boss-life readings, not from a damage meter (U). No code, data or knob was changed.
