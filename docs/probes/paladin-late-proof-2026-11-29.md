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

At clvl 20 the bot's level plan sends the hero to the Act 1 Forgotten Tower cellars and the Catacombs (planner `level plan v3 forgotten_cellars: clvl 15 to 24`). Two 40-minute probes: goals `campaign` gained 2,384 XP (about 60 per virtual minute); goals `boss:Andariel;reach:30` died twice in the Barracks and gained 264 XP. clvl 21 is at 671,891 XP and the clone starts at 577,366 (V, first `minute` line), clvl 23 at 1,049,830 (S, the game's experience table). The row keeps the fresh row's goals (`reach:30`) with a 2,700 virtual minute budget.

RESULTS_PLACEHOLDER
