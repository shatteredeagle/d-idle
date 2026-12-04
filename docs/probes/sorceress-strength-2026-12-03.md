# Sorceress Strength variant trial, 2026-12-03 (card sorcstr)

> status: all three runs finished (seed 13 00:03 to 02:49 EST, seed 12 to 05:50, seed 11 to 08:39) and are read. Tags: V = read from a file or test, S = reading of numbers, U = not checked.
> status (2026-12-04, testing methodology review, owner decisions in [variable-control](../process/variable-control.md)): no same-commit control arm and seed 11 has no control at all; no conclusion on pace or deaths (finding 7). Review: [testing-methodology-review-2026-12-04](../research/testing-methodology-review-2026-12-04.md).

## 1. The table (V: tests pass)

`sorceress_normal30_str` = default (energy) table with 5 points moved from Vitality to Strength: clvl 11 (+2), 12 (+2), 13 (+1), so Strength 10 -> 12 at clvl 11 (Quilted), 15 at clvl 13 (Leather). Skills, Energy (24) and per-level stat total unchanged; every other clvl identical (TestSorcNormal30StrOptIn, second build checked in TestSorcStrRowsOnlyInStrTable). Why 5: Hard Leather (20) would take 10 points, more than the 9 Vitality points available at clvl 11-13 without touching Energy, and costs about 20 life (S, 2 life per Vitality point); the fixed-loadout rev 3 tiers need str 12/15 (V, items reqs in that doc). Maxroll timing clvl 11-13 is S (gear-sources doc). Whether the bot actually equips body armor it finds or buys is U (not checked in code).

## 2. Launch (V: runner script and log)

`D2SCEN_KNOBS=route.manaKitFit=1 PG_DIR=<lab dir>/sorcstr/w PG_D2D_BIN=<fork bin> PG_DATA=<lab data> nice -n 19 tools/provingground/run.sh -id loadout.sorceress-quests-str-fresh -class Sorceress -seed S -parallel 1 -out <lab dir>/sorcstr/sS`, seeds 13, 12, 11 one after another by `<lab dir>/sorcstr/runseeds.sh` under `tools/agentrun.sh sorcstr --ttl 57600` (waits for 1-minute load <= 18 before each seed); progress in `<lab dir>/sorcstr/seeds.log`, per-seed log `run-S.log`.

## 3. Results (V from the bot logs `minute` lines; runs of bot 6f50f9b04 plus the card, 1800 virtual min each, not cut)

| measure | str s13 | str s12 | str s11 |
|---|---|---|---|
| clvl at minute 500 / 1000 / 1200 | 16 / 18 / 19 | 14 / 16 / 16 | 15 / 17 / 18 |
| final clvl (min), xp | 20 (1794), 659897 | 17 (1787), 323326 | 20 (1797), 545901 |
| first minute at clvl 16 / 17 | 453 / 595 | 754 / 1211 | 541 / 734 |
| hero deaths | 1 | 6 | 0 |
| max life at end | 191 | 158 | 191 |
| gold at 500 / 1000 / 1200 | 740 / 966 / 573 | 795 / 180 / 88 | 111 / 747 / 271 |
| merc | 1 claim, 41 death lines, 164 revive lines | 1 claim, 50, 561 | 1 claim, 44, 136 |

Energy default for comparison (V from the named probe docs, other bot commits, so U for the effect): seed 12 with quest taps: clvl 15 / 16 / 17 at minute 422 / 985 / 1200, 2 deaths, life 175, final 18 (quests-proof doc). Seed 13 without taps: clvl 16 at 422, 18 at 985, 19 at 1200, 1 death, life 197, final 20 (seed13 doc). Seed 11: no energy run exists.

Writes after start: the harness reports 2 on every run (RED on `no_writes`), both identical lines `debug quest 2 show` written at the very last instant of the run (V, cheats.jsonl timestamps equal the run end). It is a read-only show verb issued by the end-of-run dump, not by gameplay (S); no gameplay write happened, but the strict assert fails and the harness counts it, so the three runs are RED and I did not explain why earlier probes showed 0 (U; likely a newer end-of-run debug call).

## 4. Reading (S)

- The decisive fact is in every log: `gear advice ... The bot never changes equipment ... Quilted Armor: fills your empty torso slot` (V). The bot only suggests; it never equips. It also sells found Leather Armor (`loot shadow: sell Leather Armor ... rule=g-poor-gear`, V). So the extra Strength is not used by anything: no body armor was worn in any run, and the armor field of the minute lines stays the Frozen Armor buff only.
- What the Strength table does cost: 5 Vitality points, about 10 max life (S): seed 13 191 here vs 197 energy, seed 12 158 vs 175. Pace is the same within seed noise (seed 13: clvl 16 at 453 vs 422, 19 at 1029 vs 1141 energy; seed 12: 754 vs 662 for clvl 16, final 17 vs 18). Seed 12 had 6 deaths vs 2 and 561 revive lines: seed variance or the lower life, not separable with one run per seed (U).
- So this trial cannot show a benefit of body armor, because there is no equip step.

## 5. Recommendation

Keep the energy default. Do not make `_str` the default: it only pays once the bot (or the fixed-loadout equip step of rev 3) actually equips Quilted/Leather. Revisit after that step exists; then rerun this row against the energy default on the same bot commit and seeds, with the armor equipped (one row per seed, about 2.8 h each). Also worth a look by whoever owns the harness: the `debug quest 2 show` line that makes `no_writes` fail.

Raw logs and results stay in `<lab dir>/sorcstr/s11 s12 s13` on the worker host; not committed.
