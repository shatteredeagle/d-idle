# Drink thresholds and antidote stacking (2026-12-05)

> status: done (A/B run, section 3 and 4) (cards bossdrink TASK-2021 and antidotestack TASK-2024). The code and the seed registration are in; the arena A/B and the antidote arms ran on the lab hosts (sections 3 and 4); the stacking mechanism is read from the fork (section 2).

## 1. What changed (offline, tested)
- Knob `boss.drinkPct` (0 = the encounter row or the script's own line; Andariel 50) and the optional row field `drinkPct` in `internal/boss/encounters.json`. Lookup order: knob, row, script (`runner.drinkLine`, test `TestDrinkLine`, Paladin and Sorceress rows). Ordinary combat already has `combat.drinkLifePct` (55), so its A/B needs no code.
- Knob `boss.preAntidotes` (0 = the script's single drink, -1 none, N = N in a row before the first attack), plan flag `d2scenario bossarena plan -antidotes N` (extra antidotes after the tier kit), knob `combat.antidoteNormal` (default 0, `[dark-launch]`, `data/darklaunch/combat.antidoteNormal.json`): a poisoned Normal hero drinks an antidote like Hell (test `TestAntidoteNeededNormal`; the Hell rule and the 30 s cooldown are unchanged). Tests: `TestPreAntidoteCount`.

## 2. Antidote stacking (V read of the fork, `src/components/game/fight/setup.cpp` `Fight::potion`; S for game.exe: `docs/probes/fid/fid-potions.md` Q6, FUN_005bef90 / FUN_005beda0)
- Duration STACKS in time: a drink sets `until = max(until, now) + 750 ticks x 40 ms`, i.e. adds 30 s to what is left. Six antidotes in a row give 180 s.
- The resist does NOT stack: the state's stats are replaced, so poison resist stays +50 (not +100), then capped by the hero's cap (75 plus max-resist, at most 95).
- Each drink also removes the running poison (`std::erase_if(regen, poison)`): a drink while poisoned is a cure plus 30 s, a drink while clean only buys time.
- Rule to adopt (I): one antidote before the pull covers only 30 s of a 65 to 265 s fight; the script's reactive drink (hazard `PoisonStatus`, one per 20 s while poisoned) already refills it. More drinks before the pull add time, not strength, and spend belt slots the reactive drink needs. No change adopted; the lab arms (`boss.preAntidotes` -1, 1, 2, 6 with 9 antidotes, seeds `antidote_stack` 1830-1867) are registered and not run. The ordinary Normal drink stays off (`combat.antidoteNormal` 0) because the arena shows no gain to ship it.

## 3. Potion threshold A/B (RUN 2026-12-05, evening; V from runner records)
Setup: arena rows (CHEATED/IMPOSSIBLE setup, mechanics only, never balance evidence), Normal, 8 fresh seeds per arm registered before any run (`drink_thresholds` and `antidote_stack` in `data/seeds/heldout.json`), one run per seed, runner-judged (`assert boss_killed`, `no_writes`), `writes after start: 0` in every cell (checked per attempt). Code: origin/main at e6f6a3cd0 (the staged retreat on for the Paladin row; nestfight not merged); lab engine `rebase-20261130-d7e6d776` on all hosts. Paladin: `-gear auto` (T10 at clvl 16, T18 at 18), merc on, retreat on, from town, budget 20. Sorceress: `-build sorceress_normal30_atk`, belt hp1,hp1,mp1,mp1, strength 20, merc on, retreat off, from town, budget 12. Hosts differ per cell (the desktop worker at nice 19, the Windows PC lab, the Mac lab): marked per row. Kills of 8 (a void seed, "no boss decision", counts as a non-kill; valid seeds in brackets); Clopper-Pearson 95 percent of kills out of 8.

| cell | arm (boss.drinkPct) | kills of 8 | interval | deaths | potions per run | host |
|---|---|---|---|---|---|---|
| Paladin 16 | 50 current | 1 | 0 to 53 | 2 | 21.8 | worker |
| Paladin 16 | 70 | 1 | 0 to 53 | 3 | 20.0 | worker |
| Paladin 16 | 80 | 1 | 0 to 53 | 2 | 18.1 | worker |
| Paladin 16 | 50 A/A (other seeds) | 2 | 3 to 65 | 1 | 28.4 | worker |
| Paladin 18 | 50 | 8 | 63 to 100 | 0 | 6.6 | worker |
| Paladin 18 | 70 | 8 | 63 to 100 | 0 | 8.2 | worker |
| Paladin 18 | 80 | 7 (7 valid) | 47 to 100 | 0 | 11.7 | worker |
| Sorceress 16 | 50 | 5 (5 valid) worker; 3 (4 valid) Mac lab, same seeds | 24 to 91; 9 to 76 | 1 | 1.4; 0.5 | worker and Mac lab |
| Sorceress 16 | 70 | 7 (7 valid) | 47 to 100 | 0 | 0.7 | Mac lab |
| Sorceress 16 | 80 | 6 (6 valid) | 35 to 97 | 0 | 0.0 | worker |
| Sorceress 18 | 50 / 70 / 80 | 8 / 7 / 8 | 63 to 100 / 47 to 100 / 63 to 100 | 0 | 1.6 / 1.6 / 0.0 | worker |

Reading (I, not a finding): the A/A repeat of the current arm moved 1 to 2 kills, so the noise at n=8 is about 1 kill. No arm at the Paladin 16 cell beats it (1, 1, 1 against 1 and 2); at Paladin 18 all arms hold 7 or 8 of 8, so no regression and no gain; the potions per run fall a little at 80 at clvl 16 (18 against 22) but also rise at clvl 18 (12 against 7), a wash. The Sorceress kills in about 40 s and drinks almost nothing (0 to 1.6 potions), so a drink line cannot matter for her; her differences (3 to 7 of 8 at clvl 16) track which seeds were void (4 of 8 seeds fail to start a boss decision in some arms and hosts, same seeds gave 5 kills on the worker and 3 on the Mac lab) and are not an effect of the threshold. Rule applied: a threshold ships only with 3 or more kills at n=8 or a clear death or potion cut at equal kills: none qualifies. **Nothing changed: `boss.drinkPct` stays 0 (the row's 50).** Ordinary combat (`combat.drinkLifePct` 55) was not swept separately.

## 4. Antidote arms (Paladin clvl 16, T10, 9 antidotes: tier kit 3 plus 6 by `-antidotes 6`)
| arm (boss.preAntidotes) | kills of 8 | interval | deaths | potions per run | host |
|---|---|---|---|---|---|
| -1 (none before the pull) | 1 | 0 to 53 | 0 | 19.8 | PC lab |
| 0 (the script's one) | 2 | 3 to 65 | 0 | 16.5 | worker |
| 2 | 2 | 3 to 65 | 1 | 18.0 | PC lab |
| 6 | 2 | 3 to 65 | 2 | 19.9 | worker |

More antidotes before the pull do not change the kill rate (1, 2, 2, 2 of 8, inside the A/A noise); this agrees with section 2 (the reactive drink already covers poison, the duration adds time only). Adopt: no change, keep the single pre-pull drink; `combat.antidoteNormal` stays 0. Seed 1840 (arm 2) was started once for a 2 second tool check and cut by the TTL before any game result; the counted run is the full one. All figures are arena mechanics, never evidence for balance.
