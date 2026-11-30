# Paladin late skills from a played-clone hero, 2026-11-29 (card paladinlate, TASK-1240)

> status: current (agent paladinlate, branch agent/paladinlate). Follows [paladin-proof-2026-11-29.md](paladin-proof-2026-11-29.md) section 4 (five example skills not provable on a fresh hero). User approval 2026-11-29: a lab-only corpus copy of the canary Paladin as a played-clone set. Tags: V = read in a run's result JSON, bot log or run ledger on the worker host (`d2d-lab/paladinlate/`), in a save audit, or in the repo data named; S = read in another doc; U = unverified.

## 1. The hero set (V)

- Source: the canary's played Paladin (the hero of the canary container, never touched: no stop, no exec, no write). The copy was taken read-only from the NEWEST rescue copy the image rollouts left on the sandbox host (2026-11-29 10:53Z); its live save is byte-identical to the 10:48:02Z savebackup (`cmp`, V), and the `.key`/`.ma0`/`.ma1`/`.map` of that same backup were copied with the hero name.
- `d2bot ops save check --legit` on a scratch copy: valid, `legit: clean (Paladin level 20; rules v1; 0 impossible, 0 suspicious)` (V). The other played Paladins of the rescue copies are clvl 20, 17 and 13 (V, same audit), so no played hero at clvl 21 or more exists to copy.
- Corpus set `pal-canary-clvl20` under `$PG_HERO_CORPUS` (the lab corpus, outside the repo): `set.json` (`didle.pg-heroset/1`, class Paladin, provenance `played-clone`, sha256 per file), five files, read-only. Recorded in [test-characters.md](test-characters.md). No save byte is in this repo.

## 2. `pre.from_save` on the lab d2d: three gaps, fixed (V)

The runner had only unit tests. Two short live runs (`loadout.paladin-example-clone` cut to 10 virtual minutes, seed 11, hidden lab slot, lockstep, nice 10) found and confirmed:

1. Every scenario FILE with `from_save` failed validation: `applyDefaults` sets `difficulty: normal`, which `validateFromSave` counted as a setup write. Fix: the default `normal` is not a write; nightmare and hell still are (`internal/scenario/earned.go`, test `TestFromSaveFileWithDefaultDifficultyLoads`, two classes).
2. The set was staged into `XDG_DATA_HOME` (`<home>/data`), but the d2d reads saves from `XDG_CONFIG_HOME/d2d/save` (`<home>/config/d2d/save`; V: the canary's own live save path, and `cmd/d2bot` `classForStart`). Fix: `d2dSaveDir(home)` in `cmd/d2scenario/run.go` (test `TestHeroSetStagesIntoTheD2dSaveFolder`, two classes).
3. With the save in place the lab d2d LOADED the hero by name (V: the prep's read-only self-check read `level 20`), and the prep then refused it: the declared-hero self-check wants the scenario's level (1). Fix: a `from_save` hero skips that check (the class is checked at staging) (test `TestPrepSkipsSelfCheckForFromSave`, two classes; without `from_save` the level row still fails).

After the fixes the 10-minute run played: tag EARNED, `from_save pal-canary-clvl20`, `save_provenance played-clone`, `writes after start: 0` (V, result JSON and `d2cheat --ledger ... ledger --since-run`). [docs/process/test-heroes.md](../process/test-heroes.md) section 3a is updated.

## 3. Budget probe (V)

At clvl 20 the bot's level plan sends the hero to the Act 1 Forgotten Tower cellars and the Catacombs (planner `level plan v3 forgotten_cellars: clvl 15 to 24`). Two 40-minute probes: goals `campaign` gained 2,384 XP (about 60 per virtual minute); goals `boss:Andariel;reach:30` died twice in the Barracks and gained 264 XP. clvl 21 is at 671,891 XP and the clone starts at 577,366 (V, first `minute` line), clvl 23 at 1,049,830 (S, the game's experience table). The row keeps the fresh row's goals (`reach:30`) with a 1,400 virtual minute budget (section 4).

## 4. Runs (V, worker host, 2026-11-29 10:20 to 15:45 EST): stopped, not judged

`PG_HERO_CORPUS=<lab corpus> PG_DIR=<lab dir>/paladinlate PG_D2D_BIN=<fork bin>/d2d.devp29-b057d7dd-linuxbuild PG_DATA=<lab dir>/data D2D_AGENT=paladinlate tools/agentrun.sh paladinlate -- nice -n 10 tools/provingground/run.sh -id loadout.paladin-example-clone -class Paladin -parallel 3 -out <lab dir>/paladinlate/out1` (hidden lab slots, lockstep clock, bots at nice 19). A first launch with a 2,700 minute budget was stopped after 25 wall minutes when the worker host's pace made it unfinishable inside its wall cap (`out1-stopped`, not counted).

The relaunch (1,400 virtual minutes, wall cap 720) was STOPPED by me after 5 h 25 m: the shared worker host fell to 30 to 66 wall seconds per virtual minute (load average 60 to 75 from other lab runs and desktop use), so the remaining 520 to 570 virtual minutes would have run past the wall cap, and a run cut by wall time is not judged (`cutReason`). No result JSON exists; the counts below are from the bot logs, so they are NOT a verdict.

| seed | virtual min played | clvl | XP gained (start 577,366) | deaths | writes after start |
|---|---|---|---|---|---|
| 11 | 887 | 20 | 80,764 | 0 | 0 refused (ledger, run not closed) |
| 12 | 874 | 20 | 54,409 | 0 | 0 refused |
| 13 | 825 | 20 | 66,804 | 0 | 0 refused |

Bot lines (whole logs): `combat kill last_skill=Zeal` 10,904 to 11,472 per seed, `Attack` 9 to 19, `combat aura up skill=Might` and `Prayer` 4 to 6 each, no Holy Fire aura line (Act 1 fields rarely hold a crowd at this level), no Blessed Hammer, Concentration, Thorns, Holy Shield or Charge line.

Why no hero reached clvl 21 (V, planner lines): at clvl 20 the level plan (`level plan v3`) clears the Forgotten Tower cellars and the Catacombs, then refills with the clvl 1 to 7 fields (Blood Moor, Cold Plains, Stony Field, Black Marsh, the caves) whose monsters give a clvl 20 hero almost nothing; the last 100 to 300 minutes of every seed gained 15 to 110 XP per minute. Goals `boss:Andariel` died twice in the Barracks (section 3). This is the canary's own plateau (S: the planner's note "a clvl 20 Paladin below the Barracks floor earned about 28 XP/min").

## 5. Per-skill status after this card

| skill | status | why |
|---|---|---|
| Attack, Zeal, Might, Prayer, Holy Fire | proven before (paladin-proof section 3) | the clone runs also cast Attack, Zeal, Might and Prayer (logs, not judged) |
| Blessed Hammer | NOT proven, no row | plan clvl 21; no played Paladin is at 21 and the clone did not reach it in 825 to 887 virtual minutes |
| Concentration | NOT proven, no row | plan clvl 23 (472k XP away); out of reach |
| Thorns, Holy Shield | unreachable, no row | no Paladin plan table learns them (paladin-proof section 4) |
| Charge | unreachable, no row | capability driver `none`; the move lane runs only with `combat.deliveryUpkeep` above 0 |

No row was added to `data/capabilities/proven.json`, so `TestProvenRowsAreEvidenced` is unchanged (it already holds Blessed Hammer and Concentration at experimental).

## 6. What would close Blessed Hammer and Concentration

1. A leveler fix for the clvl 18 to 24 Act 1 plateau (owner of `internal/leveler` level plan v3: a clvl 20 hero should go past Andariel or to the best Act 1 field, not back to Blood Moor). The canary has the same problem, so the canary itself will not reach 21 soon.
2. Then rerun this row unchanged on a quiet worker host (at the measured 7.5 wall seconds per virtual minute, 1,400 minutes are about 3 hours): `loadout.paladin-example-clone` needs no other change. A seed that ends at clvl 21 or more can also be copied as a `lab-played` set and a short row started from it (EARNED, test-heroes section 3a).
3. Thorns, Holy Shield, Charge stay a data or ship decision for the example's owner (paladin-proof section 4).

## 7. Rerun after the level-plan fix (agent paladinrerun, 2026-11-29 21:37 to 22:37 EST): stopped, not judged, no rows

> Tags as above. Bot built from main with TASK-1322 (`catacombs_late` row, V: planner lines `level plan v3 catacombs_late`); lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild` (line `didle/rebase-20261130`, V: its `.txt` next to the binary). Command: section 4 with `PG_DIR=<lab dir>/paladinrerun`, `-parallel 3 -out .../out1`, `tools/agentrun.sh paladinrerun --ttl 46000 -- nice -n 10 tools/provingground/run.sh -id loadout.paladin-example-clone -class Paladin -parallel 3`. Pace 14 to 19 wall seconds per virtual minute (load average 45 to 56).

Result, V from the bot logs after 239 to 275 virtual minutes (I stopped the run with `tools/agentreap.sh`; no result JSON):

| seed | virtual min | clvl | XP gained (start 577,366) | deaths | writes after start |
|---|---|---|---|---|---|
| 11 | 242 | 20 | 39,318 (162/min; last hour about 20/min) | 0 | 0 (ledger holds only the `runstart` line) |
| 12 | 239 | 20 | 6,498 | 4 | 0 |
| 13 | 275 | 20 | 65,099 (237/min; last hour about 20/min) | 0 | 0 |

The fix works for the first stretch: the plan sends the hero to Catacombs 2/3 and the Tower Cellars (planner lines). But every visit is a one-time clear: all of those fields were cleared in about 90 virtual minutes (about 350 XP/min), and at 21:56 EST the planner fell back to Black Marsh, Stony Field, Cold Plains and the caves at clvl 20 (planner lines `black_marsh`, `stony_field`, `cold_plains`; same plateau as section 4, 15 to 30 XP/min). Seed 13 needs 29k more XP for clvl 21, which is about 1,450 minutes at that rate, so the 1,400 minute row cannot reach clvl 21 and Blessed Hammer (clvl 21) and Concentration (clvl 23) cannot be learned. No Blessed Hammer or Concentration cast exists (the only "Hammer" log hit is a monster name). I stopped after one hour rather than burn about 5 more hours of the shared worker host on a fixed outcome.

| skill | status | why |
|---|---|---|
| Blessed Hammer | NOT proven, no row | no seed reached clvl 21 |
| Concentration | NOT proven, no row | clvl 23 is out of reach |

Next step (owner: `internal/leveler` level plan v3): a cleared late field must be re-farmable (or the plan must continue past the Barracks floor) so a clvl 20 hero keeps about 350 XP/min; then rerun this row unchanged. No `proven.json` change.
